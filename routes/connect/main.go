package connect

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"mthan/vps/services"
)

type Dependencies struct {
	Auth          *services.AuthService
	Startup       services.StartupConfig
	Settings      *services.SettingsService
	System        *services.SystemService
	Update        *services.UpdateService
	MThanServices *services.MThanServicesManager
	VHosts        *services.VHostService
	VerifyRoot    func(password string) error
	// Optional test hooks (nil/empty in production)
	BridgeBaseURL string
	ReadBridgeEnv func() (string, error)
}

type connectRequest struct {
	Password      string          `json:"password"`
	Action        string          `json:"action"`
	ID            string          `json:"id"`
	ServiceAction string          `json:"serviceAction"`
	Lines         int             `json:"lines"`
	Content       string          `json:"content"`
	Restart       bool            `json:"restart"`
	Method        string          `json:"method"`
	Path          string          `json:"path"`
	Body          json.RawMessage `json:"body"`
}

func Register(mux *http.ServeMux, deps Dependencies) {
	if !deps.Startup.IsRoot {
		return
	}
	if deps.MThanServices == nil {
		deps.MThanServices = services.NewMThanServicesManager()
	}
	if deps.VHosts == nil {
		deps.VHosts = services.NewVHostService()
	}

	mux.HandleFunc("POST /", Handler(deps))
}

func Handler(deps Dependencies) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		rootPrefix := "/root"
		if deps.Settings != nil {
			rootPrefix = deps.Settings.RootRoute()
		}

		// Strict match against dynamic <RootRoute>/connect — no fallback.
		if r.URL.Path != rootPrefix+"/connect" {
			http.NotFound(w, r)
			return
		}

		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")

		var req connectRequest
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "invalid request body"})
			return
		}

		password := req.Password
		if strings.TrimSpace(password) == "" {
			writeJSON(w, http.StatusUnauthorized, map[string]any{"ok": false, "error": "root password is required"})
			return
		}

		if err := verifyRootPassword(deps, password); err != nil {
			writeJSON(w, http.StatusUnauthorized, map[string]any{"ok": false, "error": "invalid root password"})
			return
		}

		action := strings.TrimSpace(strings.ToLower(req.Action))
		if action == "" {
			action = "ping"
		}

		switch action {
		case "ping", "connect":
			hostname, _ := os.Hostname()
			writeJSON(w, http.StatusOK, map[string]any{
				"ok":        true,
				"hostname":  hostname,
				"rootRoute": rootPrefix,
				"timestamp": time.Now().UTC().Format(time.RFC3339),
			})
		case "system":
			if deps.System == nil {
				writeJSON(w, http.StatusServiceUnavailable, map[string]any{"ok": false, "error": "system service unavailable"})
				return
			}
			st, err := deps.System.Status()
			if err != nil {
				writeJSON(w, http.StatusInternalServerError, map[string]any{"ok": false, "error": err.Error()})
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{"ok": true, "system": st})
		case "apps":
			writeJSON(w, http.StatusOK, map[string]any{"ok": true, "apps": services.DetectApps()})
		case "services":
			list := deps.MThanServices.List(r.Context())
			writeJSON(w, http.StatusOK, map[string]any{"ok": true, "services": list})
		case "service_action":
			if err := deps.MThanServices.Action(r.Context(), req.ID, req.ServiceAction); err != nil {
				writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{"ok": true})
		case "service_logs":
			logs, err := deps.MThanServices.Logs(r.Context(), req.ID, req.Lines)
			if err != nil {
				writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{"ok": true, "logs": logs})
		case "service_env_get":
			path, content, err := deps.MThanServices.ReadEnv(req.ID)
			if err != nil {
				writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{"ok": true, "path": path, "content": content})
		case "service_env_set":
			path, err := deps.MThanServices.WriteEnv(r.Context(), req.ID, req.Content, req.Restart)
			if err != nil {
				writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{"ok": true, "path": path})
		case "vhosts":
			vhosts := deps.VHosts.List()
			writeJSON(w, http.StatusOK, map[string]any{"ok": true, "vhosts": vhosts})
		case "bridge_status":
			handleBridgeStatus(w, r, deps)
		case "bridge_admin":
			handleBridgeAdmin(w, r, deps, req)
		case "update_check":
			if deps.Update == nil {
				writeJSON(w, http.StatusServiceUnavailable, map[string]any{"ok": false, "error": "update service unavailable"})
				return
			}
			res, err := deps.Update.CheckUpdate(r.Context())
			if err != nil {
				writeJSON(w, http.StatusBadGateway, map[string]any{"ok": false, "error": err.Error()})
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{"ok": true, "update": res})
		case "self_update":
			if deps.Update == nil {
				writeJSON(w, http.StatusServiceUnavailable, map[string]any{"ok": false, "error": "update service unavailable"})
				return
			}
			res, err := deps.Update.SelfUpdate(r.Context())
			if err != nil {
				writeJSON(w, http.StatusBadGateway, map[string]any{"ok": false, "error": err.Error()})
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{"ok": true, "update": res})
		default:
			writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "unsupported action"})
		}
	}
}

