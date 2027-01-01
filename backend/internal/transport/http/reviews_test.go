package httpapi

import (
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/pouyatavakoli/safe-step/backend/internal/models"
	"github.com/pouyatavakoli/safe-step/backend/internal/service"
	"github.com/pouyatavakoli/safe-step/backend/internal/testutil"
)

const marketPath = "/api/cities/ashford/neighborhoods/market"

var scoreKeys = []string{"overall", "enough", "confidence", "review_count", "aspects"}

// decodeObject returns the JSON object of a response with this status.
func decodeObject(t *testing.T, rec *httptest.ResponseRecorder, status int) map[string]any {
	t.Helper()
	if rec.Code != status {
		t.Fatalf("status = %d, want %d; body %q", rec.Code, status, rec.Body.String())
	}
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	return body
}

// reviewAspects returns the IDs of the aspects day, night and phone, and creates
// them the first time.
func reviewAspects(t *testing.T, svc *service.Service) []uint {
	t.Helper()
	ids := make([]uint, 3)
	for i, key := range []string{"day", "night", "phone"} {
		var aspect models.Aspect
		if err := svc.DB.Where(models.Aspect{Key: key}).
			Attrs(models.Aspect{Label: key + " safety", IsActive: true, SortOrder: i + 1}).
			FirstOrCreate(&aspect).Error; err != nil {
			t.Fatalf("aspect %s: %v", key, err)
		}
		ids[i] = aspect.ID
	}
	return ids
}

// placesRate publishes a review of a new person with these stars for day, night
// and phone. 0 leaves one out.
func placesRate(t *testing.T, svc *service.Service, neighborhoodID uint, stars ...int) *models.Content {
	t.Helper()
	user := testutil.User(t, svc.DB)
	// Keep the account age fixed relative to the service clock, so that
	// everybody has the same trust.
	if err := svc.DB.Model(&user).Update("created_at", testNow).Error; err != nil {
		t.Fatalf("set test user created_at: %v", err)
	}
	return rateAs(t, svc, user.ID, neighborhoodID, stars...)
}

func rateAs(t *testing.T, svc *service.Service, userID, neighborhoodID uint, stars ...int) *models.Content {
	t.Helper()
	draft := service.ReviewDraft{}
	for i, id := range reviewAspects(t, svc) {
		if i < len(stars) && stars[i] != 0 {
			draft.Aspects = append(draft.Aspects, service.AspectStars{AspectID: id, Stars: stars[i]})
		}
	}
	review, err := svc.CreateReview(userID, neighborhoodID, draft)
	if err != nil {
		t.Fatalf("CreateReview: %v", err)
	}
	return review
}

// assertScore checks a score in a response. aspects holds "key score count enough".
func assertScore(t *testing.T, value any, overall, count float64, enough bool, aspects ...string) {
	t.Helper()
	score, ok := value.(map[string]any)
	if !ok {
		t.Fatalf("score = %v, want an object", value)
	}
	assertKeys(t, score, scoreKeys...)
	if math.Abs(score["overall"].(float64)-overall) > 1e-9 || score["review_count"] != count || score["enough"] != enough {
		t.Fatalf("score = %v, want %v from %v reviews, enough %t", score, overall, count, enough)
	}
	if confidence := score["confidence"].(float64); confidence <= 0 || confidence >= 1 {
		t.Fatalf("confidence = %v", confidence)
	}
	got := []string{}
	for _, item := range score["aspects"].([]any) {
		aspect := item.(map[string]any)
		assertKeys(t, aspect, "aspect_id", "key", "label", "score", "review_count", "enough")
		got = append(got, fmt.Sprintf("%v %.2f %v %v", aspect["key"], aspect["score"], aspect["review_count"], aspect["enough"]))
	}
	if strings.Join(got, ", ") != strings.Join(aspects, ", ") {
		t.Fatalf("aspects = %q, want %q", got, aspects)
	}
}

func TestNeighborhoodDetail_Found(t *testing.T) {
	handler, svc := authTest(t)
	area := userTestPlace(t, svc, "open", "ashford", "market")
	// The same slug in another city must not be found by mistake.
	elsewhere := userTestPlace(t, svc, "open", "briar", "market")
	placesRate(t, svc, elsewhere.ID, 1)
	for range 3 {
		placesRate(t, svc, area.ID, 4, 2)
	}
	placesRate(t, svc, area.ID, 0, 0, 1)

	body := decodeObject(t, send(handler, http.MethodGet, marketPath, "", nil), http.StatusOK)
	assertKeys(t, body, "id", "slug", "name", "status", "score", "city_slug")
	if body["id"] != float64(area.ID) || body["slug"] != "market" || body["city_slug"] != "ashford" || body["status"] != "open" {
		t.Fatalf("detail = %v", body)
	}
	assertScore(t, body["score"], 2.5, 4, true, "day 4.00 3 true", "night 2.00 3 true", "phone 1.00 1 false")
}

