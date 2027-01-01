package httpapi

import (
	"net/http"

	"github.com/pouyatavakoli/safe-step/backend/internal/service"
)

type notificationsAPI struct {
	*api
	service *service.Service
}

type notificationsResponse struct {
	Items []service.NotificationItem `json:"items"`
	Total int                        `json:"total"`
}

func (n *notificationsAPI) list(w http.ResponseWriter, r *http.Request) {
	user, _ := currentUser(r.Context())
	limit, offset := parsePage(r.URL.Query())

	items, total, err := n.service.Notifications(user.ID, limit, offset)
	if err != nil {
		n.writeError(w, err)
		return
	}

	n.writeJSON(w, http.StatusOK, notificationsResponse{
		Items: items,
		Total: total,
	})
}

func (n *notificationsAPI) markRead(w http.ResponseWriter, r *http.Request) {
	user, _ := currentUser(r.Context())

	if err := n.service.MarkNotificationsRead(user.ID); err != nil {
		n.writeError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
