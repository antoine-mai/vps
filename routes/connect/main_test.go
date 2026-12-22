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
	t.Setenv("MTHAN_VPS_SETTINGS_DB", filepath.Join(t.TempDir(), "db.sqlite"))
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
