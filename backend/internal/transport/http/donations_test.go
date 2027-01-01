package httpapi

import (
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"testing"
	"time"

	"github.com/pouyatavakoli/safe-step/backend/internal/mail"
	"github.com/pouyatavakoli/safe-step/backend/internal/models"
	"github.com/pouyatavakoli/safe-step/backend/internal/payment"
	"github.com/pouyatavakoli/safe-step/backend/internal/service"
	"github.com/pouyatavakoli/safe-step/backend/internal/testutil"
)

const newDonationBody = `{"kind":"cat","breed":"lion","name":"Milo","city_slug":"ashford","neighborhood_slug":"market","activity":"walk","days":7,"anonymous":true}`

func donationsHandler(t *testing.T) (http.Handler, *service.Service, *http.Cookie, models.User) {
	t.Helper()
	svc := service.New(testutil.NewDB(t))
	svc.Now = func() time.Time { return testNow }
	provider, err := payment.FromConfig("test")
	if err != nil {
		t.Fatalf("payment.FromConfig: %v", err)
	}
	handler := NewHandler(slog.New(slog.NewTextHandler(io.Discard, nil)), svc, true, mail.LogMailer{}, "http://localhost:3000", provider)
	user := testutil.User(t, svc.DB)
	return handler, svc, userSession(t, svc, user.ID), user
}

func donationFixtures(t *testing.T, svc *service.Service) (models.User, models.City, models.Neighborhood) {
	t.Helper()
	user := testutil.User(t, svc.DB)
	city := placesCity(t, svc, "Ashford", "ashford", "open")
	area := placesLockedArea(t, svc, city, "Market", "market")
	if err := svc.DB.Model(&area).Update("status", "open").Error; err != nil {
		t.Fatal(err)
	}
	if err := svc.DB.Create(&models.CatPrice{Breed: "lion", WeeklyPrice: 80000}).Error; err != nil {
		t.Fatal(err)
	}
	return user, city, area
}

func TestStartDonation_Statuses(t *testing.T) {
	t.Run("201", func(t *testing.T) {
		handler, svc, cookie, _ := donationsHandler(t)
		_, _, _ = donationFixtures(t, svc)
		body := decodeObject(t, send(handler, http.MethodPost, "/api/donations", newDonationBody, cookie), http.StatusCreated)
		assertKeys(t, body, "id", "pay_url")
		if body["pay_url"] != fmt.Sprintf("/cats/pay/%.0f", body["id"].(float64)) {
			t.Fatalf("start response = %v", body)
		}
	})
	t.Run("400", func(t *testing.T) {
		handler, _, cookie, _ := donationsHandler(t)
		assertError(t, send(handler, http.MethodPost, "/api/donations", `{"kind":"cat"}`, cookie), http.StatusBadRequest, "invalid")
	})
	t.Run("401", func(t *testing.T) {
		handler, _, _, _ := donationsHandler(t)
		assertError(t, send(handler, http.MethodPost, "/api/donations", newDonationBody, nil), http.StatusUnauthorized, "unauthorized")
	})
	t.Run("403", func(t *testing.T) {
		handler, svc, _, _ := donationsHandler(t)
		banned := testutil.User(t, svc.DB)
		testutil.Ban(t, svc.DB, banned, nil)
		assertError(t, send(handler, http.MethodPost, "/api/donations", newDonationBody, userSession(t, svc, banned.ID)), http.StatusForbidden, "not_allowed")
	})
	t.Run("404", func(t *testing.T) {
		handler, svc, cookie, _ := donationsHandler(t)
		_, _, _ = donationFixtures(t, svc)
		badPlace := `{"kind":"cat","breed":"lion","name":"Milo","city_slug":"missing","neighborhood_slug":"market","activity":"walk","days":7}`
		assertError(t, send(handler, http.MethodPost, "/api/donations", badPlace, cookie), http.StatusNotFound, "not_found")
	})
	t.Run("409", func(t *testing.T) {
		handler, svc, cookie, user := donationsHandler(t)
		_, _, area := donationFixtures(t, svc)
		for i := 0; i < 3; i++ {
			end := testNow.Add(24 * time.Hour)
			cat := models.Cat{OwnerID: user.ID, Breed: "lion", Name: fmt.Sprintf("Full%d", i), NeighborhoodID: area.ID, Activity: "walk", EndsAt: &end, CreatedAt: testNow, UpdatedAt: testNow}
			if err := svc.DB.Create(&cat).Error; err != nil {
				t.Fatal(err)
			}
		}
		assertError(t, send(handler, http.MethodPost, "/api/donations", newDonationBody, cookie), http.StatusConflict, "conflict")
	})
}

func TestDonation_OnlyOwn(t *testing.T) {
	handler, svc, _, _ := donationsHandler(t)
	first := testutil.User(t, svc.DB)
	second := testutil.User(t, svc.DB)
	donation := models.Donation{UserID: first.ID, Kind: "gift", Status: "pending", Amount: 20000, CreatedAt: testNow}
	if err := svc.DB.Create(&donation).Error; err != nil {
		t.Fatal(err)
	}
	assertError(t, send(handler, http.MethodGet, fmt.Sprintf("/api/donations/%d", donation.ID), "", userSession(t, svc, second.ID)), http.StatusNotFound, "not_found")
	assertError(t, send(handler, http.MethodGet, fmt.Sprintf("/api/donations/%d", donation.ID), "", nil), http.StatusUnauthorized, "unauthorized")
	own := decodeObject(t, send(handler, http.MethodGet, fmt.Sprintf("/api/donations/%d", donation.ID), "", userSession(t, svc, first.ID)), http.StatusOK)
	assertKeys(t, own, "id", "kind", "status", "amount", "days", "anonymous", "cat", "created_at", "pay_url", "deleted_reason")
}

