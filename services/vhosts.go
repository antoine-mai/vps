package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

var ErrVHostNotFound = errors.New("vhost not found")
var ErrVHostUpdateFailed = errors.New("caddy configuration update failed")

const (
	CaddyUsersDir     = "/etc/caddy/mthan-users"
	CaddySuspendedDir = "/etc/caddy/mthan-users-suspended"
	CaddyfilePath     = "/etc/caddy/Caddyfile"
	CaddyImportDir    = "import /etc/caddy/mthan-users/*"
)

func UserCaddyfilePath(username string) string {
	return filepath.Join(CaddyUsersDir, username+".caddy")
}

func ListCaddyUsers() []string {
	return listCaddyUsersInDir(CaddyUsersDir)
}

func listCaddyUsersInDir(dir string) []string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return []string{}
	}
	users := make([]string, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if strings.HasPrefix(name, ".") || !strings.HasSuffix(name, ".caddy") {
			continue
		}
		username := strings.TrimSuffix(name, ".caddy")
		if username == "" {
			continue
		}
		users = append(users, username)
	}
	sort.Slice(users, func(i, j int) bool {
		if users[i] == "root" && users[j] != "root" {
			return true
		}
		if users[j] == "root" && users[i] != "root" {
			return false
		}
		return users[i] < users[j]
	})
	return users
}

func SuspendedUserCaddyfilePath(username string) string {
	return filepath.Join(CaddySuspendedDir, username+".caddy")
}

func reloadCaddyConfig() {
	if err := exec.Command("caddy", "reload", "--config", CaddyfilePath, "--adapter", "caddyfile").Run(); err != nil {
		_ = exec.Command("systemctl", "reload", "caddy").Run()
	}
}

func CreateUserCaddyfile(username string) error {
	if err := EnsureCaddyMThanUsers(); err != nil {
		return err
	}
	path := UserCaddyfilePath(username)
	if _, err := os.Stat(path); err == nil {
		return nil
	}
	content := fmt.Sprintf("# Virtual hosts for user: %s\n", username)
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		return err
	}
	_ = exec.Command("caddy", "reload", "--config", CaddyfilePath).Run()
	return nil
}

func DeleteUserCaddyfile(username string) error {
	path := UserCaddyfilePath(username)
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		return err
	}
	_ = os.Remove(path + ".suspended")
	_ = os.Remove(SuspendedUserCaddyfilePath(username))
	reloadCaddyConfig()
	return nil
}

func SuspendUserCaddyfile(username string) error {
	path := UserCaddyfilePath(username)
	legacySuspendedPath := path + ".suspended"
	suspendedPath := SuspendedUserCaddyfilePath(username)

	if err := os.MkdirAll(CaddySuspendedDir, 0755); err != nil {
		return err
	}

	// Migrate any legacy backup out of /etc/caddy/mthan-users/ so `import /etc/caddy/mthan-users/*`
	// never loads both the backup and the suspended placeholder at the same time.
	if _, err := os.Stat(legacySuspendedPath); err == nil {
		if _, dstErr := os.Stat(suspendedPath); os.IsNotExist(dstErr) {
			if err := os.Rename(legacySuspendedPath, suspendedPath); err != nil {
				return err
			}
		} else {
			_ = os.Remove(legacySuspendedPath)
		}
	}

	// Back up the original Caddyfile only if no backup exists yet,
	// so re-suspending never overwrites the real configuration.
	if _, err := os.Stat(suspendedPath); os.IsNotExist(err) {
		if _, statErr := os.Stat(path); statErr == nil {
			if err := os.Rename(path, suspendedPath); err != nil {
				return err
			}
		} else {
			return nil
		}
	}

	original, err := os.ReadFile(suspendedPath)
	if err != nil {
		return err
	}

	if placeholder := buildSuspendedCaddyfile(string(original)); placeholder != "" {
		if err := os.WriteFile(path, []byte(placeholder), 0644); err != nil {
			return err
		}
	}
	reloadCaddyConfig()
	return nil
}