func verifyRootPassword(deps Dependencies, password string) error {
	if deps.VerifyRoot != nil {
		return deps.VerifyRoot(password)
	}
	if deps.Auth == nil {
		return services.ErrInvalidCredentials
	}
	user, err := deps.Auth.AuthenticateLinuxUser(services.LoginCredentials{
		Username: "root",
		Password: password,
	})
	if err != nil {
		return err
	}
	if user.UID != 0 {
		return services.ErrInvalidCredentials
	}
	return nil
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func readBridgeEnvConfig(deps Dependencies) (adminToken string, port int, publicURL string) {
	port = 2206
	var raw string
	var err error
	if deps.ReadBridgeEnv != nil {
		raw, err = deps.ReadBridgeEnv()
	} else if deps.MThanServices != nil {
		_, raw, err = deps.MThanServices.ReadEnv("bridges")
	}
	if err != nil || strings.TrimSpace(raw) == "" {
		return "", port, ""
	}
	envMap := parseSimpleEnv(raw)
	adminToken = strings.TrimSpace(envMap["ADMIN_TOKEN"])
	publicURL = strings.TrimRight(strings.TrimSpace(envMap["PUBLIC_URL"]), "/")
	if bindAddr := strings.TrimSpace(envMap["BIND_ADDR"]); bindAddr != "" {
		if _, pStr, splitErr := net.SplitHostPort(bindAddr); splitErr == nil {
			if p, convErr := strconv.Atoi(pStr); convErr == nil && p > 0 && p <= 65535 {
				port = p
			}
		}
	}
	if pRaw := strings.TrimSpace(envMap["PORT"]); pRaw != "" {
		if p, convErr := strconv.Atoi(pRaw); convErr == nil && p > 0 && p <= 65535 {
			port = p
		}
	}
	return adminToken, port, publicURL
}

func parseSimpleEnv(raw string) map[string]string {
	out := make(map[string]string)
	for _, line := range strings.Split(raw, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		trimmed = strings.TrimPrefix(trimmed, "export ")
		idx := strings.IndexByte(trimmed, '=')
		if idx <= 0 {
			continue
		}
		k := strings.TrimSpace(trimmed[:idx])
		v := strings.TrimSpace(trimmed[idx+1:])
		if len(v) >= 2 && ((v[0] == '"' && v[len(v)-1] == '"') || (v[0] == '\'' && v[len(v)-1] == '\'')) {
			v = v[1 : len(v)-1]
		}
		out[k] = v
	}
	return out
}

func detectBridgePublicURL(deps Dependencies, port int, envPublicURL string) string {
	if envPublicURL != "" {
		return envPublicURL
	}
	if deps.VHosts == nil {
		return ""
	}
	portSuffix := fmt.Sprintf(":%d", port)
	for _, vh := range deps.VHosts.List() {
		host := strings.TrimSpace(vh.Hostname)
		if host == "" || strings.HasPrefix(host, ":") || strings.Contains(host, "*") {
			continue
		}
		matched := false
		for _, up := range vh.Upstreams {
			clean := strings.TrimSpace(strings.TrimPrefix(strings.TrimPrefix(up, "http://"), "https://"))
			if clean == portSuffix ||
				clean == "127.0.0.1"+portSuffix ||
				clean == "localhost"+portSuffix ||
				clean == "0.0.0.0"+portSuffix ||
				clean == "[::1]"+portSuffix {
				matched = true
				break
			}
		}
		if matched {
			scheme := "http"
			if vh.TLS {
				scheme = "https"
			}
			return scheme + "://" + host
		}
	}
	return ""
}

func bridgeLocalBaseURL(deps Dependencies, port int) string {
	if strings.TrimSpace(deps.BridgeBaseURL) != "" {
		return strings.TrimRight(strings.TrimSpace(deps.BridgeBaseURL), "/")
	}
	return fmt.Sprintf("http://127.0.0.1:%d", port)
}

func callLocalBridgeAdmin(ctx context.Context, baseURL, adminToken, method, path string, body []byte) (int, any, error) {
	var bodyReader io.Reader
	if len(body) > 0 && method != http.MethodGet && method != http.MethodHead {
		bodyReader = bytes.NewReader(body)
	}
	reqCtx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()

	httpReq, err := http.NewRequestWithContext(reqCtx, method, baseURL+path, bodyReader)
	if err != nil {
		return 0, nil, err
	}
	httpReq.Header.Set("Authorization", "Bearer "+adminToken)
	if bodyReader != nil {
		httpReq.Header.Set("Content-Type", "application/json")
	}

	client := &http.Client{Timeout: 8 * time.Second}
	resp, err := client.Do(httpReq)
	if err != nil {
		return 0, nil, err
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return resp.StatusCode, nil, err
	}

	var parsed any
	if len(bytes.TrimSpace(raw)) > 0 {
		if err := json.Unmarshal(raw, &parsed); err != nil {
			parsed = map[string]any{"raw": strings.TrimSpace(string(raw))}
		}
	}
	return resp.StatusCode, parsed, nil
}

func handleBridgeStatus(w http.ResponseWriter, r *http.Request, deps Dependencies) {
	var svc services.MThanServiceStatus
	if deps.MThanServices != nil {
		if st, ok := deps.MThanServices.Inspect(r.Context(), "bridges"); ok {
			svc = st
		}
	}
	adminToken, port, envPublicURL := readBridgeEnvConfig(deps)
	publicURL := detectBridgePublicURL(deps, port, envPublicURL)

	var health any
	var healthError string
	if (svc.Running || deps.BridgeBaseURL != "") && adminToken != "" {
		statusCode, data, err := callLocalBridgeAdmin(
			r.Context(),
			bridgeLocalBaseURL(deps, port),
			adminToken,
			http.MethodGet,
			"/api/admin/health",
			nil,
		)
		if err != nil {
			healthError = err.Error()
		} else if statusCode >= 400 {
			healthError = fmt.Sprintf("HTTP %d", statusCode)
		} else {
			health = data
		}
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"ok":            true,
		"service":       svc,
		"port":          port,
		"publicUrl":     publicURL,
		"hasAdminToken": adminToken != "",
		"health":        health,
		"healthError":   healthError,
	})
}