func TestDonation_PayURL(t *testing.T) {
	handler, svc, _, _ := donationsHandler(t)
	user := testutil.User(t, svc.DB)
	donation := models.Donation{UserID: user.ID, Kind: "gift", Status: "pending", Amount: 20000, CreatedAt: testNow}
	if err := svc.DB.Create(&donation).Error; err != nil {
		t.Fatal(err)
	}
	cookie := userSession(t, svc, user.ID)
	active := decodeObject(t, send(handler, http.MethodGet, fmt.Sprintf("/api/donations/%d", donation.ID), "", cookie), http.StatusOK)
	if active["pay_url"] != fmt.Sprintf("/cats/pay/%d", donation.ID) {
		t.Fatalf("active pay_url = %v", active["pay_url"])
	}
	svc.Now = func() time.Time { return testNow.Add(15 * time.Minute) }
	expired := decodeObject(t, send(handler, http.MethodGet, fmt.Sprintf("/api/donations/%d", donation.ID), "", cookie), http.StatusOK)
	if expired["pay_url"] != nil {
		t.Fatalf("expired pay_url = %v", expired["pay_url"])
	}
	svc.Now = func() time.Time { return testNow }
	if err := svc.FinishPayment(donation.ID, "paid"); err != nil {
		t.Fatal(err)
	}
	paid := decodeObject(t, send(handler, http.MethodGet, fmt.Sprintf("/api/donations/%d", donation.ID), "", cookie), http.StatusOK)
	if paid["pay_url"] != nil || paid["status"] != "paid" {
		t.Fatalf("paid donation = %v", paid)
	}
}

func TestPayments_Off(t *testing.T) {
	handler, svc := authTest(t)
	user := testutil.User(t, svc.DB)
	assertError(t, send(handler, http.MethodPost, "/api/donations", `{"kind":"gift","amount":20000}`, userSession(t, svc, user.ID)), http.StatusServiceUnavailable, "unavailable")
	var count int64
	if err := svc.DB.Model(&models.Donation{}).Count(&count).Error; err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("donations stored while payments off = %d", count)
	}
	assertError(t, send(handler, http.MethodPost, "/api/sample/payments/1", `{"result":"paid"}`, nil), http.StatusNotFound, "not_found")
}

func TestPayments_Test(t *testing.T) {
	handler, svc, cookie, user := donationsHandler(t)
	_, _, _ = donationFixtures(t, svc)
	start := decodeObject(t, send(handler, http.MethodPost, "/api/donations", newDonationBody, cookie), http.StatusCreated)
	id := uint(start["id"].(float64))
	if start["pay_url"] != fmt.Sprintf("/cats/pay/%d", id) {
		t.Fatalf("start = %v", start)
	}
	if rec := send(handler, http.MethodPost, fmt.Sprintf("/api/sample/payments/%d", id), `{"result":"paid"}`, cookie); rec.Code != http.StatusNoContent {
		t.Fatalf("paid status = %d, body %q", rec.Code, rec.Body.String())
	}
	var cat models.Cat
	if err := svc.DB.Where("owner_id = ?", user.ID).First(&cat).Error; err != nil {
		t.Fatalf("paid donation did not bring cat: %v", err)
	}
	assertError(t, send(handler, http.MethodPost, fmt.Sprintf("/api/sample/payments/%d", id), `{"result":"paid"}`, cookie), http.StatusConflict, "conflict")
	other := testutil.User(t, svc.DB)
	assertError(t, send(handler, http.MethodPost, fmt.Sprintf("/api/sample/payments/%d", id), `{"result":"paid"}`, userSession(t, svc, other.ID)), http.StatusNotFound, "not_found")
	assertError(t, send(handler, http.MethodPost, fmt.Sprintf("/api/sample/payments/%d", id), `{"result":"paid"}`, nil), http.StatusUnauthorized, "unauthorized")

	for _, result := range []string{"cancelled", "failed"} {
		t.Run(result, func(t *testing.T) {
			freshHandler, freshSvc, freshCookie, freshUser := donationsHandler(t)
			_, _, _ = donationFixtures(t, freshSvc)
			started := decodeObject(t, send(freshHandler, http.MethodPost, "/api/donations", newDonationBody, freshCookie), http.StatusCreated)
			pay := send(freshHandler, http.MethodPost, fmt.Sprintf("/api/sample/payments/%.0f", started["id"].(float64)), `{"result":"`+result+`"}`, freshCookie)
			if pay.Code != http.StatusNoContent {
				t.Fatalf("%s status = %d, body %q", result, pay.Code, pay.Body.String())
			}
			var cats int64
			if err := freshSvc.DB.Model(&models.Cat{}).Where("owner_id = ? AND ends_at IS NOT NULL", freshUser.ID).Count(&cats).Error; err != nil {
				t.Fatal(err)
			}
			if cats != 0 {
				t.Fatalf("%s payment brought %d living cats", result, cats)
			}
		})
	}
}
