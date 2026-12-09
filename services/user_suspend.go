package services

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"os/exec"
	"os/user"
	"strings"
	"time"
)

type SuspendedUser struct {
	Username    string `json:"username"`
	Reason      string `json:"reason"`
	SuspendedAt string `json:"suspendedAt"`
}

type UserSuspendService struct {
	db *sql.DB
}

func NewUserSuspendService(db *sql.DB) (*UserSuspendService, error) {
	if db == nil {
		return nil, errors.New("database is nil")
	}
	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS suspended_users (
		username     TEXT PRIMARY KEY,
		reason       TEXT NOT NULL DEFAULT '',
		suspended_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
	)`); err != nil {
		return nil, err
	}
	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS user_expirations (
		username   TEXT PRIMARY KEY,
		expires_at TEXT NOT NULL,
		updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
	)`); err != nil {
		return nil, err
	}
	return &UserSuspendService{db: db}, nil
}

func (s *UserSuspendService) ListSuspended() (map[string]SuspendedUser, error) {
	result := make(map[string]SuspendedUser)
	rows, err := s.db.Query(`SELECT username, reason, suspended_at FROM suspended_users`)
	if err != nil {
		return result, err
	}
	defer rows.Close()

	for rows.Next() {
		var item SuspendedUser
		if err := rows.Scan(&item.Username, &item.Reason, &item.SuspendedAt); err == nil {
			result[item.Username] = item
		}
	}
	return result, rows.Err()
}

func (s *UserSuspendService) IsSuspended(username string) bool {
	if s == nil || s.db == nil || username == "" {
		return false
	}
	var found string
	err := s.db.QueryRow(`SELECT username FROM suspended_users WHERE username = ?`, username).Scan(&found)
	return err == nil && found == username
}

func (s *UserSuspendService) DeleteRecord(username string) error {
	if s == nil || s.db == nil || username == "" {
		return nil
	}
	_, _ = s.db.Exec(`DELETE FROM user_expirations WHERE username = ?`, username)
	_, err := s.db.Exec(`DELETE FROM suspended_users WHERE username = ?`, username)
	return err
}

func (s *UserSuspendService) ListExpirations() (map[string]string, error) {
	result := make(map[string]string)
	if s == nil || s.db == nil {
		return result, nil
	}
	rows, err := s.db.Query(`SELECT username, expires_at FROM user_expirations`)
	if err != nil {
		return result, err
	}
	defer rows.Close()

	for rows.Next() {
		var username, expiresAt string
		if err := rows.Scan(&username, &expiresAt); err == nil && expiresAt != "" {
			result[username] = expiresAt
		}
	}
	return result, rows.Err()
}

func (s *UserSuspendService) SetExpiration(username string, expiresAt *time.Time) error {
	username = strings.TrimSpace(username)
	if username == "" {
		return errors.New("username is required")
	}
	if username == "root" {
		return errors.New("cannot set expiration for root user")
	}
	if expiresAt == nil {
		_, err := s.db.Exec(`DELETE FROM user_expirations WHERE username = ?`, username)
		return err
	}
	formatted := expiresAt.UTC().Format(time.RFC3339)
	_, err := s.db.Exec(
		`INSERT INTO user_expirations (username, expires_at, updated_at) VALUES (?, ?, CURRENT_TIMESTAMP)
		 ON CONFLICT(username) DO UPDATE SET expires_at = excluded.expires_at, updated_at = CURRENT_TIMESTAMP`,
		username, formatted,
	)
	return err
}

func (s *UserSuspendService) SuspendExpiredUsers(sessions *SessionService) {
	if s == nil || s.db == nil {
		return
	}
	expirations, err := s.ListExpirations()
	if err != nil || len(expirations) == 0 {
		return
	}
	now := time.Now().UTC()
	for username, rawExpires := range expirations {
		t, parseErr := time.Parse(time.RFC3339, rawExpires)
		if parseErr != nil {
			continue
		}
		if !t.After(now) && !s.IsSuspended(username) {
			_ = s.Suspend(username, "Account expired", sessions)
		}
	}
}

func (s *UserSuspendService) StartExpirationWatcher(ctx context.Context, sessions *SessionService) {
	if s == nil || s.db == nil {
		return
	}
	go func() {
		s.SuspendExpiredUsers(sessions)
		ticker := time.NewTicker(1 * time.Minute)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				s.SuspendExpiredUsers(sessions)
			}
		}
	}()
}