func UnsuspendUserCaddyfile(username string) error {
	path := UserCaddyfilePath(username)
	legacySuspendedPath := path + ".suspended"
	suspendedPath := SuspendedUserCaddyfilePath(username)

	if _, err := os.Stat(suspendedPath); err == nil {
		if err := os.Rename(suspendedPath, path); err != nil {
			return err
		}
		_ = os.Remove(legacySuspendedPath)
		reloadCaddyConfig()
		return nil
	}
	if _, err := os.Stat(legacySuspendedPath); err == nil {
		if err := os.Rename(legacySuspendedPath, path); err != nil {
			return err
		}
		reloadCaddyConfig()
	}
	return nil
}

func extractCaddySiteAddresses(content string) []string {
	var addresses []string
	depth, start := 0, -1
	var quote byte
	escaped, comment := false, false
	for i := 0; i < len(content); i++ {
		char := content[i]
		if comment {
			if char == '\n' {
				comment = false
			}
			continue
		}
		if escaped {
			escaped = false
			continue
		}
		if quote != 0 {
			if char == '\\' {
				escaped = true
			} else if char == quote {
				quote = 0
			}
			continue
		}
		if char == '#' {
			comment = true
			continue
		}
		if char == '"' || char == '\'' {
			quote = char
			continue
		}
		switch char {
		case '{':
			if depth == 0 {
				start = strings.LastIndex(content[:i], "\n") + 1
			}
			depth++
		case '}':
			if depth == 0 {
				continue
			}
			depth--
			if depth == 0 && start >= 0 {
				brace := strings.Index(content[start:i], "{")
				if brace >= 0 {
					label := strings.TrimSpace(content[start : start+brace])
					if label != "" && !strings.HasPrefix(label, "(") {
						for _, raw := range strings.Split(label, ",") {
							addr := strings.TrimSpace(raw)
							if addr != "" && !strings.HasPrefix(addr, "(") {
								addresses = append(addresses, addr)
							}
						}
					}
				}
				start = -1
			}
		}
	}
	return uniqueStrings(addresses)
}

func buildSuspendedCaddyfile(originalContent string) string {
	addresses := extractCaddySiteAddresses(originalContent)
	if len(addresses) == 0 {
		return ""
	}
	const suspendedHTML = `<!DOCTYPE html><html lang='en'><head><meta charset='utf-8'><meta name='viewport' content='width=device-width, initial-scale=1'><title>Account Suspended</title><style>*{box-sizing:border-box;margin:0;padding:0}body{min-height:100vh;display:flex;align-items:center;justify-content:center;background:#09090b;color:#f4f4f5;font-family:-apple-system,BlinkMacSystemFont,Segoe UI,Roboto,sans-serif;padding:24px}.card{max-width:460px;width:100%;background:#18181b;border:1px solid #27272a;border-radius:12px;padding:36px 32px;text-align:center;box-shadow:0 20px 50px rgba(0,0,0,.4)}.badge{display:inline-block;padding:4px 12px;border-radius:999px;background:rgba(245,158,11,.15);color:#fbbf24;border:1px solid rgba(245,158,11,.3);font-size:12px;font-weight:600;letter-spacing:.04em;text-transform:uppercase;margin-bottom:16px}h1{font-size:22px;font-weight:700;margin-bottom:10px}p{font-size:14px;line-height:1.6;color:#a1a1aa}</style></head><body><div class='card'><div class='badge'>503 Service Unavailable</div><h1>Account Suspended</h1><p>This website is temporarily unavailable because the hosting account has been suspended. Please contact the server administrator for assistance.</p></div></body></html>`
	return fmt.Sprintf("# Account suspended by MThan VPS\n%s {\n\theader Content-Type \"text/html; charset=utf-8\"\n\theader Retry-After \"3600\"\n\trespond %q 503\n}\n", strings.Join(addresses, ", "), suspendedHTML)
}

