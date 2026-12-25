package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

type MThanServiceSpec struct {
	ID            string `json:"id"`
	Name          string `json:"name"`
	Description   string `json:"description"`
	BinaryName    string `json:"binaryName"`
	BinaryPath    string `json:"binaryPath"`
	ServiceUnit   string `json:"serviceUnit"`
	EnvPath       string `json:"envPath"`
	VersionPath   string `json:"versionPath"`
	DefaultPort   int    `json:"defaultPort"`
	InstallURL    string `json:"-"`
	VersionURL    string `json:"-"`
	GitHubRepo    string `json:"-"`
	InstallScript string `json:"-"`
}

type MThanServiceStatus struct {
	MThanServiceSpec
	Installed       bool   `json:"installed"`
	Running         bool   `json:"running"`
	Enabled         bool   `json:"enabled"`
	LocalVersion    string `json:"localVersion"`
	LocalBuildTime  string `json:"localBuildTime"`
	RemoteVersion   string `json:"remoteVersion"`
	RemoteBuildTime string `json:"remoteBuildTime"`
	UpdateAvailable bool   `json:"updateAvailable"`
}

type mthanVersionPayload struct {
	Version   string `json:"version"`
	BuildTime string `json:"buildTime"`
}

type cachedRemoteVersion struct {
	payload mthanVersionPayload
	expires time.Time
	failed  bool
}

var defaultMThanServices = []MThanServiceSpec{
	{
		ID:          "bridges",
		Name:        "Bridges",
		Description: "Token-gated Rust WebSocket & SSH bridge daemon.",
		BinaryName:  "mthan-bridge",
		BinaryPath:  "/opt/mthan-services/bridges/mthan-bridge",
		ServiceUnit: "mthan-bridge.service",
		EnvPath:     "/opt/mthan-services/bridges/.env",
		VersionPath: "/opt/mthan-services/bridges/version.json",
		DefaultPort: 2206,
		InstallURL:  "https://vps.mthan.net/service/bridges/install.sh",
		VersionURL:  "https://vps.mthan.net/service/bridges/dist/version.json",
	},
	{
		ID:          "databases",
		Name:        "Databases",
		Description: "Unified HTTP database gateway for SQLite and PostgreSQL.",
		BinaryName:  "mthan-dbs",
		BinaryPath:  "/opt/mthan-services/databases/mthan-dbs",
		ServiceUnit: "mthan-dbs.service",
		EnvPath:     "/opt/mthan-services/databases/.env",
		VersionPath: "/opt/mthan-services/databases/version.json",
		DefaultPort: 8787,
		InstallURL:  "https://vps.mthan.net/service/databases/install.sh",
		VersionURL:  "https://vps.mthan.net/service/databases/dist/version.json",
	},
	{
		ID:          "ntfy",
		Name:        "ntfy",
		Description: "Self-hosted ntfy.sh HTTP pub-sub push notification server.",
		BinaryName:  "mthan-ntfy",
		BinaryPath:  "/opt/mthan-services/ntfy/mthan-ntfy",
		ServiceUnit: "mthan-ntfy.service",
		EnvPath:     "/opt/mthan-services/ntfy/.env",
		VersionPath: "/opt/mthan-services/ntfy/version.json",
		DefaultPort: 2586,
		InstallURL:  "https://vps.mthan.net/service/ntfy/install.sh",
		VersionURL:  "https://vps.mthan.net/service/ntfy/dist/version.json",
	},
}

type MThanServicesManager struct {
	specs       []MThanServiceSpec
	httpClient  *http.Client
	mu          sync.Mutex
	remoteCache map[string]cachedRemoteVersion
	refreshing  map[string]bool
}

func NewMThanServicesManager() *MThanServicesManager {
	specs := make([]MThanServiceSpec, len(defaultMThanServices))
	copy(specs, defaultMThanServices)
	return &MThanServicesManager{
		specs:       specs,
		httpClient:  &http.Client{Timeout: 3 * time.Second},
		remoteCache: make(map[string]cachedRemoteVersion),
		refreshing:  make(map[string]bool),
	}
}

