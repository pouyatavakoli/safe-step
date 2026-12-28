package httpapi

import (
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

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

// safetyLabel checks the 1 to 60 character label rule for dimensions and options.
func safetyLabel(value string) (string, error) {
	label := strings.TrimSpace(value)
	if label == "" || utf8.RuneCountInString(label) > 60 {
		return "", service.ErrInvalid
	}
	return label, nil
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
	if err := a.service.Can(user.ID, service.PermSafetyManage, nil); err != nil {
		a.writeError(w, err)
		return
	}
	var req updateDimensionRequest
	if err := readJSON(w, r, &req); err != nil {
		a.writeError(w, err)
		return
	}

	dims, err := a.service.AllDimensions()
	if err != nil {
		a.writeError(w, err)
		return
	}
	var dimension *models.SafetyDimension
	for i := range dims {
		if dims[i].ID == id {
			dimension = &dims[i].SafetyDimension
			break
		}
	}
	if dimension == nil {
		a.writeError(w, service.ErrNotFound)
		return
	}
	if req.Label != nil {
		var label string
		if err := json.Unmarshal(req.Label, &label); err != nil {
			a.writeError(w, service.ErrInvalid)
			return
		}
		label, err := safetyLabel(label)
		if err != nil {
			a.writeError(w, err)
			return
		}
		dimension.Label = label
	}
	if req.IsActive != nil {
		dimension.IsActive = *req.IsActive
	}
	if req.IsRequired != nil {
		dimension.IsRequired = *req.IsRequired
	}
	if err := a.service.SaveDimension(user.ID, dimension); err != nil {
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
	if err := a.service.Can(user.ID, service.PermSafetyManage, nil); err != nil {
		a.writeError(w, err)
		return
	}
	var req addOptionRequest
	if err := readJSON(w, r, &req); err != nil {
		a.writeError(w, err)
		return
	}

	dims, err := a.service.AllDimensions()
	if err != nil {
		a.writeError(w, err)
		return
	}
	var target *int
	for i := range dims {
		if dims[i].ID == id {
			target = &i
			break
		}
	}
	if target == nil {
		a.writeError(w, service.ErrNotFound)
		return
	}
	label, err := safetyLabel(req.Label)
	if err != nil {
		a.writeError(w, err)
		return
	}
	for _, opt := range dims[*target].Options {
		if opt.Label == label {
			a.writeError(w, service.ErrConflict)
			return
		}
	}

	sortOrder := 1
	for _, opt := range dims[*target].Options {
		if opt.SortOrder >= sortOrder {
			sortOrder = opt.SortOrder + 1
		}
	}
	var maxID uint
	for _, d := range dims {
		for _, opt := range d.Options {
			if opt.ID > maxID {
				maxID = opt.ID
			}
		}
	}
	option := models.SafetyOption{
		DimensionID: id,
		Key:         fmt.Sprintf("option_%d", maxID+1),
		Label:       label,
		IsActive:    true,
		SortOrder:   sortOrder,
	}
	if err := a.service.SaveOption(user.ID, &option); err != nil {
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
	if err := a.service.Can(user.ID, service.PermSafetyManage, nil); err != nil {
		a.writeError(w, err)
		return
	}
	var req updateOptionRequest
	if err := readJSON(w, r, &req); err != nil {
		a.writeError(w, err)
		return
	}

	dims, err := a.service.AllDimensions()
	if err != nil {
		a.writeError(w, err)
		return
	}
	var option *models.SafetyOption
	for i := range dims {
		for j := range dims[i].Options {
			if dims[i].Options[j].ID == id {
				option = &dims[i].Options[j]
				break
			}
		}
		if option != nil {
			break
		}
	}
	if option == nil {
		a.writeError(w, service.ErrNotFound)
		return
	}
	if req.Label != nil {
		var label string
		if err := json.Unmarshal(req.Label, &label); err != nil {
			a.writeError(w, service.ErrInvalid)
			return
		}
		label, err := safetyLabel(label)
		if err != nil {
			a.writeError(w, err)
			return
		}
		option.Label = label
	}
	if req.IsActive != nil {
		option.IsActive = *req.IsActive
	}
	if err := a.service.SaveOption(user.ID, option); err != nil {
		a.writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// settingResponse matches the frontend Setting type.
type settingResponse struct {
	Key   string  `json:"key"`
	Value float64 `json:"value"`
}

func (a *adminAPI) settings(w http.ResponseWriter, r *http.Request) {
	user, _ := currentUser(r.Context())
	if err := a.service.Can(user.ID, service.PermSettingsManage, nil); err != nil {
		a.writeError(w, err)
		return
	}
	var rows []models.ScoringSetting
	if err := a.service.DB.Order("key ASC").Find(&rows).Error; err != nil {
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
	"half_life_days":     {min: 1},
	"min_ratings":        {min: 1, whole: true},
	"min_confirmations":  {min: 1, whole: true},
	"ban_base_days":      {min: 1},
	"max_timed_bans":     {min: 0, whole: true},
	"min_karma_to_apply": {min: 0, whole: true},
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
