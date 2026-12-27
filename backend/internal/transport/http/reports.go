package httpapi

import (
	"net/http"
)

type reportRequest struct {
	Reason  string `json:"reason"`
	Details string `json:"details"`
}

// reportContent reports a visible post or comment.
func (c *contentAPI) reportContent(w http.ResponseWriter, r *http.Request) {
	// The service refuses hidden content too, but as not allowed.
	item, ok := c.visibleContent(w, r)
	if !ok {
		return
	}
	c.report(w, r, item.Content.ID, c.service.Report)
}

func (c *contentAPI) reportUser(w http.ResponseWriter, r *http.Request) {
	if id, ok := c.reportedID(w, r); ok {
		c.report(w, r, id, c.service.ReportUser)
	}
}

func (c *contentAPI) reportCat(w http.ResponseWriter, r *http.Request) {
	if id, ok := c.reportedID(w, r); ok {
		c.report(w, r, id, c.service.ReportCat)
	}
}

// reportedID reads the ID in the path. Otherwise it answers the request and
// returns false.
func (c *contentAPI) reportedID(w http.ResponseWriter, r *http.Request) (uint, bool) {
	id, ok := userPathID(r)
	if !ok {
		c.writeErrorStatus(w, http.StatusBadRequest, "invalid", "invalid request")
	}
	return id, ok
}

// report reads the request and saves it with save.
func (c *contentAPI) report(
	w http.ResponseWriter,
	r *http.Request,
	id uint,
	save func(reporterID, targetID uint, reason, details string) error,
) {
	var req reportRequest
	if err := readJSON(w, r, &req); err != nil {
		c.writeError(w, err)
		return
	}
	user, _ := currentUser(r.Context())
	if err := save(user.ID, id, req.Reason, req.Details); err != nil {
		c.writeError(w, err)
		return
	}
	c.writeJSON(w, http.StatusCreated, struct{}{})
}
