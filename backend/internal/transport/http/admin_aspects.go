package httpapi

import (
	"encoding/json"
	"net/http"

	"github.com/pouyatavakoli/safe-step/backend/internal/models"
	"github.com/pouyatavakoli/safe-step/backend/internal/service"
)

func (a *adminAPI) aspects(w http.ResponseWriter, r *http.Request) {
	user, _ := currentUser(r.Context())
	aspects, err := a.service.AdminAspects(user.ID)
	a.writeAspects(w, http.StatusOK, aspects, err)
}

type addAspectRequest struct {
	Label string `json:"label"`
}

func (a *adminAPI) addAspect(w http.ResponseWriter, r *http.Request) {
	var req addAspectRequest
	if err := readJSON(w, r, &req); err != nil {
		a.writeError(w, err)
		return
	}
	user, _ := currentUser(r.Context())
	aspects, err := a.service.AddAspect(user.ID, req.Label)
	a.writeAspects(w, http.StatusCreated, aspects, err)
}

type updateAspectRequest struct {
	// RawMessage distinguishes an omitted label from an explicit null.
	Label    json.RawMessage `json:"label"`
	IsActive *bool           `json:"is_active"`
}

func (a *adminAPI) updateAspect(w http.ResponseWriter, r *http.Request) {
	id, ok := userPathID(r)
	if !ok {
		a.writeError(w, service.ErrInvalid)
		return
	}
	var req updateAspectRequest
	if err := readJSON(w, r, &req); err != nil {
		a.writeError(w, err)
		return
	}
	label, ok := optionalLabel(req.Label)
	if !ok {
		a.writeError(w, service.ErrInvalid)
		return
	}
	user, _ := currentUser(r.Context())
	aspects, err := a.service.UpdateAspect(user.ID, id, label, req.IsActive)
	a.writeAspects(w, http.StatusOK, aspects, err)
}

// writeAspects answers the full list of aspects, or the error.
func (a *adminAPI) writeAspects(w http.ResponseWriter, status int, aspects []models.Aspect, err error) {
	if err != nil {
		a.writeError(w, err)
		return
	}
	a.writeJSON(w, status, newAspectsResponse(aspects))
}

// optionalLabel decodes a raw label field. An omitted field gives nil; an
// explicit null gives an empty string, which the service rejects.
func optionalLabel(raw json.RawMessage) (*string, bool) {
	if raw == nil {
		return nil, true
	}
	var value string
	if err := json.Unmarshal(raw, &value); err != nil {
		return nil, false
	}
	return &value, true
}
