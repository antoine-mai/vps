package services

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type fakeDockerRunner struct {
	calls   [][]string
	outputs map[string][]byte
	errs    map[string]error
}

func (f *fakeDockerRunner) Run(name string, args ...string) ([]byte, error) {
	cmd := append([]string{name}, args...)
	f.calls = append(f.calls, cmd)
	key := strings.Join(cmd, " ")
	if err, ok := f.errs[key]; ok {
		return f.outputs[key], err
	}
	if out, ok := f.outputs[key]; ok {
		return out, nil
	}
	return nil, nil
}

func TestDockerServiceManagerListMatchesFoldersAndLabels(t *testing.T) {
	baseDir := t.TempDir()
	redisDir := filepath.Join(baseDir, "redis")
	webDir := filepath.Join(baseDir, "web")
	stoppedDir := filepath.Join(baseDir, "worker")
	for _, dir := range []string{redisDir, webDir, stoppedDir} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(webDir, "docker-compose.yml"), []byte("services:\n  web:\n    image: nginx:alpine\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(stoppedDir, "Dockerfile"), []byte("FROM alpine\n"), 0644); err != nil {
		t.Fatal(err)
	}

	psOutput := strings.Join([]string{
		`{"ID":"111111111111","Names":"redis","Image":"redis:7-alpine","State":"running","Status":"Up 2 hours","Ports":"0.0.0.0:6379->6379/tcp","Labels":"mthan.app.path=` + redisDir + `"}`,
		`{"ID":"222222222222","Names":"web-app-1","Image":"nginx:alpine","State":"running","Status":"Up 10 minutes","Ports":"0.0.0.0:8080->80/tcp","Labels":"com.docker.compose.project.working_dir=` + webDir + `"}`,
		`{"ID":"333333333333","Names":"unrelated","Image":"busybox","State":"running","Status":"Up 1 minute","Ports":"","Labels":""}`,
	}, "\n")

	runner := &fakeDockerRunner{
		outputs: map[string][]byte{
			"docker ps -a --format json": []byte(psOutput),
		},
	}
	mgr := &DockerServiceManager{baseDir: baseDir, runner: runner}
	list := mgr.List()

	if len(list) != 3 {
		t.Fatalf("expected 3 services in %s, got %d: %+v", baseDir, len(list), list)
	}

	byName := map[string]Container{}
	for _, item := range list {
		byName[item.Name] = item
	}

	if byName["redis"].ID != "111111111111" || byName["redis"].State != "running" || byName["redis"].Engine != "docker" {
		t.Fatalf("unexpected redis service: %+v", byName["redis"])
	}
	if byName["web"].ID != "222222222222" || byName["web"].Runtime != "compose" || byName["web"].Path != webDir {
		t.Fatalf("unexpected web service: %+v", byName["web"])
	}
	if byName["worker"].State != "stopped" || byName["worker"].Runtime != "dockerfile" || byName["worker"].Path != stoppedDir {
		t.Fatalf("unexpected worker service: %+v", byName["worker"])
	}
}

func TestDockerServiceManagerActionsAndDefinitionFiles(t *testing.T) {
	baseDir := t.TempDir()
	composeDir := filepath.Join(baseDir, "api")
	if err := os.MkdirAll(composeDir, 0755); err != nil {
		t.Fatal(err)
	}
	composePath := filepath.Join(composeDir, "docker-compose.yml")
	if err := os.WriteFile(composePath, []byte("services:\n  api:\n    image: alpine\n"), 0644); err != nil {
		t.Fatal(err)
	}

	runner := &fakeDockerRunner{
		outputs: map[string][]byte{
			"docker ps -a --format json": []byte(""),
		},
	}
	mgr := &DockerServiceManager{baseDir: baseDir, runner: runner}

	if err := mgr.Action("api", "start"); err != nil {
		t.Fatalf("start compose failed: %v", err)
	}
	if len(runner.calls) < 2 {
		t.Fatalf("expected docker compose up call, got %+v", runner.calls)
	}
	last := strings.Join(runner.calls[len(runner.calls)-1], " ")
	if last != "docker compose -f "+composePath+" up -d" {
		t.Fatalf("unexpected compose start command: %s", last)
	}

	df, err := mgr.Dockerfile("api")
	if err != nil {
		t.Fatalf("read compose file failed: %v", err)
	}
	if df.Path != composePath || !strings.Contains(df.Content, "image: alpine") {
		t.Fatalf("unexpected definition file: %+v", df)
	}

	updated, err := mgr.WriteDockerfile("api", "services:\n  api:\n    image: nginx:alpine\n")
	if err != nil {
		t.Fatalf("write compose file failed: %v", err)
	}
	if updated.Path != composePath {
		t.Fatalf("unexpected written path: %s", updated.Path)
	}

	if err := mgr.Action("api", "delete"); err != nil {
		t.Fatalf("delete compose service failed: %v", err)
	}
	if _, err := os.Stat(composeDir); !os.IsNotExist(err) {
		t.Fatalf("expected %s to be deleted", composeDir)
	}
}
