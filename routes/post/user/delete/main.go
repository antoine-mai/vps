package delete

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os/exec"
	"os/user"
	"strings"
	"time"

	"mthan/vps/services"
)

type request struct {
	Username string `json:"username"`
}

type response struct {
	Status string `json:"status"`
}

func Handler(settings *services.SettingsService) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req request
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "invalid request body", http.StatusBadRequest)
			return
		}

		username := strings.TrimSpace(req.Username)
		if username == "" {
			http.Error(w, "username is required", http.StatusBadRequest)
			return
		}
		if username == "root" {
			http.Error(w, "cannot delete root user", http.StatusBadRequest)
			return
		}

		uid := ""
		if u, err := user.Lookup(username); err == nil {
			if u.Uid == "0" {
				http.Error(w, "cannot delete root user", http.StatusBadRequest)
				return
			}
			uid = u.Uid
		}

		// Stop user services, linger, sessions, and any running processes before userdel.
		stopUserProcesses(username, uid)

		// Run userdel -r <username>
		ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
		defer cancel()
		cmd := exec.CommandContext(ctx, "userdel", "-r", username)
		if output, err := cmd.CombinedOutput(); err != nil {
			msg := strings.TrimSpace(string(output))
			if procs := listRemainingProcesses(username); procs != "" {
				msg = fmt.Sprintf("%s (remaining processes: %s)", msg, procs)
			}
			http.Error(w, "failed to delete user: "+msg, http.StatusInternalServerError)
			return
		}

		_ = services.DeleteUserCaddyfile(username)
		cleanupUserDatabaseRecords(settings, username)

		writeJSON(w, http.StatusOK, response{
			Status: "ok",
		})
	})
}

func stopUserProcesses(username, uid string) {
	// 1. Remove user crontab so scheduled tasks cannot respawn processes.
	runBestEffort(5*time.Second, "crontab", "-r", "-u", username)

	// 2. Stop and disable any per-user mthan-vps systemd instance.
	runBestEffort(10*time.Second, "systemctl", "disable", "--now", "mthan-vps@"+username+".service")

	// 3. Disable systemd linger (keeps user@UID.service alive for rootless Podman).
	runBestEffort(10*time.Second, "loginctl", "disable-linger", username)

	// 4. Terminate user sessions and stop the user's systemd manager & slice cgroup.
	runBestEffort(10*time.Second, "loginctl", "terminate-user", username)
	if uid != "" {
		runBestEffort(10*time.Second, "systemctl", "stop", "user@"+uid+".service")
		runBestEffort(10*time.Second, "systemctl", "stop", "user-"+uid+".slice")
	}

	// 5. Gracefully terminate remaining processes, then force-kill if any persist.
	if !hasUserProcesses(username) {
		return
	}
	runBestEffort(5*time.Second, "pkill", "-TERM", "-u", username)
	if waitForNoUserProcesses(username, 2*time.Second) {
		return
	}

	runBestEffort(5*time.Second, "pkill", "-KILL", "-u", username)
	_ = waitForNoUserProcesses(username, 3*time.Second)
}

func runBestEffort(timeout time.Duration, name string, args ...string) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	_ = exec.CommandContext(ctx, name, args...).Run()
}

func hasUserProcesses(username string) bool {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	err := exec.CommandContext(ctx, "pgrep", "-u", username).Run()
	return err == nil
}

func waitForNoUserProcesses(username string, timeout time.Duration) bool {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if !hasUserProcesses(username) {
			return true
		}
		time.Sleep(200 * time.Millisecond)
	}
	return !hasUserProcesses(username)
}

func listRemainingProcesses(username string) string {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, "ps", "-u", username, "-o", "pid=,comm=").Output()
	if err != nil {
		return ""
	}
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	parts := make([]string, 0, len(lines))
	for _, line := range lines {
		fields := strings.Fields(line)
		if len(fields) >= 2 {
			parts = append(parts, fields[0]+"/"+fields[1])
		}
	}
	return strings.Join(parts, ", ")
}

func cleanupUserDatabaseRecords(settings *services.SettingsService, username string) {
	if settings == nil || settings.DB() == nil {
		return
	}
	db := settings.DB()
	_, _ = db.Exec("DELETE FROM cron_tasks WHERE owner = ?", username)
	_, _ = db.Exec("DELETE FROM user_limits WHERE username = ?", username)
	_, _ = db.Exec("DELETE FROM apis WHERE owner = ?", username)
	_, _ = db.Exec("DELETE FROM backup_storages WHERE owner = ?", username)
	_, _ = db.Exec("DELETE FROM suspended_users WHERE username = ?", username)
	_, _ = db.Exec("DELETE FROM user_expirations WHERE username = ?", username)
}

func writeJSON(w http.ResponseWriter, statusCode int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	if err := json.NewEncoder(w).Encode(payload); err != nil {
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
	}
}