func EnsureCaddyMThanUsers() error {
	if os.Geteuid() != 0 {
		return nil
	}

	if _, err := exec.LookPath("caddy"); err != nil {
		if _, statErr := os.Stat("/etc/caddy"); statErr != nil {
			return nil
		}
	}

	if err := os.MkdirAll(CaddyUsersDir, 0755); err != nil {
		return err
	}

	// Migrate files from legacy /etc/caddy/Caddyfile.d/mthan-users if it exists
	oldDir := "/etc/caddy/Caddyfile.d/mthan-users"
	if fi, statErr := os.Stat(oldDir); statErr == nil && fi.IsDir() {
		if entries, readErr := os.ReadDir(oldDir); readErr == nil {
			for _, entry := range entries {
				oldPath := filepath.Join(oldDir, entry.Name())
				newPath := filepath.Join(CaddyUsersDir, entry.Name())
				if _, err := os.Stat(newPath); os.IsNotExist(err) {
					_ = os.Rename(oldPath, newPath)
				}
			}
		}
	}

	content, err := os.ReadFile(CaddyfilePath)
	if os.IsNotExist(err) {
		_ = os.MkdirAll("/etc/caddy", 0755)
		return os.WriteFile(CaddyfilePath, []byte(CaddyImportDir+"\n"), 0644)
	}
	if err != nil {
		return err
	}

	text := string(content)
	oldImport := "import /etc/caddy/Caddyfile.d/mthan-users/*"
	if strings.Contains(text, oldImport) {
		text = strings.ReplaceAll(text, oldImport, CaddyImportDir)
		_ = os.WriteFile(CaddyfilePath, []byte(text), 0644)
	}
	if !strings.Contains(text, CaddyImportDir) {
		updated := strings.TrimRight(text, "\r\n") + "\n\n" + CaddyImportDir + "\n"
		if err := os.WriteFile(CaddyfilePath, []byte(updated), 0644); err != nil {
			return err
		}
		_ = exec.Command("caddy", "reload", "--config", CaddyfilePath).Run()
	}

	if users, uErr := HomeUsers(); uErr == nil {
		for _, u := range users {
			if u.Username != "" && u.Username != "root" {
				userPath := UserCaddyfilePath(u.Username)
				if _, statErr := os.Stat(userPath); os.IsNotExist(statErr) {
					_ = os.WriteFile(userPath, []byte(fmt.Sprintf("# Virtual hosts for user: %s\n", u.Username)), 0644)
				}
			}
		}
	}

	return nil
}

type PublicPort struct {
	Port      int    `json:"port"`
	Protocol  string `json:"protocol"`
	Server    string `json:"server"`
	Listening bool   `json:"listening"`
}

type VHost struct {
	Hostname    string   `json:"hostname"`
	Aliases     []string `json:"aliases"`
	Server      string   `json:"server"`
	Owner       string   `json:"owner"`
	Listen      []string `json:"listen"`
	TLS         bool     `json:"tls"`
	Upstreams   []string `json:"upstreams"`
	Roots       []string `json:"roots"`
	ConfigFiles []string `json:"configFiles"`
}

type VHostSummary struct {
	Hostname    string   `json:"hostname"`
	Aliases     []string `json:"aliases"`
	Server      string   `json:"server"`
	Owner       string   `json:"owner"`
	Listen      []string `json:"listen"`
	TLS         bool     `json:"tls"`
	ConfigFiles []string `json:"configFiles"`
}

type VHostStatus struct {
	Proxy       string       `json:"proxy"`
	PublicPorts []PublicPort `json:"publicPorts"`
	VHosts      int          `json:"vhosts"`
}

type commandRunner interface {
	Run(name string, args ...string) ([]byte, error)
}

type timedCommandRunner struct{}

func (timedCommandRunner) Run(name string, args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	return exec.CommandContext(ctx, name, args...).CombinedOutput()
}

type VHostService struct {
	runner commandRunner
}

func NewVHostService() *VHostService {
	_ = EnsureCaddyMThanUsers()
	return &VHostService{runner: timedCommandRunner{}}
}

func (s *VHostService) Status() VHostStatus {
	vhosts := s.List()
	ports := s.publicPorts()
	proxy := "caddy"
	return VHostStatus{Proxy: proxy, PublicPorts: ports, VHosts: len(vhosts)}
}