func (m *MThanServicesManager) findSpec(id string) (MThanServiceSpec, bool) {
	for _, s := range m.specs {
		if s.ID == id {
			return s, true
		}
	}
	return MThanServiceSpec{}, false
}

func (m *MThanServicesManager) List(ctx context.Context) []MThanServiceStatus {
	out := make([]MThanServiceStatus, len(m.specs))
	var wg sync.WaitGroup
	for i, spec := range m.specs {
		wg.Add(1)
		go func(idx int, s MThanServiceSpec) {
			defer wg.Done()
			out[idx] = m.inspect(ctx, s)
		}(i, spec)
	}
	wg.Wait()
	return out
}

func (m *MThanServicesManager) Inspect(ctx context.Context, id string) (MThanServiceStatus, bool) {
	spec, ok := m.findSpec(id)
	if !ok {
		return MThanServiceStatus{}, false
	}
	return m.inspect(ctx, spec), true
}

func (m *MThanServicesManager) inspect(ctx context.Context, spec MThanServiceSpec) MThanServiceStatus {
	st := MThanServiceStatus{
		MThanServiceSpec: spec,
	}

	if info, err := os.Stat(spec.BinaryPath); err == nil && !info.IsDir() {
		st.Installed = true
	}

	if st.Installed {
		_, st.Running = serviceStatus([]string{spec.ServiceUnit})
		enCtx, cancel := context.WithTimeout(ctx, time.Second)
		st.Enabled = exec.CommandContext(enCtx, "systemctl", "is-enabled", "--quiet", spec.ServiceUnit).Run() == nil
		cancel()

		if local, err := readVersionFile(spec.VersionPath); err == nil {
			st.LocalVersion = local.Version
			st.LocalBuildTime = local.BuildTime
		}
	}

	if remote, err := m.fetchRemoteVersion(ctx, spec); err == nil {
		st.RemoteVersion = remote.Version
		st.RemoteBuildTime = remote.BuildTime
		if st.Installed && remote.Version != "" {
			st.UpdateAvailable = isRemoteNewer(st.LocalVersion, st.LocalBuildTime, remote.Version, remote.BuildTime)
		}
	}

	return st
}

func isRemoteNewer(localVer, localTime, remoteVer, remoteTime string) bool {
	if localVer == "" && localTime == "" {
		return remoteVer != "" || remoteTime != ""
	}
	if localTime != "" && remoteTime != "" {
		tLocal, err1 := time.Parse(time.RFC3339, localTime)
		tRemote, err2 := time.Parse(time.RFC3339, remoteTime)
		if err1 == nil && err2 == nil {
			return tRemote.After(tLocal)
		}
	}
	return remoteVer != "" && remoteVer != localVer
}

func readVersionFile(path string) (mthanVersionPayload, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return mthanVersionPayload{}, err
	}
	var p mthanVersionPayload
	if err := json.Unmarshal(raw, &p); err != nil {
		return mthanVersionPayload{}, err
	}
	return p, nil
}

func (m *MThanServicesManager) fetchRemoteVersion(ctx context.Context, spec MThanServiceSpec) (mthanVersionPayload, error) {
	now := time.Now()
	m.mu.Lock()
	cached, hasCached := m.remoteCache[spec.ID]
	if hasCached && now.Before(cached.expires) {
		m.mu.Unlock()
		if cached.failed {
			return mthanVersionPayload{}, errors.New("remote version check recently failed")
		}
		return cached.payload, nil
	}
	// Stale-while-revalidate: return stale cached version immediately and refresh in background
	if hasCached && !cached.failed {
		if m.refreshing == nil {
			m.refreshing = make(map[string]bool)
		}
		if !m.refreshing[spec.ID] {
			m.refreshing[spec.ID] = true
			go func(s MThanServiceSpec) {
				bgCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
				defer cancel()
				_, _ = m.fetchRemoteVersionNow(bgCtx, s)
				m.mu.Lock()
				delete(m.refreshing, s.ID)
				m.mu.Unlock()
			}(spec)
		}
		m.mu.Unlock()
		return cached.payload, nil
	}
	m.mu.Unlock()

	reqCtx, cancel := context.WithTimeout(ctx, 2500*time.Millisecond)
	defer cancel()
	return m.fetchRemoteVersionNow(reqCtx, spec)
}

