package services

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const DefaultMThanServicesDir = "/opt/mthan-services"

type DockerServiceManager struct {
	baseDir string
	runner  containerCommandRunner
}

func NewDockerServiceManager() *DockerServiceManager {
	return &DockerServiceManager{
		baseDir: DefaultMThanServicesDir,
		runner:  timedContainerCommandRunner{},
	}
}

func (m *DockerServiceManager) BaseDir() string {
	if m.baseDir == "" {
		return DefaultMThanServicesDir
	}
	return m.baseDir
}

func (m *DockerServiceManager) runDockerWithTimeout(timeout time.Duration, args ...string) ([]byte, error) {
	if runner, ok := m.runner.(containerTimeoutRunner); ok {
		return runner.RunWithTimeout(timeout, "docker", args...)
	}
	return m.runner.Run("docker", args...)
}

func (m *DockerServiceManager) runDocker(args ...string) ([]byte, error) {
	return m.runDockerWithTimeout(30*time.Second, args...)
}

type dockerRawContainer struct {
	Container
	WorkingDir string
}

func parseDockerLabels(raw any) map[string]string {
	labels := make(map[string]string)
	switch v := raw.(type) {
	case string:
		for _, part := range strings.Split(v, ",") {
			part = strings.TrimSpace(part)
			if part == "" {
				continue
			}
			k, val, ok := strings.Cut(part, "=")
			if ok {
				labels[strings.TrimSpace(k)] = strings.TrimSpace(val)
			}
		}
	case map[string]any:
		for k, val := range v {
			labels[k] = strings.TrimSpace(fmt.Sprint(val))
		}
	}
	return labels
}

func parseDockerContainers(output []byte) []dockerRawContainer {
	trimmed := bytes.TrimSpace(output)
	if len(trimmed) == 0 {
		return []dockerRawContainer{}
	}

	var items []map[string]any
	if trimmed[0] == '[' {
		if err := json.Unmarshal(trimmed, &items); err != nil {
			return []dockerRawContainer{}
		}
	} else {
		scanner := bufio.NewScanner(bytes.NewReader(trimmed))
		scanner.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
		for scanner.Scan() {
			line := bytes.TrimSpace(scanner.Bytes())
			if len(line) == 0 {
				continue
			}
			var item map[string]any
			if err := json.Unmarshal(line, &item); err == nil {
				items = append(items, item)
			}
		}
	}

	result := make([]dockerRawContainer, 0, len(items))
	for _, item := range items {
		name := strings.TrimPrefix(firstName(item), "/")
		labels := parseDockerLabels(item["Labels"])
		workingDir := labels["com.docker.compose.project.working_dir"]
		if workingDir == "" {
			workingDir = labels["mthan.app.path"]
		}
		if workingDir != "" {
			workingDir = filepath.Clean(workingDir)
		}

		result = append(result, dockerRawContainer{
			Container: Container{
				ID:        firstTextField(item, "ID", "Id"),
				Name:      name,
				Image:     firstTextField(item, "Image", "ImageName"),
				Command:   strings.Trim(joinedField(item["Command"]), `"`),
				Engine:    "docker",
				Owner:     "root",
				State:     strings.ToLower(firstTextField(item, "State", "Status")),
				Status:    firstTextField(item, "Status", "State"),
				CreatedAt: formatCreatedAt(item["CreatedAt"]),
				Ports:     containerPorts(item["Ports"]),
				Type:      "docker",
			},
			WorkingDir: workingDir,
		})
	}
	return result
}

func (m *DockerServiceManager) listRawDockerContainers() []dockerRawContainer {
	output, err := m.runDocker("ps", "-a", "--format", "json")
	if err != nil {
		return []dockerRawContainer{}
	}
	return parseDockerContainers(output)
}

func detectDockerServiceRuntime(dir string) string {
	if _, ok := findComposeFile(dir); ok {
		return "compose"
	}
	for _, name := range []string{"Dockerfile", "Containerfile"} {
		if info, err := os.Stat(filepath.Join(dir, name)); err == nil && !info.IsDir() {
			return "dockerfile"
		}
	}
	return "docker"
}

