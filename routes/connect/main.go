package connect

import (
	"encoding/json"
	"net/http"
	"os"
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
}

type connectRequest struct {
	Password      string `json:"password"`
	Action        string `json:"action"`
	ID            string `json:"id"`
	ServiceAction string `json:"serviceAction"`
	Lines         int    `json:"lines"`
	Content       string `json:"content"`
	Restart       bool   `json:"restart"`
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