func TestNeighborhoodDetail_NoScore(t *testing.T) {
	handler, svc := authTest(t)
	area := userTestPlace(t, svc, "open", "ashford", "market")
	user := testutil.User(t, svc.DB)
	score := func() any {
		return decodeObject(t, send(handler, http.MethodGet, marketPath, "", nil), http.StatusOK)["score"]
	}
	if got := score(); got != nil {
		t.Fatalf("score without reviews = %v, want null", got)
	}
	// It is null again when the only review with stars is gone.
	review := rateAs(t, svc, user.ID, area.ID, 5)
	assertScore(t, score(), 5, 1, false, "day 5.00 1 false")
	if err := svc.Delete(user.ID, review.ID); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if got := score(); got != nil {
		t.Fatalf("score after the delete = %v, want null", got)
	}
}

func TestNeighborhoodDetail_LockedNeighborhood(t *testing.T) {
	handler, svc := authTest(t)
	userTestPlace(t, svc, "locked", "ashford", "market")
	userTestPlace(t, svc, "open", "briar", "old-gate")
	cookie := userSession(t, svc, testutil.User(t, svc.DB).ID)

	for _, path := range []string{
		marketPath,
		"/api/cities/briar/neighborhoods/market",
		"/api/cities/atlantis/neighborhoods/old-gate",
		"/api/cities/briar/neighborhoods/old%00gate",
	} {
		assertError(t, send(handler, http.MethodGet, path, "", nil), http.StatusNotFound, "not_found")
		assertError(t, send(handler, http.MethodPost, path+"/contents", `{"body":"x"}`, cookie), http.StatusNotFound, "not_found")
	}
}

func TestReviews_RemovedEndpoints(t *testing.T) {
	handler, svc := authTest(t)
	userTestPlace(t, svc, "open", "ashford", "market")
	cookie := userSession(t, svc, testutil.User(t, svc.DB).ID)
	for path, method := range map[string]string{
		marketPath + "/rating":   http.MethodPut,
		"/api/me/ratings":        http.MethodGet,
		"/api/safety/dimensions": http.MethodGet,
	} {
		assertError(t, send(handler, method, path, `{}`, cookie), http.StatusNotFound, "not_found")
	}
}

// reviewJSON is a draft with stars for the first aspects.
func reviewJSON(body string, aspects []uint, stars ...int) string {
	ratings := make([]string, len(stars))
	for i, value := range stars {
		ratings[i] = fmt.Sprintf(`{"aspect_id":%d,"stars":%d}`, aspects[i], value)
	}
	return fmt.Sprintf(`{"body":%q,"aspects":[%s],"image_ids":[]}`, body, strings.Join(ratings, ","))
}

func TestCreateReview_Valid(t *testing.T) {
	handler, svc, _, user, cookie := contentTest(t)
	aspects := reviewAspects(t, svc)

	// One person can write many reviews for the same place.
	for range 2 {
		row := decodeObject(t, send(handler, http.MethodPost, marketContents, reviewJSON("Lovely", aspects, 5, 3), cookie), http.StatusCreated)
		assertContentKeys(t, row)
		author, _ := row["author"].(map[string]any)
		if row["kind"] != "review" || row["title"] != "" || row["body"] != "Lovely" || row["status"] != "visible" ||
			row["score"] != float64(0) || row["neighborhood_slug"] != "market" || row["anonymous"] != false ||
			author["id"] != float64(user.ID) {
			t.Fatalf("created = %v", row)
		}
		ratings := row["aspects"].([]any)
		if len(ratings) != 2 || fmt.Sprint(ratings[1]) != fmt.Sprint(map[string]any{
			"aspect_id": float64(aspects[1]), "key": "night", "label": "night safety", "stars": 3.0,
		}) {
			t.Fatalf("aspects = %v", ratings)
		}
	}
	body := decodeObject(t, send(handler, http.MethodGet, marketPath, "", nil), http.StatusOK)
	assertScore(t, body["score"], 4, 2, false, "day 5.00 2 false", "night 3.00 2 false")
	assertIDs(t, listed(t, handler, "?aspect=phone", 0))
	if rows := listed(t, handler, "?aspect=night&limit=1", 2); len(rows) != 1 {
		t.Fatalf("page = %v, want one review", rows)
	}

	// Only what is there needs to be sent.
	row := decodeObject(t, send(handler, http.MethodPost, marketContents, `{"body":"Only text"}`, cookie), http.StatusCreated)
	if ratings, ok := row["aspects"].([]any); !ok || len(ratings) != 0 {
		t.Fatalf("aspects = %v, want an empty list", row["aspects"])
	}
	if images, ok := row["images"].([]any); !ok || len(images) != 0 {
		t.Fatalf("images = %v, want an empty list", row["images"])
	}
}