func (s *VHostService) List() []VHost {
	_ = EnsureCaddyMThanUsers()
	var all []VHost
	if output, err := s.runner.Run("caddy", "adapt", "--config", "/etc/caddy/Caddyfile"); err == nil {
		all = append(all, parseCaddyVHosts(output, "/etc/caddy/Caddyfile")...)
	}
	all = mergeVHosts(all)
	ownerMap := vhostOwnerMap()
	for i := range all {
		hostKey := strings.ToLower(all[i].Hostname)
		if info, ok := ownerMap[hostKey]; ok {
			all[i].Owner = info.owner
			all[i].ConfigFiles = []string{info.file}
		} else {
			found := false
			for _, alias := range all[i].Aliases {
				if info, ok := ownerMap[strings.ToLower(alias)]; ok {
					all[i].Owner = info.owner
					all[i].ConfigFiles = []string{info.file}
					found = true
					break
				}
			}
			if !found {
				for _, root := range all[i].Roots {
					if strings.HasPrefix(root, "/home/") {
						parts := strings.Split(strings.TrimPrefix(root, "/home/"), "/")
						if len(parts) > 0 && parts[0] != "" {
							all[i].Owner = parts[0]
							found = true
							break
						}
					}
				}
				if !found {
					all[i].Owner = "system"
				}
			}
		}
	}
	sort.Slice(all, func(i, j int) bool {
		if all[i].Owner == all[j].Owner {
			if all[i].Hostname == all[j].Hostname {
				return all[i].Server < all[j].Server
			}
			return all[i].Hostname < all[j].Hostname
		}
		return all[i].Owner < all[j].Owner
	})
	return all
}

func (s *VHostService) Summaries() []VHostSummary {
	vhosts := s.List()
	result := make([]VHostSummary, 0, len(vhosts))
	for _, host := range vhosts {
		result = append(result, VHostSummary{
			Hostname: host.Hostname, Aliases: host.Aliases, Server: host.Server,
			Owner: host.Owner, Listen: host.Listen, TLS: host.TLS,
			ConfigFiles: host.ConfigFiles,
		})
	}
	return result
}

func (s *VHostService) SummariesForOwner(owner string) []VHostSummary {
	all := s.Summaries()
	result := make([]VHostSummary, 0)
	for _, item := range all {
		if strings.EqualFold(item.Owner, owner) {
			result = append(result, item)
		}
	}
	return result
}

func (s *VHostService) Get(hostname string) (VHost, error) {
	_ = EnsureCaddyMThanUsers()
	hostname = strings.ToLower(strings.TrimSuffix(strings.TrimSpace(hostname), "."))
	for _, host := range s.List() {
		if strings.EqualFold(host.Hostname, hostname) || containsFold(host.Aliases, hostname) {
			return host, nil
		}
	}
	return VHost{}, ErrVHostNotFound
}

type CreateVHostInput struct {
	Hostname string   `json:"hostname"`
	Aliases  []string `json:"aliases"`
	Port     int      `json:"port"`
	Target   string   `json:"target"`
	TLS      *bool    `json:"tls"`
	Owner    string   `json:"owner"`
}

var domainRegex = regexp.MustCompile(`^[a-zA-Z0-9]([a-zA-Z0-9-]*[a-zA-Z0-9])?(\.[a-zA-Z0-9]([a-zA-Z0-9-]*[a-zA-Z0-9])?)*(:[0-9]+)?$`)

func CleanHostname(h string) string {
	h = strings.TrimSpace(h)
	h = strings.TrimPrefix(h, "http://")
	h = strings.TrimPrefix(h, "https://")
	h = strings.TrimSuffix(h, "/")
	h = strings.TrimSuffix(h, ".")
	return strings.ToLower(h)
}

func parseTargetPort(input CreateVHostInput) (string, error) {
	if input.Port > 0 {
		if input.Port > 65535 {
			return "", errors.New("port must be between 1 and 65535")
		}
		return fmt.Sprintf("localhost:%d", input.Port), nil
	}
	target := strings.TrimSpace(input.Target)
	if target == "" {
		return "", errors.New("target port is required")
	}
	if p, err := strconv.Atoi(target); err == nil {
		if p < 1 || p > 65535 {
			return "", errors.New("port must be between 1 and 65535")
		}
		return fmt.Sprintf("localhost:%d", p), nil
	}
	if strings.HasPrefix(target, ":") {
		return "localhost" + target, nil
	}
	if !strings.Contains(target, ":") {
		return "localhost:" + target, nil
	}
	return target, nil
}

