package httpapi

import (
	"encoding/json"
	"math"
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

type updateDimensionRequest struct {
	// RawMessage distinguishes an omitted label from an explicit null.
	Label      json.RawMessage `json:"label"`
	IsActive   *bool           `json:"is_active"`
	IsRequired *bool           `json:"is_required"`
}

func (a *adminAPI) updateDimension(w http.ResponseWriter, r *http.Request) {
	id, ok := userPathID(r)
	if !ok {
		a.writeError(w, service.ErrInvalid)
		return
	}
	user, _ := currentUser(r.Context())
	var req updateDimensionRequest
	if err := readJSON(w, r, &req); err != nil {
		a.writeError(w, err)
		return
	}
	label, ok := optionalLabel(req.Label)
	if !ok {
		a.writeError(w, service.ErrInvalid)
		return
	}
	if err := a.service.UpdateDimension(user.ID, id, label, req.IsActive, req.IsRequired); err != nil {
		a.writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

type addOptionRequest struct {
	Label string `json:"label"`
}

func (a *adminAPI) addOption(w http.ResponseWriter, r *http.Request) {
	id, ok := userPathID(r)
	if !ok {
		a.writeError(w, service.ErrInvalid)
		return
	}
	user, _ := currentUser(r.Context())
	var req addOptionRequest
	if err := readJSON(w, r, &req); err != nil {
		a.writeError(w, err)
		return
	}
	if err := a.service.AddOption(user.ID, id, req.Label); err != nil {
		a.writeError(w, err)
		return
	}
	a.writeJSON(w, http.StatusCreated, struct{}{})
}

type updateOptionRequest struct {
	Label    json.RawMessage `json:"label"`
	IsActive *bool           `json:"is_active"`
}

func (a *adminAPI) updateOption(w http.ResponseWriter, r *http.Request) {
	id, ok := userPathID(r)
	if !ok {
		a.writeError(w, service.ErrInvalid)
		return
	}
	user, _ := currentUser(r.Context())
	var req updateOptionRequest
	if err := readJSON(w, r, &req); err != nil {
		a.writeError(w, err)
		return
	}
	label, ok := optionalLabel(req.Label)
	if !ok {
		a.writeError(w, service.ErrInvalid)
		return
	}
	if err := a.service.UpdateOption(user.ID, id, label, req.IsActive); err != nil {
		a.writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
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

// settingResponse matches the frontend Setting type.
type settingResponse struct {
	Key   string  `json:"key"`
	Value float64 `json:"value"`
}

func (a *adminAPI) settings(w http.ResponseWriter, r *http.Request) {
	user, _ := currentUser(r.Context())
	rows, err := a.service.Settings(user.ID)
	if err != nil {
		a.writeError(w, err)
		return
	}
	list := make([]settingResponse, 0, len(rows))
	for _, row := range rows {
		list = append(list, settingResponse{Key: row.Key, Value: row.Value})
	}
	a.writeJSON(w, http.StatusOK, list)
}

// adminSettingRules mirrors frontend/src/lib/settings.ts. service.SaveSetting
// applies the server's own bounds on top of these rules.
type adminSettingRule struct {
	min   float64
	whole bool
}

var adminSettingRules = map[string]adminSettingRule{
	"trust_max":          {min: 0.25},
	"half_life_days":     {min: 1, whole: true},
	"min_ratings":        {min: 1, whole: true},
	"min_confirmations":  {min: 1, whole: true},
	"ban_base_days":      {min: 1, whole: true},
	"max_timed_bans":     {min: 1, whole: true},
	"min_karma_to_apply": {min: 1, whole: true},
}

type updateSettingRequest struct {
	Value *float64 `json:"value"`
}

func (a *adminAPI) updateSetting(w http.ResponseWriter, r *http.Request) {
	key := r.PathValue("key")
	user, _ := currentUser(r.Context())
	if err := a.service.Can(user.ID, service.PermSettingsManage, nil); err != nil {
		a.writeError(w, err)
		return
	}
	rule, known := adminSettingRules[key]
	if !known {
		a.writeError(w, service.ErrNotFound)
		return
	}
	var req updateSettingRequest
	if err := readJSON(w, r, &req); err != nil {
		a.writeError(w, err)
		return
	}
	if req.Value == nil || math.IsNaN(*req.Value) || math.IsInf(*req.Value, 0) ||
		*req.Value < rule.min || (rule.whole && *req.Value != math.Trunc(*req.Value)) {
		a.writeError(w, service.ErrInvalid)
		return
	}
	if err := a.service.SaveSetting(user.ID, key, *req.Value); err != nil {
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

// applicationResponse matches the frontend Application type.
type applicationResponse struct {
	ID           uint               `json:"id"`
	User         publicUserResponse `json:"user"`
	Message      string             `json:"message"`
	KarmaAtApply int                `json:"karma_at_apply"`
	CreatedAt    time.Time          `json:"created_at"`
}

func (a *adminAPI) applications(w http.ResponseWriter, r *http.Request) {
	user, _ := currentUser(r.Context())
	items, err := a.service.PendingApplications(user.ID)
	if err != nil {
		a.writeError(w, err)
		return
	}
	list := make([]applicationResponse, 0, len(items))
	for _, item := range items {
		row := item.Application
		list = append(list, applicationResponse{
			ID:           row.ID,
			User:         newPublicUserResponse(item.User.User, item.User.ContributionCount),
			Message:      row.Message,
			KarmaAtApply: row.KarmaAtApply,
			CreatedAt:    row.CreatedAt,
		})
	}
	a.writeJSON(w, http.StatusOK, list)
}

type decideRequest struct {
	// A pointer, because a missing value must not reject the application.
	Approve *bool `json:"approve"`
}

func (a *adminAPI) decideApplication(w http.ResponseWriter, r *http.Request) {
	id, ok := userPathID(r)
	if !ok {
		a.writeError(w, service.ErrInvalid)
		return
	}
	var req decideRequest
	if err := readJSON(w, r, &req); err != nil {
		a.writeError(w, err)
		return
	}
	if req.Approve == nil {
		a.writeError(w, service.ErrInvalid)
		return
	}
	user, _ := currentUser(r.Context())
	if err := a.service.Decide(user.ID, id, *req.Approve); err != nil {
		a.writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// permissionResponse matches the frontend Permission type.
type permissionResponse struct {
	ID       int64   `json:"id"`
	Key      string  `json:"key"`
	CityID   *uint   `json:"city_id"`
	CitySlug *string `json:"city_slug"`
}

// teamMemberResponse matches an AdminUser with the permissions they hold.
type teamMemberResponse struct {
	adminUserResponse
	Permissions []permissionResponse `json:"permissions"`
}

func (a *adminAPI) team(w http.ResponseWriter, r *http.Request) {
	user, _ := currentUser(r.Context())
	team, err := a.service.Team(user.ID)
	if err != nil {
		a.writeError(w, err)
		return
	}
	list := make([]teamMemberResponse, 0, len(team))
	for _, member := range team {
		item := teamMemberResponse{
			adminUserResponse: newAdminUserResponse(member.AdminUser),
			Permissions:       make([]permissionResponse, 0, len(member.Permissions)),
		}
		for _, p := range member.Permissions {
			item.Permissions = append(item.Permissions, permissionResponse{ID: p.ID, Key: p.Key, CityID: p.CityID, CitySlug: p.CitySlug})
		}
		list = append(list, item)
	}
	a.writeJSON(w, http.StatusOK, list)
}

func (a *adminAPI) removeAdmin(w http.ResponseWriter, r *http.Request) {
	id, ok := userPathID(r)
	if !ok {
		a.writeError(w, service.ErrInvalid)
		return
	}
	user, _ := currentUser(r.Context())
	if err := a.service.RemoveAdmin(user.ID, id); err != nil {
		a.writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

type grantRequest struct {
	Key    string `json:"key"`
	CityID *uint  `json:"city_id"`
}

func (a *adminAPI) grantPermission(w http.ResponseWriter, r *http.Request) {
	id, ok := userPathID(r)
	if !ok {
		a.writeError(w, service.ErrInvalid)
		return
	}
	var req grantRequest
	if err := readJSON(w, r, &req); err != nil {
		a.writeError(w, err)
		return
	}
	user, _ := currentUser(r.Context())
	if err := a.service.Grant(user.ID, id, req.Key, req.CityID); err != nil {
		a.writeError(w, err)
		return
	}
	a.writeJSON(w, http.StatusCreated, struct{}{})
}

func (a *adminAPI) revokeGrant(w http.ResponseWriter, r *http.Request) {
	id, ok := userPathID(r)
	if !ok {
		a.writeError(w, service.ErrInvalid)
		return
	}
	user, _ := currentUser(r.Context())
	if err := a.service.Revoke(user.ID, id); err != nil {
		a.writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

type createCityRequest struct {
	Name string `json:"name"`
	Slug string `json:"slug"`
}

// cityChangeRequest changes what it names. A missing field stays nil.
type cityChangeRequest struct {
	Name   *string `json:"name"`
	Status *string `json:"status"`
}

type newNeighborhoodRequest struct {
	Name string `json:"name"`
	Slug string `json:"slug"`
}

type addNeighborhoodsRequest struct {
	Neighborhoods []newNeighborhoodRequest `json:"neighborhoods"`
	Status        string                   `json:"status"`
}

type renameRequest struct {
	Name string `json:"name"`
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
			Name:   area.Neighborhood.Name,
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
	user, _ := currentUser(r.Context())
	if _, err := a.service.AddCity(user.ID, req.Name, req.Slug); err != nil {
		a.writeError(w, err)
		return
	}
	a.writeJSON(w, http.StatusCreated, struct{}{})
}

// placeID reads an ID from the path. One that is not a number names nothing, so
// it becomes 0, and the service checks the permission before it says so.
func placeID(r *http.Request) uint {
	id, err := strconv.ParseUint(r.PathValue("id"), 10, 63)
	if err != nil {
		return 0
	}
	return uint(id)
}

// done answers 204, or the error.
func (a *adminAPI) done(w http.ResponseWriter, err error) {
	if err != nil {
		a.writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (a *adminAPI) updateCity(w http.ResponseWriter, r *http.Request) {
	var req cityChangeRequest
	if err := readJSON(w, r, &req); err != nil {
		a.writeError(w, err)
		return
	}
	user, _ := currentUser(r.Context())
	a.done(w, a.service.UpdateCity(user.ID, placeID(r), req.Name, req.Status))
}

func (a *adminAPI) deleteCity(w http.ResponseWriter, r *http.Request) {
	user, _ := currentUser(r.Context())
	a.done(w, a.service.DeleteCity(user.ID, placeID(r)))
}

func (a *adminAPI) addNeighborhoods(w http.ResponseWriter, r *http.Request) {
	var req addNeighborhoodsRequest
	if err := readJSON(w, r, &req); err != nil {
		a.writeError(w, err)
		return
	}
	added := make([]service.NewNeighborhood, 0, len(req.Neighborhoods))
	for _, one := range req.Neighborhoods {
		added = append(added, service.NewNeighborhood(one))
	}
	user, _ := currentUser(r.Context())
	rows, err := a.service.AddNeighborhoods(user.ID, r.PathValue("city"), added, req.Status)
	if err != nil {
		a.writeError(w, err)
		return
	}
	response := make([]mapAreaResponse, 0, len(rows))
	for _, row := range rows {
		response = append(response, mapAreaResponse{ID: row.ID, Slug: row.Slug, Name: row.Name, Status: row.Status})
	}
	a.writeJSON(w, http.StatusCreated, response)
}

func (a *adminAPI) renameNeighborhood(w http.ResponseWriter, r *http.Request) {
	var req renameRequest
	if err := readJSON(w, r, &req); err != nil {
		a.writeError(w, err)
		return
	}
	user, _ := currentUser(r.Context())
	a.done(w, a.service.RenameNeighborhood(user.ID, r.PathValue("city"), placeID(r), req.Name))
}

func (a *adminAPI) deleteNeighborhood(w http.ResponseWriter, r *http.Request) {
	user, _ := currentUser(r.Context())
	a.done(w, a.service.RemoveNeighborhood(user.ID, r.PathValue("city"), placeID(r)))
}
