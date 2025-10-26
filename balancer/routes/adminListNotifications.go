package routes

import (
	"encoding/json"
	"net/http"

	"github.com/juice-shop/multi-juicer/balancer/pkg/bundle"
	"github.com/juice-shop/multi-juicer/balancer/pkg/notification"
)

func handleNotifications(bundle *bundle.Bundle, ns *notification.NotificationService) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = ns.LoadFromStore(r.Context())
		list := ns.GetNotifications()
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{"notifications": list})
	})
}
