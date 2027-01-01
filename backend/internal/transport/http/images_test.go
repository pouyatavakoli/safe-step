package httpapi

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image"
	"image/png"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/pouyatavakoli/safe-step/backend/internal/service"
	"github.com/pouyatavakoli/safe-step/backend/internal/testutil"
)

func testPicture(t *testing.T) []byte {
	t.Helper()
	var out bytes.Buffer
	if err := png.Encode(&out, image.NewGray(image.Rect(0, 0, 8, 8))); err != nil {
		t.Fatalf("encode picture: %v", err)
	}
	return out.Bytes()
}

func upload(handler http.Handler, contentType string, data []byte, cookie *http.Cookie) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, "/api/images", bytes.NewReader(data))
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	if cookie != nil {
		req.AddCookie(cookie)
	}
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec
}

func TestUploadImage_ThenRead(t *testing.T) {
	handler, svc := authTest(t)
	cookie := userSession(t, svc, testutil.User(t, svc.DB).ID)
	rec := upload(handler, "image/png", testPicture(t), cookie)
	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d %s; want 201", rec.Code, rec.Body.String())
	}
	var created map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}
	assertKeys(t, created, "id", "url")
	url := fmt.Sprintf("/api/images/%v", created["id"])
	if created["url"] != url {
		t.Fatalf("url = %v; want %s", created["url"], url)
	}

	rec = send(handler, http.MethodGet, url, "", cookie)
	if rec.Code != http.StatusOK {
		t.Fatalf("read = %d; want 200", rec.Code)
	}
	for name, want := range map[string]string{
		"Content-Type": "image/jpeg", "X-Content-Type-Options": "nosniff", "Cache-Control": "private, max-age=300",
	} {
		if got := rec.Header().Get(name); got != want {
			t.Errorf("%s = %q; want %q", name, got, want)
		}
	}
	if _, format, err := image.Decode(rec.Body); err != nil || format != "jpeg" {
		t.Errorf("picture is %q, %v; want jpeg", format, err)
	}

	// Nobody else can see it before it is published, and the answer is not kept.
	rec = send(handler, http.MethodGet, url, "", nil)
	assertError(t, rec, http.StatusNotFound, "not_found")
	if got := rec.Header().Get("Cache-Control"); got != "" {
		t.Errorf("Cache-Control of a 404 = %q", got)
	}
	for _, id := range []string{"0", "abc", "-1", "99999999999999999999"} {
		assertError(t, send(handler, http.MethodGet, "/api/images/"+id, "", cookie), http.StatusNotFound, "not_found")
	}
}

func TestUploadImage_RefusedRequests(t *testing.T) {
	handler, svc := authTest(t)
	user, banned := testutil.User(t, svc.DB), testutil.User(t, svc.DB)
	testutil.Ban(t, svc.DB, banned, nil)
	cookie := userSession(t, svc, user.ID)
	picture := testPicture(t)

	assertError(t, upload(handler, "image/png", picture, nil), http.StatusUnauthorized, "unauthorized")
	assertError(t, upload(handler, "image/png", picture, userSession(t, svc, banned.ID)), http.StatusForbidden, "not_allowed")
	for _, contentType := range []string{"", "image/gif", "text/plain", "multipart/form-data; boundary=x", "image/"} {
		assertError(t, upload(handler, contentType, picture, cookie), http.StatusBadRequest, "invalid")
	}
	assertError(t, upload(handler, "image/jpeg", []byte("no picture"), cookie), http.StatusBadRequest, "invalid")
	assertError(t, upload(handler, "image/jpeg", nil, cookie), http.StatusBadRequest, "invalid")

	tooLarge := upload(handler, "image/png", append(picture, make([]byte, service.MaxImageBytes)...), cookie)
	assertError(t, tooLarge, http.StatusBadRequest, "invalid")
	if !strings.Contains(tooLarge.Body.String(), "5 MB") {
		t.Errorf("answer = %s; want the limit", tooLarge.Body.String())
	}

	// A picture over the limit for JSON, but under its own, is fine.
	large := append(picture, make([]byte, 2*maxBodyBytes)...)
	if rec := upload(handler, "image/png", large, cookie); rec.Code != http.StatusCreated {
		t.Errorf("2 MB picture = %d; want 201", rec.Code)
	}
}

// A slow phone must be able to send a picture for longer than readTimeout.
func TestUploadImage_SlowConnection(t *testing.T) {
	handler, svc := authTest(t)
	cookie := userSession(t, svc, testutil.User(t, svc.DB).ID)
	server := NewServer(handler, slog.New(slog.NewTextHandler(io.Discard, nil)))
	server.ReadTimeout, server.WriteTimeout = 200*time.Millisecond, 200*time.Millisecond
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	go server.Serve(listener)
	defer server.Close()

	picture := testPicture(t)
	reader, writer := io.Pipe()
	go func() {
		_, _ = writer.Write(picture[:20])
		time.Sleep(500 * time.Millisecond)
		_, _ = writer.Write(picture[20:])
		writer.Close()
	}()
	req, err := http.NewRequest(http.MethodPost, "http://"+listener.Addr().String()+"/api/images", reader)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "image/png")
	req.AddCookie(cookie)
	response, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("slow upload: %v", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusCreated {
		t.Fatalf("slow upload = %d; want 201", response.StatusCode)
	}
}
