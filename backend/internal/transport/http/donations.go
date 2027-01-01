package httpapi

import (
	"net/http"

	"github.com/pouyatavakoli/safe-step/backend/internal/payment"
	"github.com/pouyatavakoli/safe-step/backend/internal/service"
)

// donationsAPI serves the donation endpoints.
type donationsAPI struct {
	*api
	service  *service.Service
	payments payment.Provider
}

// donationsPage matches the list shape admin reports use: {items, total}.
type donationsPage struct {
	Items []service.Donation `json:"items"`
	Total int                `json:"total"`
}

// startDonationResponse is the POST /api/donations body: only the new
// donation id and the pay URL the provider selected.
type startDonationResponse struct {
	ID     uint   `json:"id"`
	PayURL string `json:"pay_url"`
}

func payURLFor(payments payment.Provider, view *service.Donation) {
	if view.PayURL != nil {
		url := payments.PayURL(view.ID)
		view.PayURL = &url
	}
}

func (d *donationsAPI) startDonation(w http.ResponseWriter, r *http.Request) {
	user, _ := currentUser(r.Context())
	if d.payments.Mode() == "" {
		d.writeErrorStatus(w, http.StatusServiceUnavailable, "unavailable", "payments are unavailable")
		return
	}
	var req service.StartDonationRequest
	if err := readJSON(w, r, &req); err != nil {
		d.writeError(w, err)
		return
	}
	donation, err := d.service.StartDonation(user.ID, req)
	if err != nil {
		d.writeError(w, err)
		return
	}
	// Pay address selection goes through the provider so a real provider can
	// be swapped in without changing handlers.
	payURLFor(d.payments, &donation)
	payURL := ""
	if donation.PayURL != nil {
		payURL = *donation.PayURL
	}
	d.writeJSON(w, http.StatusCreated, startDonationResponse{ID: donation.ID, PayURL: payURL})
}

func (d *donationsAPI) getDonation(w http.ResponseWriter, r *http.Request) {
	user, _ := currentUser(r.Context())
	id, ok := userPathID(r)
	if !ok {
		d.writeErrorStatus(w, http.StatusBadRequest, "invalid", "invalid request")
		return
	}
	donation, err := d.service.Donation(user.ID, id)
	if err != nil {
		d.writeError(w, err)
		return
	}
	payURLFor(d.payments, &donation)
	d.writeJSON(w, http.StatusOK, donation)
}

func (d *donationsAPI) myDonations(w http.ResponseWriter, r *http.Request) {
	user, _ := currentUser(r.Context())
	limit, offset := parsePage(r.URL.Query())
	items, total, err := d.service.MyDonations(user.ID, limit, offset)
	if err != nil {
		d.writeError(w, err)
		return
	}
	for i := range items {
		payURLFor(d.payments, &items[i])
	}
	d.writeJSON(w, http.StatusOK, donationsPage{Items: items, Total: total})
}

type samplePaymentRequest struct {
	Result string `json:"result"`
}

func (d *donationsAPI) samplePayment(w http.ResponseWriter, r *http.Request) {
	user, _ := currentUser(r.Context())
	id, ok := userPathID(r)
	if !ok {
		d.writeErrorStatus(w, http.StatusBadRequest, "invalid", "invalid request")
		return
	}
	var req samplePaymentRequest
	if err := readJSON(w, r, &req); err != nil {
		d.writeError(w, err)
		return
	}
	// Verify ownership: a donation belonging to someone else is not found.
	if _, err := d.service.Donation(user.ID, id); err != nil {
		d.writeError(w, err)
		return
	}
	if err := d.service.FinishPayment(id, req.Result); err != nil {
		d.writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
