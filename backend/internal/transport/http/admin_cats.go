package httpapi

import (
	"net/http"

	"github.com/pouyatavakoli/safe-step/backend/internal/service"
)

type adminCatsResponse struct {
	Items []service.AdminCat `json:"items"`
	Total int                `json:"total"`
}

func (a *adminAPI) cats(w http.ResponseWriter, r *http.Request) {
	user, _ := currentUser(r.Context())
	query := r.URL.Query()
	limit, offset := parsePage(query)
	items, total, err := a.service.AdminCats(user.ID, query.Get("query"), limit, offset)
	if err != nil {
		a.writeError(w, err)
		return
	}
	a.writeJSON(w, http.StatusOK, adminCatsResponse{Items: items, Total: total})
}

func (a *adminAPI) updateCat(w http.ResponseWriter, r *http.Request) {
	id, ok := userPathID(r)
	if !ok {
		a.writeError(w, service.ErrInvalid)
		return
	}
	var req service.AdminCatChange
	if err := readJSON(w, r, &req); err != nil {
		a.writeError(w, err)
		return
	}
	user, _ := currentUser(r.Context())
	cat, err := a.service.AdminUpdateCat(user.ID, id, req)
	if err != nil {
		a.writeError(w, err)
		return
	}
	a.writeJSON(w, http.StatusOK, cat)
}

type catPriceRequest struct {
	WeeklyPrice int64 `json:"weekly_price"`
}

func (a *adminAPI) setCatPrice(w http.ResponseWriter, r *http.Request) {
	var req catPriceRequest
	if err := readJSON(w, r, &req); err != nil {
		a.writeError(w, err)
		return
	}
	user, _ := currentUser(r.Context())
	a.done(w, a.service.SetCatPrice(user.ID, r.PathValue("breed"), req.WeeklyPrice))
}

type adminDonationsResponse struct {
	Items []service.AdminDonation `json:"items"`
	Total int                     `json:"total"`
}

func (a *adminAPI) donations(w http.ResponseWriter, r *http.Request) {
	user, _ := currentUser(r.Context())
	query := r.URL.Query()
	limit, offset := parsePage(query)
	items, total, err := a.service.AdminDonations(user.ID, query.Get("query"), query.Get("status"), limit, offset)
	if err != nil {
		a.writeError(w, err)
		return
	}
	a.writeJSON(w, http.StatusOK, adminDonationsResponse{Items: items, Total: total})
}

func (a *adminAPI) donation(w http.ResponseWriter, r *http.Request) {
	id, ok := userPathID(r)
	if !ok {
		a.writeError(w, service.ErrInvalid)
		return
	}
	user, _ := currentUser(r.Context())
	donation, err := a.service.AdminDonation(user.ID, id)
	if err != nil {
		a.writeError(w, err)
		return
	}
	a.writeJSON(w, http.StatusOK, donation)
}

type deleteDonationRequest struct {
	Reason string `json:"reason"`
}

func (a *adminAPI) deleteDonation(w http.ResponseWriter, r *http.Request) {
	id, ok := userPathID(r)
	if !ok {
		a.writeError(w, service.ErrInvalid)
		return
	}
	var req deleteDonationRequest
	if err := readJSON(w, r, &req); err != nil {
		a.writeError(w, err)
		return
	}
	user, _ := currentUser(r.Context())
	donation, err := a.service.DeleteDonation(user.ID, id, req.Reason)
	if err != nil {
		a.writeError(w, err)
		return
	}
	a.writeJSON(w, http.StatusOK, donation)
}

func (a *adminAPI) income(w http.ResponseWriter, r *http.Request) {
	user, _ := currentUser(r.Context())
	income, err := a.service.Income(user.ID)
	if err != nil {
		a.writeError(w, err)
		return
	}
	a.writeJSON(w, http.StatusOK, income)
}
