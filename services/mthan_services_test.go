package services

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestMThanServicesListAndUpdateDetection(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]string{
			"version":   "20261222120000",
			"buildTime": "2026-12-22T12:00:00Z",
		})
	}))
	defer srv.Close()

	dir := t.TempDir()
	binPath := filepath.Join(dir, "mthan-bridge")
	verPath := filepath.Join(dir, "version.json")
	envPath := filepath.Join(dir, "env")
	if err := os.WriteFile(binPath, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(verPath, []byte(`{"version":"20261222090000","buildTime":"2026-12-22T09:00:00Z"}`), 0o644); err != nil {
		t.Fatal(err)
	}

	mgr := &MThanServicesManager{
		specs: []MThanServiceSpec{
			{
				ID:          "bridges",
				Name:        "MThan Bridges",
				Domain:      "bridges.vps.mthan.net",
				BinaryName:  "mthan-bridge",
				BinaryPath:  binPath,
				ServiceUnit: "mthan-bridge-nonexistent-test.service",
				EnvPath:     envPath,
				VersionPath: verPath,
				VersionURL:  srv.URL,
			},
		},
		httpClient:  srv.Client(),
		remoteCache: make(map[string]cachedRemoteVersion),
	}

	list := mgr.List(context.Background())
	if len(list) != 1 {
		t.Fatalf("expected 1 service, got %d", len(list))
	}
	if !list[0].Installed {
		t.Fatalf("expected installed=true")
	}
	if !list[0].UpdateAvailable {
		t.Fatalf("expected updateAvailable=true (local %s vs remote %s)", list[0].LocalVersion, list[0].RemoteVersion)
	}

	if _, err := mgr.WriteEnv(context.Background(), "bridges", "BIND_ADDR=0.0.0.0:2206\n", false); err != nil {
		t.Fatalf("WriteEnv failed: %v", err)
	}
	_, content, err := mgr.ReadEnv("bridges")
	if err != nil || content != "BIND_ADDR=0.0.0.0:2206\n" {
		t.Fatalf("unexpected env read: %q, err=%v", content, err)
	}
}
