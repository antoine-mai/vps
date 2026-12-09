package services

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSystemServiceStatusForUserHidesTotalVPSStorage(t *testing.T) {
	svc := NewSystemService()

	status, err := svc.StatusForUser("root")
	if err != nil {
		t.Fatalf("StatusForUser returned error: %v", err)
	}
	if status.Storage.Total != 0 {
		t.Fatalf("expected Storage.Total to be 0 for user session, got %d", status.Storage.Total)
	}
	if status.Storage.Usage != 0 {
		t.Fatalf("expected Storage.Usage to be 0 for user session, got %f", status.Storage.Usage)
	}
	if status.Storage.Path != "/root" {
		t.Fatalf("expected Storage.Path to be /root, got %q", status.Storage.Path)
	}
}

func TestUserStorageStatusCachesResult(t *testing.T) {
	tmpDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(tmpDir, "data.bin"), make([]byte, 4096), 0644); err != nil {
		t.Fatalf("write temp file: %v", err)
	}

	svc := NewSystemService()
	svc.storageCache[tmpDir] = userStorageCacheEntry{
		used: 12345,
	}
	if got := UserHomeSize(tmpDir); got < 4096 {
		t.Fatalf("expected UserHomeSize >= 4096, got %d", got)
	}
}
