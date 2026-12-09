package list

import (
	"encoding/json"
	"net/http"

	"mthan/vps/services"
)

func Handler(suspendSvc *services.UserSuspendService) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		users, err := services.HomeUsersWithAccess()
		if err != nil {
			http.Error(w, "linux users could not be loaded", http.StatusInternalServerError)
			return
		}

		if suspendSvc != nil {
			if suspendedMap, sErr := suspendSvc.ListSuspended(); sErr == nil {
				for i := range users {
					if info, ok := suspendedMap[users[i].Username]; ok {
						users[i].Suspended = true
						users[i].SuspendedReason = info.Reason
					}
				}
			}
			if expMap, eErr := suspendSvc.ListExpirations(); eErr == nil {
				for i := range users {
					if exp, ok := expMap[users[i].Username]; ok {
						users[i].ExpiresAt = exp
					}
				}
			}
		}

		writeJSON(w, http.StatusOK, map[string]any{
			"status": "ok",
			"users":  users,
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