func GenerateCaddySiteBlock(input CreateVHostInput) (string, error) {
	hostname := CleanHostname(input.Hostname)
	if hostname == "" || !domainRegex.MatchString(hostname) {
		return "", errors.New("invalid hostname format")
	}

	target, err := parseTargetPort(input)
	if err != nil {
		return "", err
	}

	var addresses []string
	useHTTP := input.TLS != nil && !*input.TLS

	if useHTTP {
		addresses = append(addresses, "http://"+hostname)
	} else {
		addresses = append(addresses, hostname)
	}

	for _, alias := range input.Aliases {
		clean := CleanHostname(alias)
		if clean != "" && domainRegex.MatchString(clean) && clean != hostname {
			if useHTTP {
				addresses = append(addresses, "http://"+clean)
			} else {
				addresses = append(addresses, clean)
			}
		}
	}

	header := strings.Join(addresses, ", ")

	var sb strings.Builder
	sb.WriteString(header)
	sb.WriteString(" {\n\treverse_proxy ")
	sb.WriteString(target)
	sb.WriteString("\n}\n")

	return sb.String(), nil
}

func (s *VHostService) CreateVHost(input CreateVHostInput) error {
	_ = EnsureCaddyMThanUsers()
	hostname := CleanHostname(input.Hostname)
	if hostname == "" || !domainRegex.MatchString(hostname) {
		return errors.New("invalid hostname format")
	}

	owner := strings.TrimSpace(input.Owner)
	if owner == "" {
		owner = "root"
	}
	input.Owner = owner

	// Check if hostname or aliases conflict with existing vhosts
	existingHosts := s.List()
	for _, h := range existingHosts {
		if strings.EqualFold(h.Hostname, hostname) || containsFold(h.Aliases, hostname) {
			return fmt.Errorf("hostname %q is already configured (owner: %s)", hostname, h.Owner)
		}
		for _, alias := range input.Aliases {
			cleanAlias := CleanHostname(alias)
			if cleanAlias != "" && (strings.EqualFold(h.Hostname, cleanAlias) || containsFold(h.Aliases, cleanAlias)) {
				return fmt.Errorf("alias %q is already configured (owner: %s)", cleanAlias, h.Owner)
			}
		}
	}

	block, err := GenerateCaddySiteBlock(input)
	if err != nil {
		return err
	}

	var targetPath string
	if owner == "root" || owner == "system" {
		targetPath = UserCaddyfilePath("root")
		_ = CreateUserCaddyfile("root")
	} else {
		targetPath = UserCaddyfilePath(owner)
		if err := CreateUserCaddyfile(owner); err != nil {
			return fmt.Errorf("could not create user caddyfile: %w", err)
		}
	}

	origContent, _ := os.ReadFile(targetPath)
	newContent := strings.TrimRight(string(origContent), "\r\n") + "\n\n" + block

	if err := os.WriteFile(targetPath, []byte(newContent), 0644); err != nil {
		return fmt.Errorf("could not write caddyfile: %w", err)
	}

	// Validate configuration if caddy binary is available
	if _, err := exec.LookPath("caddy"); err == nil {
		if output, vErr := s.runner.Run("caddy", "validate", "--config", CaddyfilePath); vErr != nil {
			_ = os.WriteFile(targetPath, origContent, 0644)
			errMsg := strings.TrimSpace(string(output))
			if errMsg == "" {
				errMsg = vErr.Error()
			}
			return fmt.Errorf("caddy validate failed: %s", errMsg)
		}
	}

	if err := s.Reload(); err != nil {
		_ = os.WriteFile(targetPath, origContent, 0644)
		_ = s.Reload()
		return fmt.Errorf("caddy reload failed: %w", err)
	}

	return nil
}

