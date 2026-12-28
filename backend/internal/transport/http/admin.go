package httpapi

import (
	"net/http"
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
	rows, err := a.service.Applications(user.ID)
	if err != nil {
		a.writeError(w, err)
		return
	}
	list := make([]applicationResponse, 0, len(rows))
	for _, row := range rows {
		applicant, err := a.service.Profile(row.UserID)
		if err != nil {
			a.writeError(w, err)
			return
		}
		contributions, err := a.service.ContributionCount(applicant.ID)
		if err != nil {
			a.writeError(w, err)
			return
		}
		list = append(list, applicationResponse{
			ID:           row.ID,
			User:         newPublicUserResponse(applicant, contributions),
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
	// GrantsOf skips the admins.manage check when looking at your own grants,
	// so check it once for the whole team list.
	if err := a.service.Can(user.ID, service.PermAdminsManage, nil); err != nil {
		a.writeError(w, err)
		return
	}

	// Read-only lookups below assemble rows that GrantsOf leaves unloaded
	// (permission keys, city slugs and active bans) without changing service.
	var users []models.User
	if err := a.service.DB.Where("is_admin = ? AND removed_at IS NULL", true).Order("id ASC").Find(&users).Error; err != nil {
		a.writeError(w, err)
		return
	}
	ids := make([]uint, 0, len(users))
	for _, u := range users {
		ids = append(ids, u.ID)
	}

	bans := map[uint]*models.Ban{}
	if len(ids) > 0 {
		var rows []models.Ban
		if err := a.service.DB.Where("user_id IN ? AND lifted_at IS NULL AND (ends_at IS NULL OR ends_at > ?)", ids, a.service.Now()).
			Order("id ASC").Find(&rows).Error; err != nil {
			a.writeError(w, err)
			return
		}
		for i := range rows {
			bans[rows[i].UserID] = &rows[i]
		}
	}

	var permissionRows []models.Permission
	if err := a.service.DB.Find(&permissionRows).Error; err != nil {
		a.writeError(w, err)
		return
	}
	permissionKeys := make(map[uint]string, len(permissionRows))
	for _, p := range permissionRows {
		permissionKeys[p.ID] = p.Key
	}

	cities, err := a.service.ListCities()
	if err != nil {
		a.writeError(w, err)
		return
	}
	citySlugs := make(map[uint]string, len(cities))
	for _, c := range cities {
		citySlugs[c.ID] = c.Slug
	}

	list := make([]teamMemberResponse, 0, len(users))
	for _, u := range users {
		role := service.RoleAdmin
		if u.IsOwner != nil && *u.IsOwner {
			role = service.RoleOwner
		}
		contributions, err := a.service.ContributionCount(u.ID)
		if err != nil {
			a.writeError(w, err)
			return
		}
		item := teamMemberResponse{
			adminUserResponse: newAdminUserResponse(service.AdminUser{
				User:              u,
				ContributionCount: contributions,
				Role:              role,
				Ban:               bans[u.ID],
			}),
			Permissions: []permissionResponse{},
		}
		if role == service.RoleOwner {
			// The owner holds every permission without grants; Access leaves
			// them empty if the owner is banned, like the sample API.
			access, err := a.service.Access(u.ID)
			if err != nil {
				a.writeError(w, err)
				return
			}
			for _, p := range access.Permissions {
				item.Permissions = append(item.Permissions, permissionResponse{
					ID: p.ID, Key: p.Key, CityID: p.CityID, CitySlug: p.CitySlug,
				})
			}
		} else {
			// GrantsOf returns active grants whether or not a ban pauses them,
			// which is what the team page needs to judge removal scope.
			grants, err := a.service.GrantsOf(user.ID, u.ID)
			if err != nil {
				a.writeError(w, err)
				return
			}
			for _, g := range grants {
				perm := permissionResponse{ID: int64(g.ID), Key: permissionKeys[g.PermissionID], CityID: g.CityID}
				if g.CityID != nil {
					if slug, ok := citySlugs[*g.CityID]; ok {
						perm.CitySlug = &slug
					}
				}
				item.Permissions = append(item.Permissions, perm)
			}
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
