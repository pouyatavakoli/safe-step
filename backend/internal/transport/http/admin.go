package httpapi

import (
	"net/http"
	"strconv"
	"time"

	"github.com/pouyatavakoli/safe-step/backend/internal/models"
	"github.com/pouyatavakoli/safe-step/backend/internal/service"
)

// adminAPI serves the admin area. RequireAdmin must run before each handler.
// The service checks the permission, because it can be limited to a city.
type adminAPI struct {
	*api
	service *service.Service
}

// statsResponse matches the frontend Stats type.
type statsResponse struct {
	OpenReports         int64 `json:"open_reports"`
	PendingApplications int64 `json:"pending_applications"`
	OpenNeighborhoods   int64 `json:"open_neighborhoods"`
	BannedUsers         int64 `json:"banned_users"`
}

type placeResponse struct {
	CitySlug         string `json:"city_slug"`
	NeighborhoodSlug string `json:"neighborhood_slug"`
}

// activityResponse matches the frontend Activity type.
type activityResponse struct {
	ID        uint           `json:"id"`
	Actor     string         `json:"actor"`
	Action    string         `json:"action"`
	Target    string         `json:"target"`
	Place     *placeResponse `json:"place"`
	CreatedAt time.Time      `json:"created_at"`
}

// adminUserResponse matches the frontend AdminUser type.
type adminUserResponse struct {
	publicUserResponse
	Role service.Role `json:"role"`
	Ban  *banResponse `json:"ban"`
}

func newAdminUserResponse(user service.AdminUser) adminUserResponse {
	return adminUserResponse{
		publicUserResponse: newPublicUserResponse(user.User, user.ContributionCount),
		Role:               user.Role,
		Ban:                newBanResponse(user.Ban),
	}
}

// reportResponse matches the frontend Report type.
type reportResponse struct {
	ID        uint             `json:"id"`
	Kind      string           `json:"kind"`
	Reason    string           `json:"reason"`
	Details   string           `json:"details"`
	Status    string           `json:"status"`
	CreatedAt time.Time        `json:"created_at"`
	DecidedBy *string          `json:"decided_by"`
	DecidedAt *time.Time       `json:"decided_at"`
	Reporter  *contentAuthor   `json:"reporter"`
	Content   *contentResponse `json:"content"`
	// Cat stays null until T113 adds cats.
	Cat  any                `json:"cat"`
	User *adminUserResponse `json:"user"`
}

type reportsResponse struct {
	Items []reportResponse `json:"items"`
	Total int              `json:"total"`
}

func newReportResponse(item service.ReportItem) reportResponse {
	report := item.Report
	response := reportResponse{
		ID:        report.ID,
		Kind:      "post",
		Reason:    report.Reason,
		Details:   report.Details,
		Status:    report.Status,
		CreatedAt: report.CreatedAt,
		DecidedBy: report.DecidedBy,
		DecidedAt: report.ResolvedAt,
	}
	if !report.ReporterDeleted {
		response.Reporter = &contentAuthor{ID: report.ReporterID, DisplayName: report.ReporterName}
	}
	if item.Content != nil {
		content := newContentResponse(*item.Content)
		response.Content = &content
	}
	if report.TargetUserID != nil {
		response.Kind = "user"
	}
	if item.User != nil {
		user := newAdminUserResponse(*item.User)
		response.User = &user
	}
	return response
}

func (a *adminAPI) stats(w http.ResponseWriter, r *http.Request) {
	user, _ := currentUser(r.Context())
	overview, err := a.service.Overview(user.ID)
	if err != nil {
		a.writeError(w, err)
		return
	}
	a.writeJSON(w, http.StatusOK, statsResponse(overview))
}

func (a *adminAPI) activity(w http.ResponseWriter, r *http.Request) {
	user, _ := currentUser(r.Context())
	rows, err := a.service.Activity(user.ID)
	if err != nil {
		a.writeError(w, err)
		return
	}
	list := make([]activityResponse, 0, len(rows))
	for _, row := range rows {
		item := activityResponse{ID: row.ID, Actor: row.Actor, Action: row.Action, Target: row.Target, CreatedAt: row.CreatedAt}
		if row.CitySlug != nil && row.NeighborhoodSlug != nil {
			item.Place = &placeResponse{CitySlug: *row.CitySlug, NeighborhoodSlug: *row.NeighborhoodSlug}
		}
		list = append(list, item)
	}
	a.writeJSON(w, http.StatusOK, list)
}