func (m *DockerServiceManager) List() []Container {
	baseDir := m.BaseDir()
	rawContainers := m.listRawDockerContainers()

	byName := make(map[string]dockerRawContainer, len(rawContainers))
	byID := make(map[string]dockerRawContainer, len(rawContainers)*2)
	byWorkDir := make(map[string]dockerRawContainer, len(rawContainers))

	for _, c := range rawContainers {
		if c.Name != "" {
			byName[c.Name] = c
		}
		if c.ID != "" {
			byID[c.ID] = c
			if len(c.ID) > 12 {
				byID[c.ID[:12]] = c
			}
		}
		if c.WorkingDir != "" {
			// Prefer running container when multiple containers share a working dir
			if existing, exists := byWorkDir[c.WorkingDir]; !exists || (existing.State != "running" && c.State == "running") {
				byWorkDir[c.WorkingDir] = c
			}
		}
	}

	var result []Container
	entries, err := os.ReadDir(baseDir)
	if err != nil {
		return []Container{}
	}

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		svcName := entry.Name()
		if strings.HasPrefix(svcName, ".") {
			continue
		}

		svcPath := filepath.Clean(filepath.Join(baseDir, svcName))
		appMeta, hasMeta := readAppMeta(svcPath)
		svcRuntime := detectDockerServiceRuntime(svcPath)

		var matched *dockerRawContainer
		if c, ok := byWorkDir[svcPath]; ok {
			matched = &c
		}
		if matched == nil && hasMeta && appMeta.ContainerID != "" {
			if c, ok := byID[appMeta.ContainerID]; ok {
				matched = &c
			} else if len(appMeta.ContainerID) > 12 {
				if c, ok := byID[appMeta.ContainerID[:12]]; ok {
					matched = &c
				}
			}
		}
		if matched == nil {
			if c, ok := byName[svcName]; ok {
				matched = &c
			}
		}

		if matched != nil {
			c := matched.Container
			c.Name = svcName
			c.Engine = "docker"
			c.Owner = "root"
			c.Type = "docker"
			c.Runtime = svcRuntime
			c.Path = svcPath
			c.RelativePath = svcName
			result = append(result, c)
			continue
		}

		image := appMeta.Image
		if image == "" {
			if svcRuntime == "compose" {
				image = "compose"
			} else if svcRuntime == "dockerfile" {
				image = svcName + ":latest"
			} else {
				image = "docker"
			}
		}
		result = append(result, Container{
			ID:           svcName,
			Name:         svcName,
			Image:        image,
			Engine:       "docker",
			Owner:        "root",
			State:        "stopped",
			Status:       "Stopped",
			CreatedAt:    appMeta.CreatedAt,
			Ports:        appMeta.Ports,
			Type:         "docker",
			Runtime:      svcRuntime,
			Path:         svcPath,
			RelativePath: svcName,
		})
	}

	sortContainers(result)
	return result
}

func (m *DockerServiceManager) resolveService(id string) (svcName, svcDir, containerID string, err error) {
	id = strings.TrimSpace(id)
	if !allowedContainerID.MatchString(id) {
		return "", "", "", errors.New("invalid service identifier")
	}

	baseDir := m.BaseDir()
	// First check listed services so ID or folder name both resolve cleanly
	for _, svc := range m.List() {
		if svc.Name == id || svc.ID == id || (len(svc.ID) >= 12 && len(id) >= 12 && strings.HasPrefix(svc.ID, id)) {
			cid := ""
			if svc.ID != "" && svc.ID != svc.Name {
				cid = svc.ID
			}
			return svc.Name, svc.Path, cid, nil
		}
	}

	candidateDir := filepath.Join(baseDir, id)
	if pathWithin(candidateDir, baseDir) {
		if info, statErr := os.Stat(candidateDir); statErr == nil && info.IsDir() {
			return id, candidateDir, "", nil
		}
	}

	return "", "", "", errors.New("service not found")
}