func (s *VHostService) Delete(hostname string, owner ...string) error {
	_ = EnsureCaddyMThanUsers()
	hostname = CleanHostname(hostname)
	if hostname == "" {
		return ErrVHostNotFound
	}

	if len(owner) > 0 && strings.TrimSpace(owner[0]) != "" && owner[0] != "root" && owner[0] != "system" {
		username := strings.TrimSpace(owner[0])
		userConfPath := UserCaddyfilePath(username)
		fileContent, err := os.ReadFile(userConfPath)
		if err != nil {
			return ErrVHostNotFound
		}
		updated, found := removeCaddySiteBlock(string(fileContent), hostname)
		if !found {
			return ErrVHostNotFound
		}
		if err := os.WriteFile(userConfPath, []byte(updated), 0644); err != nil {
			return err
		}
		if err := s.Reload(); err != nil {
			_ = os.WriteFile(userConfPath, fileContent, 0644)
			_ = s.Reload()
			return ErrVHostUpdateFailed
		}
		return nil
	}

	path := CaddyfilePath
	content, err := os.ReadFile(path)
	if err == nil {
		if updated, found := removeCaddySiteBlock(string(content), hostname); found {
			configs := NewAppConfigService()
			if _, writeErr := configs.Write("caddy", path, updated); writeErr != nil {
				return writeErr
			}
			if err := s.Reload(); err != nil {
				_, _ = configs.Write("caddy", path, string(content))
				_ = s.Reload()
				return ErrVHostUpdateFailed
			}
			return nil
		}
	}

	entries, readErr := os.ReadDir(CaddyUsersDir)
	if readErr == nil {
		for _, entry := range entries {
			if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".caddy") {
				continue
			}
			userConfPath := filepath.Join(CaddyUsersDir, entry.Name())
			fileContent, readErr := os.ReadFile(userConfPath)
			if readErr != nil {
				continue
			}
			if updated, found := removeCaddySiteBlock(string(fileContent), hostname); found {
				_ = os.WriteFile(userConfPath, []byte(updated), 0644)
				if err := s.Reload(); err != nil {
					_ = os.WriteFile(userConfPath, fileContent, 0644)
					_ = s.Reload()
					return ErrVHostUpdateFailed
				}
				return nil
			}
		}
	}

	return ErrVHostNotFound
}

func (s *VHostService) Reload() error {
	_ = EnsureCaddyMThanUsers()
	if _, err := s.runner.Run("caddy", "reload", "--config", "/etc/caddy/Caddyfile"); err != nil {
		return ErrVHostUpdateFailed
	}
	return nil
}

func removeCaddySiteBlock(content, hostname string) (string, bool) {
	depth, start := 0, -1
	var quote byte
	escaped, comment := false, false
	for i := 0; i < len(content); i++ {
		char := content[i]
		if comment {
			if char == '\n' {
				comment = false
			}
			continue
		}
		if escaped {
			escaped = false
			continue
		}
		if quote != 0 {
			if char == '\\' {
				escaped = true
			} else if char == quote {
				quote = 0
			}
			continue
		}
		if char == '#' {
			comment = true
			continue
		}
		if char == '"' || char == '\'' {
			quote = char
			continue
		}
		switch char {
		case '{':
			if depth == 0 {
				start = strings.LastIndex(content[:i], "\n") + 1
			}
			depth++
		case '}':
			if depth == 0 {
				continue
			}
			depth--
			if depth == 0 && start >= 0 {
				brace := strings.Index(content[start:i], "{")
				if brace < 0 {
					continue
				}
				label := strings.TrimSpace(content[start : start+brace])
				for _, address := range strings.Split(label, ",") {
					candidate := strings.TrimSpace(address)
					candidate = strings.TrimPrefix(candidate, "http://")
					candidate = strings.TrimPrefix(candidate, "https://")
					candidate = strings.Split(candidate, ":")[0]
					if strings.EqualFold(strings.TrimSuffix(candidate, "."), hostname) {
						end := i + 1
						for end < len(content) && (content[end] == '\n' || content[end] == '\r') {
							end++
						}
						return content[:start] + content[end:], true
					}
				}
				start = -1
			}
		}
	}
	return content, false
}

