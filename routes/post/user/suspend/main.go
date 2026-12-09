package suspend

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"mthan/vps/services"
)

type request struct {
	Username  string `json:"username"`
	Suspended bool   `json:"suspended"`
	Reason    string `json:"reason"`
}

type response struct {
	Status    string `json:"status"`
	Username  string `json:"username"`
	Suspended bool   `json:"suspended"`
}

func Handler(suspendSvc *services.UserSuspendService, sessions *services.SessionService, cronSvc *services.CronTaskService) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if suspendSvc == nil {
			http.Error(w, "suspend service unavailable", http.StatusInternalServerError)
			return
		}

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

		var err error
		if req.Suspended {
			err = suspendSvc.Suspend(username, req.Reason, sessions)
		} else {
			err = suspendSvc.Unsuspend(username, cronSvc)
		}
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		writeJSON(w, http.StatusOK, response{
			Status:    "ok",
			Username:  username,
			Suspended: req.Suspended,
		})
	})
}

type expirationRequest struct {
	Username  string `json:"username"`
	ExpiresAt string `json:"expiresAt"`
}

func ExpirationHandler(suspendSvc *services.UserSuspendService, sessions *services.SessionService) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if suspendSvc == nil {
			http.Error(w, "suspend service unavailable", http.StatusInternalServerError)
			return
		}

		var req expirationRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "invalid request body", http.StatusBadRequest)
			return
		}

		username := strings.TrimSpace(req.Username)
		if username == "" {
			http.Error(w, "username is required", http.StatusBadRequest)
			return
		}

		rawExpires := strings.TrimSpace(req.ExpiresAt)
		var parsed *time.Time
		if rawExpires != "" {
			t, err := time.Parse(time.RFC3339, rawExpires)
			if err != nil {
				http.Error(w, "invalid expiresAt timestamp (expected RFC3339)", http.StatusBadRequest)
				return
			}
			utc := t.UTC()
			parsed = &utc
		}

		if err := suspendSvc.SetExpiration(username, parsed); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		if parsed != nil && !parsed.After(time.Now().UTC()) {
			suspendSvc.SuspendExpiredUsers(sessions)
		}

		formatted := ""
		if parsed != nil {
			formatted = parsed.Format(time.RFC3339)
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"status":    "ok",
			"username":  username,
			"expiresAt": formatted,
		})
	})
}

func writeJSON(w http.ResponseWriter, statusCode int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	if err := json.NewEncoder(w).Encode(payload); err != nil {
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
	}
}