func (a *adminAPI) reports(w http.ResponseWriter, r *http.Request) {
	user, _ := currentUser(r.Context())
	query := r.URL.Query()
	limit, offset := parsePage(query)
	items, total, err := a.service.Reports(user.ID, service.ReportQuery{
		Status: query.Get("status"),
		Kind:   query.Get("kind"),
		Search: query.Get("query"),
		Limit:  limit,
		Offset: offset,
	})
	if err != nil {
		a.writeError(w, err)
		return
	}
	response := reportsResponse{Items: make([]reportResponse, 0, len(items)), Total: total}
	for _, item := range items {
		response.Items = append(response.Items, newReportResponse(item))
	}
	a.writeJSON(w, http.StatusOK, response)
}

type adminUsersResponse struct {
	Items []adminUserResponse `json:"items"`
	Total int                 `json:"total"`
}

func (a *adminAPI) users(w http.ResponseWriter, r *http.Request) {
	user, _ := currentUser(r.Context())
	query := r.URL.Query()
	if query.Has("status") && query.Get("status") == "" {
		a.writeError(w, service.ErrInvalid)
		return
	}
	limit, offset := parsePage(query)
	items, total, err := a.service.AdminUsers(user.ID, query.Get("query"), query.Get("status"), limit, offset)
	if err != nil {
		a.writeError(w, err)
		return
	}
	response := adminUsersResponse{Items: make([]adminUserResponse, 0, len(items)), Total: total}
	for _, item := range items {
		response.Items = append(response.Items, newAdminUserResponse(item))
	}
	a.writeJSON(w, http.StatusOK, response)
}

type banUserRequest struct {
	Reason string `json:"reason"`
}

func (a *adminAPI) banUser(w http.ResponseWriter, r *http.Request) {
	id, ok := userPathID(r)
	if !ok || id == 0 {
		a.writeError(w, service.ErrInvalid)
		return
	}
	var req banUserRequest
	if err := readJSON(w, r, &req); err != nil {
		a.writeError(w, err)
		return
	}
	user, _ := currentUser(r.Context())
	if _, err := a.service.Ban(user.ID, id, req.Reason); err != nil {
		a.writeError(w, err)
		return
	}
	item, err := a.service.AdminUser(id)
	if err != nil {
		a.writeError(w, err)
		return
	}
	a.writeJSON(w, http.StatusCreated, newAdminUserResponse(item))
}

func (a *adminAPI) liftBan(w http.ResponseWriter, r *http.Request) {
	id, ok := userPathID(r)
	if !ok || id == 0 {
		a.writeError(w, service.ErrInvalid)
		return
	}
	user, _ := currentUser(r.Context())
	active, err := a.service.ActiveBanOf(user.ID, id)
	if err != nil {
		a.writeError(w, err)
		return
	}
	if err := a.service.LiftBan(user.ID, active.ID); err != nil {
		a.writeError(w, err)
		return
	}
	item, err := a.service.AdminUser(id)
	if err != nil {
		a.writeError(w, err)
		return
	}
	a.writeJSON(w, http.StatusOK, newAdminUserResponse(item))
}

type resolveRequest struct {
	// A pointer, because a missing value must not dismiss the report.
	Upheld *bool `json:"upheld"`
}