func (m *DockerServiceManager) Action(id, action string) error {
	if action == "delete" {
		action = "rm"
	}
	if _, err := containerActionArgs(id, action); err != nil {
		return err
	}

	svcName, svcDir, containerID, err := m.resolveService(id)
	if err != nil {
		return err
	}

	composeFile, hasCompose := findComposeFile(svcDir)
	if hasCompose {
		switch action {
		case "start":
			if out, err := m.runDockerWithTimeout(3*time.Minute, "compose", "-f", composeFile, "up", "-d"); err != nil {
				return dockerCommandError(out, err)
			}
			return nil
		case "stop":
			if out, err := m.runDockerWithTimeout(2*time.Minute, "compose", "-f", composeFile, "stop"); err != nil {
				return dockerCommandError(out, err)
			}
			return nil
		case "restart":
			if out, err := m.runDockerWithTimeout(3*time.Minute, "compose", "-f", composeFile, "down"); err != nil {
				return dockerCommandError(out, err)
			}
			if out, err := m.runDockerWithTimeout(3*time.Minute, "compose", "-f", composeFile, "up", "-d"); err != nil {
				return dockerCommandError(out, err)
			}
			return nil
		case "rm":
			_, _ = m.runDockerWithTimeout(2*time.Minute, "compose", "-f", composeFile, "down")
			if pathWithin(svcDir, m.BaseDir()) && svcDir != filepath.Clean(m.BaseDir()) {
				return os.RemoveAll(svcDir)
			}
			return nil
		}
	}

	target := containerID
	if target == "" {
		target = svcName
	}

	if action == "rm" {
		if containerID != "" {
			if out, err := m.runDocker("rm", "-f", containerID); err != nil {
				return dockerCommandError(out, err)
			}
		}
		if pathWithin(svcDir, m.BaseDir()) && svcDir != filepath.Clean(m.BaseDir()) {
			return os.RemoveAll(svcDir)
		}
		return nil
	}

	args, err := containerActionArgs(target, action)
	if err != nil {
		return err
	}
	if out, err := m.runDocker(args...); err != nil {
		return dockerCommandError(out, err)
	}
	return nil
}

func (m *DockerServiceManager) Logs(id string) (string, error) {
	svcName, svcDir, containerID, err := m.resolveService(id)
	if err != nil {
		return "", err
	}

	if containerID != "" {
		output, err := m.runDocker("logs", "--tail", "200", containerID)
		if err == nil {
			return string(output), nil
		}
	}

	if composeFile, ok := findComposeFile(svcDir); ok {
		output, err := m.runDocker("compose", "-f", composeFile, "logs", "--tail", "200")
		if err == nil {
			return string(output), nil
		}
	}

	for _, logFile := range []string{"app.log", "logs/app.log", "output.log", "error.log"} {
		logPath := filepath.Join(svcDir, logFile)
		if data, rErr := os.ReadFile(logPath); rErr == nil {
			return string(data), nil
		}
	}

	return fmt.Sprintf("Service '%s' has no container log output or is stopped.", svcName), nil
}

func (m *DockerServiceManager) serviceDefinitionPath(svcDir string) string {
	for _, name := range []string{"Dockerfile", "Containerfile"} {
		candidate := filepath.Join(svcDir, name)
		if info, err := os.Stat(candidate); err == nil && !info.IsDir() {
			return candidate
		}
	}
	if composeFile, ok := findComposeFile(svcDir); ok {
		return composeFile
	}
	return filepath.Join(svcDir, "Dockerfile")
}

func (m *DockerServiceManager) Dockerfile(id string) (ContainerDockerfile, error) {
	_, svcDir, _, err := m.resolveService(id)
	if err != nil {
		return ContainerDockerfile{}, ErrContainerDockerfileMissing
	}
	targetPath := m.serviceDefinitionPath(svcDir)
	if !pathWithin(targetPath, m.BaseDir()) {
		return ContainerDockerfile{}, ErrContainerDockerfileDenied
	}
	return readContainerDockerfile(targetPath)
}