// Suspend locks the user's Linux account, revokes panel sessions, stops running Podman
// containers & user processes (without deleting any data), pauses Caddy hosts, and
// clears active crontab (while preserving tasks in SQLite).
func (s *UserSuspendService) Suspend(username, reason string, sessions *SessionService) error {
	username = strings.TrimSpace(username)
	reason = strings.TrimSpace(reason)
	if username == "" {
		return errors.New("username is required")
	}
	if username == "root" {
		return errors.New("cannot suspend root user")
	}

	u, err := user.Lookup(username)
	if err != nil {
		return errors.New("user not found")
	}
	if u.Uid == "0" {
		return errors.New("cannot suspend root user")
	}

	// 1. Lock Linux password (blocks SSH password login and web panel login).
	if output, err := runSuspendCmd(10*time.Second, "usermod", "-L", username); err != nil {
		msg := strings.TrimSpace(string(output))
		if msg != "" {
			return errors.New("failed to lock user account: " + msg)
		}
		return err
	}

	// 2. Persist suspended state in SQLite.
	if _, err := s.db.Exec(
		`INSERT INTO suspended_users (username, reason, suspended_at) VALUES (?, ?, CURRENT_TIMESTAMP)
		 ON CONFLICT(username) DO UPDATE SET reason = excluded.reason, suspended_at = CURRENT_TIMESTAMP`,
		username, reason,
	); err != nil {
		return err
	}

	// 3. Revoke active web panel sessions.
	if sessions != nil {
		sessions.RevokeUser(username)
	}

	// 4. Pause cron jobs (tasks remain in SQLite for restore on unsuspend).
	_, _ = runSuspendCmd(5*time.Second, "crontab", "-r", "-u", username)

	// 5. Stop running Podman containers cleanly (non-destructive).
	containerSvc := NewContainerService()
	_, _ = containerSvc.runForOwnerWithTimeout(30*time.Second, "podman", username, "stop", "-a", "-t", "10")

	// 6. Disable linger and stop user manager / active sessions so services stay paused across reboots.
	_, _ = runSuspendCmd(10*time.Second, "loginctl", "disable-linger", username)
	_, _ = runSuspendCmd(10*time.Second, "loginctl", "terminate-user", username)
	if u.Uid != "" {
		_, _ = runSuspendCmd(10*time.Second, "systemctl", "stop", "user@"+u.Uid+".service")
	}

	// 7. Pause user's Caddy hosts without deleting configuration.
	_ = SuspendUserCaddyfile(username)

	return nil
}

// Unsuspend unlocks the user's Linux account, restores Podman linger and containers,
// re-enables Caddy hosts, and re-syncs cron tasks from SQLite.
func (s *UserSuspendService) Unsuspend(username string, cronSvc *CronTaskService) error {
	username = strings.TrimSpace(username)
	if username == "" {
		return errors.New("username is required")
	}
	if username == "root" {
		return errors.New("cannot unsuspend root user")
	}

	u, err := user.Lookup(username)
	if err != nil {
		return errors.New("user not found")
	}

	// 1. Unlock Linux account (only fails if account has no password; ignore unlock error when passwordless).
	_, _ = runSuspendCmd(10*time.Second, "usermod", "-U", username)

	// 2. Remove suspended record from SQLite (and clear any past expiration so watcher won't immediately re-suspend).
	if _, err := s.db.Exec(`DELETE FROM suspended_users WHERE username = ?`, username); err != nil {
		return err
	}
	var rawExpires string
	if err := s.db.QueryRow(`SELECT expires_at FROM user_expirations WHERE username = ?`, username).Scan(&rawExpires); err == nil {
		if t, parseErr := time.Parse(time.RFC3339, rawExpires); parseErr == nil && !t.After(time.Now().UTC()) {
			_, _ = s.db.Exec(`DELETE FROM user_expirations WHERE username = ?`, username)
		}
	}

	// 3. Re-enable linger, restart systemd user manager, and start all stopped rootless Podman containers.
	_, _ = runSuspendCmd(10*time.Second, "loginctl", "enable-linger", username)
	if u.Uid != "" {
		_, _ = runSuspendCmd(10*time.Second, "systemctl", "start", "user@"+u.Uid+".service")
		runtimeDir := "/run/user/" + u.Uid
		for i := 0; i < 15; i++ {
			if _, statErr := os.Stat(runtimeDir); statErr == nil {
				break
			}
			time.Sleep(200 * time.Millisecond)
		}
	}
	containerSvc := NewContainerService()
	_, _ = containerSvc.runForOwnerWithTimeout(60*time.Second, "podman", username, "start", "--all")

	// 4. Restore Caddy hosts and reload Caddy.
	_ = UnsuspendUserCaddyfile(username)

	// 5. Restore enabled cron tasks from SQLite back to system crontab.
	if cronSvc != nil {
		_ = cronSvc.SyncCrontab(username)
	}

	return nil
}

func runSuspendCmd(timeout time.Duration, name string, args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	return exec.CommandContext(ctx, name, args...).CombinedOutput()
}