func handleBridgeAdmin(w http.ResponseWriter, r *http.Request, deps Dependencies, req connectRequest) {
	method := strings.ToUpper(strings.TrimSpace(req.Method))
	if method == "" {
		method = http.MethodGet
	}
	switch method {
	case http.MethodGet, http.MethodPost, http.MethodPatch, http.MethodDelete:
	default:
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "unsupported bridge method"})
		return
	}

	cleanPath := strings.TrimSpace(req.Path)
	if !strings.HasPrefix(cleanPath, "/api/admin/") ||
		strings.Contains(cleanPath, "..") ||
		strings.ContainsAny(cleanPath, "\r\n ") ||
		strings.Contains(cleanPath, "://") {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "invalid bridge admin path"})
		return
	}

	adminToken, port, envPublicURL := readBridgeEnvConfig(deps)
	if adminToken == "" {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "bridges ADMIN_TOKEN is not configured"})
		return
	}
	publicURL := detectBridgePublicURL(deps, port, envPublicURL)

	statusCode, data, err := callLocalBridgeAdmin(
		r.Context(),
		bridgeLocalBaseURL(deps, port),
		adminToken,
		method,
		cleanPath,
		req.Body,
	)
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]any{"ok": false, "error": err.Error(), "publicUrl": publicURL})
		return
	}

	if statusCode >= 400 {
		errMsg := fmt.Sprintf("HTTP %d", statusCode)
		if m, ok := data.(map[string]any); ok {
			if e, ok := m["error"].(string); ok && e != "" {
				errMsg = e
			}
		}
		writeJSON(w, statusCode, map[string]any{
			"ok":        false,
			"status":    statusCode,
			"error":     errMsg,
			"data":      data,
			"publicUrl": publicURL,
		})
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"ok":        true,
		"status":    statusCode,
		"data":      data,
		"publicUrl": publicURL,
	})
}