func TestCreateReview_Invalid(t *testing.T) {
	handler, svc, _, _, cookie := contentTest(t)
	aspects := reviewAspects(t, svc)
	one := aspects[0]
	for name, body := range map[string]string{
		"empty object":    `{}`,
		"all three empty": `{"body":" ","aspects":[],"image_ids":[]}`,
		"body length":     `{"body":"` + strings.Repeat("x", 10001) + `"}`,
		"NUL":             `{"body":"\u0000"}`,
		"kind":            `{"kind":"review","body":"x"}`,
		"title":           `{"title":"x","body":"x"}`,
		"no stars":        fmt.Sprintf(`{"aspects":[{"aspect_id":%d}]}`, one),
		"six stars":       reviewJSON("", aspects, 6),
		"half a star":     fmt.Sprintf(`{"aspects":[{"aspect_id":%d,"stars":3.5}]}`, one),
		"repeated":        reviewJSON("", []uint{one, one}, 3, 4),
		"unknown aspect":  reviewJSON("", []uint{999999}, 3),
		"too large":       `{"aspects":[{"aspect_id":9223372036854775808,"stars":3}]}`,
		"negative":        `{"aspects":[{"aspect_id":-1,"stars":3}]}`,
		"unknown image":   `{"body":"x","image_ids":[999999]}`,
		"bad json":        `{`,
	} {
		t.Run(name, func(t *testing.T) {
			assertError(t, send(handler, http.MethodPost, marketContents, body, cookie), http.StatusBadRequest, "invalid")
		})
	}
	listed(t, handler, "", 0)
}

func TestEditReview_ReplacesAll(t *testing.T) {
	handler, svc, _, _, cookie := contentTest(t)
	aspects := reviewAspects(t, svc)
	row := decodeObject(t, send(handler, http.MethodPost, marketContents, reviewJSON("Lovely", aspects, 5, 3), cookie), http.StatusCreated)
	path := contentPath(uint(row["id"].(float64)), "")

	row = decodeObject(t, send(handler, http.MethodPatch, path, reviewJSON("", aspects, 1), cookie), http.StatusOK)
	assertContentKeys(t, row)
	if row["body"] != "" || len(row["aspects"].([]any)) != 1 || row["edited_at"] == nil {
		t.Fatalf("edited = %v", row)
	}
	body := decodeObject(t, send(handler, http.MethodGet, marketPath, "", nil), http.StatusOK)
	assertScore(t, body["score"], 1, 1, false, "day 1.00 1 false")
	assertError(t, send(handler, http.MethodPatch, path, `{"body":""}`, cookie), http.StatusBadRequest, "invalid")
}

func TestContent_Anonymous(t *testing.T) {
	handler, svc, area, user, cookie := contentTest(t)
	review := rateAs(t, svc, user.ID, area.ID, 4)
	if err := svc.DB.Model(review).UpdateColumn("is_anonymous", true).Error; err != nil {
		t.Fatalf("make anonymous: %v", err)
	}
	guest := decodeObject(t, send(handler, http.MethodGet, contentPath(review.ID, ""), "", nil), http.StatusOK)
	if guest["anonymous"] != true || guest["author"] != nil {
		t.Fatalf("guest sees %v", guest)
	}
	own := decodeObject(t, send(handler, http.MethodGet, contentPath(review.ID, ""), "", cookie), http.StatusOK)
	if author, _ := own["author"].(map[string]any); own["anonymous"] != true || author["id"] != float64(user.ID) {
		t.Fatalf("author sees %v", own)
	}
	profile := fmt.Sprintf("/api/users/%d", user.ID)
	if body := decodeObject(t, send(handler, http.MethodGet, profile+"/contents", "", nil), http.StatusOK); body["total"] != 0.0 {
		t.Fatalf("profile lists %v", body)
	}
	if body := decodeObject(t, send(handler, http.MethodGet, profile, "", nil), http.StatusOK); body["contribution_count"] != 0.0 {
		t.Fatalf("profile counts %v", body)
	}
}