func (s *VHostService) publicPorts() []PublicPort {
	ports := []PublicPort{
		{Port: 80, Protocol: "http", Server: "unknown"},
		{Port: 443, Protocol: "https", Server: "unknown"},
	}
	output, err := s.runner.Run("ss", "-H", "-ltnp")
	if err != nil {
		return ports
	}
	for i := range ports {
		server, listening := serverForPort(string(output), ports[i].Port)
		ports[i].Server = server
		ports[i].Listening = listening
	}
	return ports
}

func serverForPort(output string, port int) (string, bool) {
	portPattern := regexp.MustCompile(`(?:\]:|:)(` + strconv.Itoa(port) + `)\s`)
	for _, line := range strings.Split(output, "\n") {
		if !portPattern.MatchString(line + " ") {
			continue
		}
		lower := strings.ToLower(line)
		for _, candidate := range []struct{ process, server string }{
			{"caddy", "caddy"}, {"apache2", "apache"}, {"httpd", "apache"},
		} {
			if strings.Contains(lower, `"`+candidate.process+`"`) {
				return candidate.server, true
			}
		}
		return "unknown", true
	}
	return "unknown", false
}

var apacheHostPattern = regexp.MustCompile(`(?m)port\s+(\d+)\s+namevhost\s+(\S+)\s+\((.+):\d+\)`)

func parseApacheVHosts(output string) []VHost {
	var result []VHost
	for _, match := range apacheHostPattern.FindAllStringSubmatch(output, -1) {
		port := match[1]
		result = append(result, VHost{
			Hostname: match[2], Server: "apache", Listen: []string{":" + port},
			TLS: port == "443", ConfigFiles: []string{match[3]},
		})
	}
	return result
}

func parseCaddyVHosts(output []byte, configFile string) []VHost {
	var config map[string]any
	if json.Unmarshal(output, &config) != nil {
		return nil
	}
	httpApp := nestedMap(config, "apps", "http")
	servers, _ := httpApp["servers"].(map[string]any)
	var result []VHost
	for _, rawServer := range servers {
		server, _ := rawServer.(map[string]any)
		listen := stringArray(server["listen"])
		routes, _ := server["routes"].([]any)
		for _, rawRoute := range routes {
			route, _ := rawRoute.(map[string]any)
			hosts := caddyRouteHosts(route)
			if len(hosts) == 0 {
				continue
			}
			upstreams, roots := caddyRouteTargets(route)
			result = append(result, VHost{
				Hostname: hosts[0], Aliases: hosts[1:], Server: "caddy", Listen: listen,
				TLS: listensTLS(listen), Upstreams: upstreams, Roots: roots,
				ConfigFiles: []string{configFile},
			})
		}
	}
	return result
}

func caddyRouteHosts(route map[string]any) []string {
	var hosts []string
	matchers, _ := route["match"].([]any)
	for _, raw := range matchers {
		matcher, _ := raw.(map[string]any)
		hosts = append(hosts, stringArray(matcher["host"])...)
	}
	return uniqueStrings(hosts)
}

func caddyRouteTargets(value any) ([]string, []string) {
	var upstreams, roots []string
	var walk func(any)
	walk = func(node any) {
		switch current := node.(type) {
		case []any:
			for _, child := range current {
				walk(child)
			}
		case map[string]any:
			if current["handler"] == "reverse_proxy" {
				for _, raw := range anyArray(current["upstreams"]) {
					upstream, _ := raw.(map[string]any)
					if dial, ok := upstream["dial"].(string); ok {
						upstreams = append(upstreams, dial)
					}
				}
			}
			if current["handler"] == "file_server" {
				if root, ok := current["root"].(string); ok {
					roots = append(roots, root)
				}
			}
			for _, child := range current {
				walk(child)
			}
		}
	}
	walk(value)
	return uniqueStrings(upstreams), uniqueStrings(roots)
}

func nestedMap(value map[string]any, keys ...string) map[string]any {
	current := value
	for _, key := range keys {
		next, _ := current[key].(map[string]any)
		current = next
	}
	return current
}

