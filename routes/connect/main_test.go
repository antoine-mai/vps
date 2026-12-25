package connect

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"mthan/vps/services"
)

func TestHiddenConnectRouteFollowsDynamicRootRoute(t *testing.T) {
	t.Setenv("SETTINGS_DB_PATH", filepath.Join(t.TempDir(), "db.sqlite"))
	settings, err := services.NewSettingsService()
	if err != nil {
		t.Fatalf("NewSettingsService failed: %v", err)
	}

	mux := http.NewServeMux()
	Register(mux, Dependencies{
		Startup:  services.StartupConfig{IsRoot: true},
		Settings: settings,
		VerifyRoot: func(password string) error {
			if password == "root-secret" {
				return nil
			}
			return errors.New("invalid password")
		},
	})

	call := func(path string, payload map[string]any) *httptest.ResponseRecorder {
		raw, _ := json.Marshal(payload)
		req := httptest.NewRequest(http.MethodPost, path, bytes.NewReader(raw))
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		return rec
	}

	// Default /root/connect with wrong password -> 401
	if rec := call("/root/connect", map[string]any{"password": "wrong"}); rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", rec.Code)
	}

	// Default /root/connect with valid root password -> 200
	if rec := call("/root/connect", map[string]any{"password": "root-secret", "action": "ping"}); rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d %s", rec.Code, rec.Body.String())
	}

	// Change general_root_route -> /stealth-99
	if err := settings.Set("general_root_route", "/stealth-99"); err != nil {
		t.Fatal(err)
	}

	// Old /root/connect must return 404 (no fallback!)
	if rec := call("/root/connect", map[string]any{"password": "root-secret"}); rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404 on old /root/connect after route change, got %d", rec.Code)
	}

	// New /stealth-99/connect must return 200
	if rec := call("/stealth-99/connect", map[string]any{"password": "root-secret", "action": "ping"}); rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on /stealth-99/connect, got %d %s", rec.Code, rec.Body.String())
	}
}

func TestBridgeStatusAndAdminProxy(t *testing.T) {
	t.Setenv("SETTINGS_DB_PATH", filepath.Join(t.TempDir(), "db.sqlite"))
	settings, err := services.NewSettingsService()
	if err != nil {
		t.Fatalf("NewSettingsService failed: %v", err)
	}

	mockBridge := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer test-admin-tok" {
			w.WriteHeader(http.StatusUnauthorized)
			_ = json.NewEncoder(w).Encode(map[string]any{"error": "unauthorized"})
			return
		}
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/api/admin/health":
			_ = json.NewEncoder(w).Encode(map[string]any{"ok": true, "version": "0.2.0", "bridges": 2, "connected_users": 1})
		case r.Method == http.MethodGet && r.URL.Path == "/api/admin/bridges":
			_ = json.NewEncoder(w).Encode(map[string]any{"bridges": []map[string]any{{"id": "b1", "name": "office"}}})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer mockBridge.Close()

	mux := http.NewServeMux()
	Register(mux, Dependencies{
		Startup:       services.StartupConfig{IsRoot: true},
		Settings:      settings,
		BridgeBaseURL: mockBridge.URL,
		ReadBridgeEnv: func() (string, error) {
			return "BIND_ADDR=0.0.0.0:2206\nADMIN_TOKEN=test-admin-tok\nPUBLIC_URL=https://bridge1.mthan.net\n", nil
		},
		VerifyRoot: func(password string) error {
			if password == "root-secret" {
				return nil
			}
			return errors.New("invalid")
		},
	})

	call := func(payload map[string]any) *httptest.ResponseRecorder {
		raw, _ := json.Marshal(payload)
		req := httptest.NewRequest(http.MethodPost, "/root/connect", bytes.NewReader(raw))
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		return rec
	}

	// bridge_status returns health + publicUrl
	rec := call(map[string]any{"password": "root-secret", "action": "bridge_status"})
	if rec.Code != http.StatusOK {
		t.Fatalf("bridge_status expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var statusResp map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &statusResp); err != nil {
		t.Fatal(err)
	}
	if statusResp["publicUrl"] != "https://bridge1.mthan.net" {
		t.Fatalf("unexpected publicUrl: %v", statusResp["publicUrl"])
	}
	health, _ := statusResp["health"].(map[string]any)
	if health == nil || health["version"] != "0.2.0" {
		t.Fatalf("expected health v0.2.0, got %v", statusResp["health"])
	}

	// bridge_admin proxies /api/admin/bridges
	rec = call(map[string]any{"password": "root-secret", "action": "bridge_admin", "method": "GET", "path": "/api/admin/bridges"})
	if rec.Code != http.StatusOK {
		t.Fatalf("bridge_admin expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	// bridge_admin rejects paths outside /api/admin/
	rec = call(map[string]any{"password": "root-secret", "action": "bridge_admin", "method": "GET", "path": "/etc/passwd"})
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid path, got %d", rec.Code)
	}
}