func (m *MThanServicesManager) fetchRemoteVersionNow(ctx context.Context, spec MThanServiceSpec) (mthanVersionPayload, error) {
	url := spec.VersionURL
	isGitHub := spec.GitHubRepo != ""
	if isGitHub && url == "" {
		url = fmt.Sprintf("https://api.github.com/repos/%s/releases/latest", spec.GitHubRepo)
	}
	if url == "" {
		return mthanVersionPayload{}, errors.New("no remote version URL configured")
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return mthanVersionPayload{}, err
	}
	if isGitHub {
		req.Header.Set("User-Agent", "mthan-vps")
		req.Header.Set("Accept", "application/vnd.github+json")
	}
	resp, err := m.httpClient.Do(req)
	if err != nil {
		m.cacheRemoteFailure(spec.ID)
		return mthanVersionPayload{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		m.cacheRemoteFailure(spec.ID)
		return mthanVersionPayload{}, fmt.Errorf("version check returned HTTP %d", resp.StatusCode)
	}

	var payload mthanVersionPayload
	if isGitHub {
		var gh struct {
			TagName     string `json:"tag_name"`
			PublishedAt string `json:"published_at"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&gh); err != nil {
			m.cacheRemoteFailure(spec.ID)
			return mthanVersionPayload{}, err
		}
		payload = mthanVersionPayload{
			Version:   strings.TrimSpace(gh.TagName),
			BuildTime: strings.TrimSpace(gh.PublishedAt),
		}
	} else {
		if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
			m.cacheRemoteFailure(spec.ID)
			return mthanVersionPayload{}, err
		}
	}

	m.mu.Lock()
	m.remoteCache[spec.ID] = cachedRemoteVersion{
		payload: payload,
		expires: time.Now().Add(5 * time.Minute),
		failed:  false,
	}
	m.mu.Unlock()
	return payload, nil
}

func (m *MThanServicesManager) cacheRemoteFailure(id string) {
	m.mu.Lock()
	// Keep previous good payload if we had one, just bump expiry to avoid hammering a dead upstream
	if existing, ok := m.remoteCache[id]; ok && !existing.failed {
		existing.expires = time.Now().Add(60 * time.Second)
		m.remoteCache[id] = existing
	} else {
		m.remoteCache[id] = cachedRemoteVersion{
			expires: time.Now().Add(60 * time.Second),
			failed:  true,
		}
	}
	m.mu.Unlock()
}

func (m *MThanServicesManager) Action(ctx context.Context, id, action string) error {
	spec, ok := m.findSpec(id)
	if !ok {
		return errors.New("unknown mthan service")
	}

	switch action {
	case "install":
		return m.installService(ctx, spec, false)
	case "update", "reinstall":
		return m.installService(ctx, spec, true)
	case "uninstall":
		return m.uninstallService(ctx, spec)
	case "start", "stop", "restart":
		cmdCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
		defer cancel()
		out, err := exec.CommandContext(cmdCtx, "systemctl", action, spec.ServiceUnit).CombinedOutput()
		if err != nil {
			return fmt.Errorf("systemctl %s %s failed: %s", action, spec.ServiceUnit, conciseCommandOutput(out))
		}
		return nil
	default:
		return errors.New("unsupported action")
	}
}

func (m *MThanServicesManager) installService(ctx context.Context, spec MThanServiceSpec, reinstall bool) error {
	if os.Geteuid() != 0 {
		return errors.New("installing services requires root privileges")
	}

	var scriptBytes []byte
	if spec.InstallScript != "" {
		scriptBytes = []byte(spec.InstallScript)
	} else {
		dlClient := &http.Client{Timeout: 60 * time.Second}
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, spec.InstallURL, nil)
		if err != nil {
			return err
		}
		resp, err := dlClient.Do(req)
		if err != nil {
			return fmt.Errorf("failed to download installer from %s: %w", spec.InstallURL, err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			return fmt.Errorf("installer download returned HTTP %d", resp.StatusCode)
		}
		scriptBytes, err = io.ReadAll(io.LimitReader(resp.Body, 512*1024))
		if err != nil {
			return err
		}
	}

	tmpScript, err := os.CreateTemp("", "mthan-svc-install-*.sh")
	if err != nil {
		return err
	}
	tmpPath := tmpScript.Name()
	defer os.Remove(tmpPath)

	if _, err := tmpScript.Write(scriptBytes); err != nil {
		_ = tmpScript.Close()
		return err
	}
	_ = tmpScript.Chmod(0o700)
	_ = tmpScript.Close()

	args := []string{tmpPath}
	if reinstall {
		args = append(args, "--reinstall")
	}

	cmdCtx, cancel := context.WithTimeout(ctx, 3*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(cmdCtx, "bash", args...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("install failed: %s", conciseCommandOutput(out))
	}

	// Bust cache and record installed version metadata
	m.mu.Lock()
	delete(m.remoteCache, spec.ID)
	m.mu.Unlock()

	if remote, err := m.fetchRemoteVersion(ctx, spec); err == nil && remote.Version != "" {
		_ = os.MkdirAll(filepath.Dir(spec.VersionPath), 0o755)
		if raw, err := json.MarshalIndent(remote, "", "  "); err == nil {
			_ = os.WriteFile(spec.VersionPath, append(raw, '\n'), 0o644)
		}
	}

	return nil
}

func (m *MThanServicesManager) uninstallService(ctx context.Context, spec MThanServiceSpec) error {
	if os.Geteuid() != 0 {
		return errors.New("uninstalling services requires root privileges")
	}
	cmdCtx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	_ = exec.CommandContext(cmdCtx, "systemctl", "stop", spec.ServiceUnit).Run()
	_ = exec.CommandContext(cmdCtx, "systemctl", "disable", spec.ServiceUnit).Run()
	_ = os.Remove(filepath.Join("/etc/systemd/system", spec.ServiceUnit))
	_ = os.Remove(spec.BinaryPath)
	_ = os.Remove(spec.VersionPath)
	_ = exec.CommandContext(cmdCtx, "systemctl", "daemon-reload").Run()
	return nil
}

func (m *MThanServicesManager) Logs(ctx context.Context, id string, lines int) (string, error) {
	spec, ok := m.findSpec(id)
	if !ok {
		return "", errors.New("unknown mthan service")
	}
	if lines <= 0 || lines > 1000 {
		lines = 150
	}
	cmdCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	out, err := exec.CommandContext(cmdCtx, "journalctl", "-u", spec.ServiceUnit, "-n", fmt.Sprintf("%d", lines), "--no-pager").CombinedOutput()
	if err != nil && len(out) == 0 {
		return "", fmt.Errorf("failed to read journalctl logs: %w", err)
	}
	return strings.TrimSpace(string(out)), nil
}

func (m *MThanServicesManager) ReadEnv(id string) (string, string, error) {
	spec, ok := m.findSpec(id)
	if !ok {
		return "", "", errors.New("unknown mthan service")
	}
	raw, err := os.ReadFile(spec.EnvPath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return spec.EnvPath, "", nil
		}
		return spec.EnvPath, "", err
	}
	return spec.EnvPath, string(raw), nil
}

func (m *MThanServicesManager) WriteEnv(ctx context.Context, id, content string, restart bool) (string, error) {
	spec, ok := m.findSpec(id)
	if !ok {
		return "", errors.New("unknown mthan service")
	}
	if err := os.MkdirAll(filepath.Dir(spec.EnvPath), 0o755); err != nil {
		return spec.EnvPath, err
	}
	if err := os.WriteFile(spec.EnvPath, []byte(content), 0o600); err != nil {
		return spec.EnvPath, err
	}
	if restart {
		_ = m.Action(ctx, id, "restart")
	}
	return spec.EnvPath, nil
}