func (m *DockerServiceManager) WriteDockerfile(id, content string) (ContainerDockerfile, error) {
	_, svcDir, _, err := m.resolveService(id)
	if err != nil {
		return ContainerDockerfile{}, ErrContainerDockerfileMissing
	}
	targetPath := m.serviceDefinitionPath(svcDir)
	if !pathWithin(targetPath, m.BaseDir()) {
		return ContainerDockerfile{}, ErrContainerDockerfileDenied
	}
	if _, statErr := os.Stat(targetPath); errors.Is(statErr, os.ErrNotExist) {
		if len(content) > maxAppConfigSize || strings.ContainsRune(content, 0) {
			return ContainerDockerfile{}, ErrContainerDockerfileDenied
		}
		if err := os.WriteFile(targetPath, []byte(content), 0644); err != nil {
			return ContainerDockerfile{}, err
		}
		return ContainerDockerfile{Content: content, Path: targetPath}, nil
	}
	return writeContainerDockerfile(targetPath, content)
}

func (m *DockerServiceManager) Create(input CreateContainerInput) (string, error) {
	input.Name = strings.TrimSpace(input.Name)
	if input.Name == "" || !allowedAppName.MatchString(input.Name) {
		return "", errors.New("invalid service name: lowercase letters, numbers, hyphens (-), and underscores (_) only")
	}

	input.Image = strings.TrimSpace(input.Image)
	if input.Image == "" {
		return "", errors.New("Docker image is required")
	}

	baseDir := m.BaseDir()
	if err := os.MkdirAll(baseDir, 0755); err != nil {
		return "", err
	}

	svcDir := filepath.Join(baseDir, input.Name)
	if !pathWithin(svcDir, baseDir) {
		return "", errors.New("invalid service directory")
	}
	if _, err := os.Stat(svcDir); err == nil {
		return "", fmt.Errorf("service folder %s already exists", svcDir)
	}
	if err := os.MkdirAll(svcDir, 0755); err != nil {
		return "", err
	}

	hasMount := false
	for _, v := range input.Volumes {
		parts := strings.Split(v, ":")
		if len(parts) >= 2 && (parts[0] == svcDir || parts[0] == "." || parts[0] == "./") {
			hasMount = true
			break
		}
	}
	if !hasMount {
		input.Volumes = append(input.Volumes, svcDir+":/app")
	}

	for i, v := range input.Volumes {
		v = strings.TrimSpace(v)
		if v == "" {
			continue
		}
		parts := strings.Split(v, ":")
		if len(parts) >= 2 {
			hostPath := parts[0]
			if !filepath.IsAbs(hostPath) {
				hostPath = filepath.Join(svcDir, hostPath)
				parts[0] = hostPath
				input.Volumes[i] = strings.Join(parts, ":")
			}
			_ = os.MkdirAll(hostPath, 0755)
		}
	}

	args, err := buildCreateContainerArgs(input)
	if err != nil {
		_ = os.RemoveAll(svcDir)
		return "", err
	}

	labels := []string{
		"--label", "mthan.app.name=" + input.Name,
		"--label", "mthan.app.owner=root",
		"--label", "mthan.app.type=docker",
		"--label", "mthan.app.path=" + svcDir,
	}
	if len(args) >= 2 {
		args = append(args[:2], append(labels, args[2:]...)...)
	}

	output, err := m.runDockerWithTimeout(3*time.Minute, args...)
	if err != nil {
		_ = os.RemoveAll(svcDir)
		return "", dockerCommandError(output, err)
	}

	containerID := strings.TrimSpace(string(output))
	if len(containerID) > 12 {
		containerID = containerID[:12]
	}

	_ = writeAppMeta(svcDir, AppMeta{
		Name:        input.Name,
		Owner:       "root",
		Type:        "docker",
		Runtime:     "docker",
		Image:       input.Image,
		ContainerID: containerID,
		Ports:       input.Ports,
		CreatedAt:   time.Now().UTC().Format(time.RFC3339),
	}, LinuxUser{Username: "root", Home: "/root", UID: 0})

	return containerID, nil
}

func dockerCommandError(output []byte, err error) error {
	if msg := strings.TrimSpace(string(output)); msg != "" {
		return errors.New(msg)
	}
	return err
}