func (a *adminAPI) resolveReport(w http.ResponseWriter, r *http.Request) {
	id, ok := userPathID(r)
	if !ok {
		a.writeError(w, service.ErrInvalid)
		return
	}
	var req resolveRequest
	if err := readJSON(w, r, &req); err != nil {
		a.writeError(w, err)
		return
	}
	if req.Upheld == nil {
		a.writeError(w, service.ErrInvalid)
		return
	}
	user, _ := currentUser(r.Context())
	if err := a.service.Resolve(user.ID, id, *req.Upheld); err != nil {
		a.writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

type createCityRequest struct {
	Name string `json:"name"`
	Slug string `json:"slug"`
}

type cityStatusRequest struct {
	Status string `json:"status"`
}

type neighborhoodStatusRequest struct {
	IDs    []uint `json:"ids"`
	Status string `json:"status"`
}

// newAdminScoreResponse returns nil only when no ratings exist. Below
// min_ratings the dimension pointers stay nil while confidence and rating_count
// are still reported to admins.
func newAdminScoreResponse(score *models.NeighborhoodScore) *scoreResponse {
	if score == nil || score.RatingCount == 0 {
		return nil
	}
	return &scoreResponse{
		Overall:     score.Overall,
		Day:         score.Day,
		Night:       score.Night,
		TheftSafety: score.TheftSafety,
		SoloComfort: score.SoloComfort,
		Confidence:  score.Confidence,
		RatingCount: score.RatingCount,
	}
}

func (a *adminAPI) adminNeighborhoods(w http.ResponseWriter, r *http.Request) {
	user, _ := currentUser(r.Context())
	areas, err := a.service.AdminNeighborhoods(user.ID, r.PathValue("city"))
	if err != nil {
		a.writeError(w, err)
		return
	}
	response := make([]mapAreaResponse, 0, len(areas))
	for _, area := range areas {
		response = append(response, mapAreaResponse{
			ID:     area.Neighborhood.ID,
			Slug:   area.Neighborhood.Slug,
			Status: area.Neighborhood.Status,
			Score:  newAdminScoreResponse(area.Score),
		})
	}
	a.writeJSON(w, http.StatusOK, response)
}

func (a *adminAPI) setNeighborhoodsStatus(w http.ResponseWriter, r *http.Request) {
	var req neighborhoodStatusRequest
	if err := readJSON(w, r, &req); err != nil {
		a.writeError(w, err)
		return
	}
	user, _ := currentUser(r.Context())
	if err := a.service.SetNeighborhoodsStatus(user.ID, r.PathValue("city"), req.IDs, req.Status); err != nil {
		a.writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (a *adminAPI) createCity(w http.ResponseWriter, r *http.Request) {
	var req createCityRequest
	if err := readJSON(w, r, &req); err != nil {
		a.writeError(w, err)
		return
	}
	city := models.City{Name: req.Name, Slug: req.Slug, Status: "locked"}
	user, _ := currentUser(r.Context())
	if err := a.service.SaveCity(user.ID, &city); err != nil {
		a.writeError(w, err)
		return
	}
	a.writeJSON(w, http.StatusCreated, struct{}{})
}

func (a *adminAPI) setCityStatus(w http.ResponseWriter, r *http.Request) {
	var req cityStatusRequest
	if err := readJSON(w, r, &req); err != nil {
		a.writeError(w, err)
		return
	}
	// A non-numeric, zero or overflowing ID names no city. Pass 0 so the service
	// checks cities.manage before reporting not found.
	id, err := strconv.ParseUint(r.PathValue("id"), 10, 63)
	if err != nil {
		id = 0
	}
	user, _ := currentUser(r.Context())
	if err := a.service.SetCityStatus(user.ID, uint(id), req.Status); err != nil {
		a.writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (a *adminAPI) contents(w http.ResponseWriter, r *http.Request) {
	user, _ := currentUser(r.Context())
	query := r.URL.Query()
	limit, offset := parsePage(query)
	items, total, err := a.service.AdminContents(user.ID, service.AdminContentQuery{
		Kind:   query.Get("kind"),
		Status: query.Get("status"),
		City:   query.Get("city"),
		Search: query.Get("query"),
		Limit:  limit,
		Offset: offset,
	})
	if err != nil {
		a.writeError(w, err)
		return
	}
	a.writeJSON(w, http.StatusOK, newContentsResponse(items, total))
}

type moderateContentRequest struct {
	Removed *bool  `json:"removed"`
	Reason  string `json:"reason"`
}

func (a *adminAPI) updateContent(w http.ResponseWriter, r *http.Request) {
	id, ok := userPathID(r)
	if !ok {
		a.writeError(w, service.ErrInvalid)
		return
	}
	var req moderateContentRequest
	if err := readJSON(w, r, &req); err != nil {
		a.writeError(w, err)
		return
	}
	if req.Removed == nil {
		a.writeError(w, service.ErrInvalid)
		return
	}
	user, _ := currentUser(r.Context())
	if _, err := a.service.AdminContent(user.ID, id); err != nil {
		a.writeError(w, err)
		return
	}
	if err := a.service.SetRemoved(user.ID, id, *req.Removed, req.Reason); err != nil {
		a.writeError(w, err)
		return
	}
	item, err := a.service.AdminContent(user.ID, id)
	if err != nil {
		a.writeError(w, err)
		return
	}
	a.writeJSON(w, http.StatusOK, newContentResponse(item))
}
