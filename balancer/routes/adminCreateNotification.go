package routes

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/juice-shop/multi-juicer/balancer/pkg/bundle"
	"github.com/juice-shop/multi-juicer/balancer/pkg/notification"
	"github.com/juice-shop/multi-juicer/balancer/pkg/teamcookie"
)

func handleAdminCreateNotification(bundle *bundle.Bundle, ns *notification.NotificationService) http.Handler {
	type payload struct {
		Title   string `json:"title"`
		Message string `json:"message"`
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		team, err := teamcookie.GetTeamFromRequest(bundle, r)
		if err != nil || team != "admin" {
			http.Error(w, "", http.StatusUnauthorized)
			return
		}

		var p payload
		if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
			http.Error(w, "invalid body", http.StatusBadRequest)
			return
		}
		if p.Message == "" {
			http.Error(w, "message required", http.StatusBadRequest)
			return
		}
		_, err = ns.AddAndPersist(r.Context(), notification.Notification{Title: p.Title, Message: p.Message, CreatedAt: time.Now()})
		if err != nil {
			bundle.Log.Printf("failed to save notifications: %v", err)
			http.Error(w, "unable to save notification", http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusCreated)
	})
}