func anyArray(value any) []any { result, _ := value.([]any); return result }
func stringArray(value any) []string {
	var result []string
	for _, item := range anyArray(value) {
		if text, ok := item.(string); ok {
			result = append(result, text)
		}
	}
	return result
}

func listensTLS(listen []string) bool {
	for _, value := range listen {
		if strings.Contains(value, "443") || strings.EqualFold(value, "ssl") {
			return true
		}
	}
	return false
}

func mergeVHosts(input []VHost) []VHost {
	result := make([]VHost, 0, len(input))
	index := map[string]int{}
	for _, host := range input {
		host.Hostname = strings.ToLower(strings.TrimSuffix(host.Hostname, "."))
		key := host.Server + "\x00" + host.Hostname
		if existing, ok := index[key]; ok {
			current := &result[existing]
			current.Aliases = uniqueStrings(append(current.Aliases, host.Aliases...))
			current.Listen = uniqueStrings(append(current.Listen, host.Listen...))
			current.Upstreams = uniqueStrings(append(current.Upstreams, host.Upstreams...))
			current.Roots = uniqueStrings(append(current.Roots, host.Roots...))
			current.ConfigFiles = uniqueStrings(append(current.ConfigFiles, host.ConfigFiles...))
			current.TLS = current.TLS || host.TLS
			continue
		}
		index[key] = len(result)
		result = append(result, host)
	}
	return result
}

func uniqueStrings(values []string) []string {
	seen := map[string]bool{}
	result := make([]string, 0, len(values))
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value != "" && !seen[value] {
			seen[value] = true
			result = append(result, value)
		}
	}
	return result
}

func containsFold(values []string, target string) bool {
	for _, value := range values {
		if strings.EqualFold(value, target) {
			return true
		}
	}
	return false
}

func nonEmptySlice(value string) []string {
	if value == "" {
		return nil
	}
	return []string{value}
}

func vhostOwnerMap() map[string]struct{ owner, file string } {
	owners := make(map[string]struct{ owner, file string })
	entries, err := os.ReadDir(CaddyUsersDir)
	if err != nil {
		return owners
	}
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".caddy") {
			continue
		}
		username := strings.TrimSuffix(entry.Name(), ".caddy")
		filePath := filepath.Join(CaddyUsersDir, entry.Name())
		data, readErr := os.ReadFile(filePath)
		if readErr != nil {
			continue
		}
		hosts := extractCaddyHostnames(string(data))
		for _, h := range hosts {
			owners[h] = struct{ owner, file string }{owner: username, file: filePath}
		}
	}
	return owners
}

func extractCaddyHostnames(content string) []string {
	var hostnames []string
	depth, start := 0, -1
	var quote byte
	escaped, comment := false, false
	for i := 0; i < len(content); i++ {
		char := content[i]
		if comment {
			if char == '\n' {
				comment = false
			}
			continue
		}
		if escaped {
			escaped = false
			continue
		}
		if quote != 0 {
			if char == '\\' {
				escaped = true
			} else if char == quote {
				quote = 0
			}
			continue
		}
		if char == '#' {
			comment = true
			continue
		}
		if char == '"' || char == '\'' {
			quote = char
			continue
		}
		switch char {
		case '{':
			if depth == 0 {
				start = strings.LastIndex(content[:i], "\n") + 1
			}
			depth++
		case '}':
			if depth == 0 {
				continue
			}
			depth--
			if depth == 0 && start >= 0 {
				brace := strings.Index(content[start:i], "{")
				if brace >= 0 {
					label := strings.TrimSpace(content[start : start+brace])
					for _, address := range strings.Split(label, ",") {
						candidate := strings.TrimSpace(address)
						candidate = strings.TrimPrefix(candidate, "http://")
						candidate = strings.TrimPrefix(candidate, "https://")
						candidate = strings.Split(candidate, ":")[0]
						candidate = strings.ToLower(strings.TrimSuffix(candidate, "."))
						if candidate != "" {
							hostnames = append(hostnames, candidate)
						}
					}
				}
				start = -1
			}
		}
	}
	return hostnames
}
