package httpapi

import (
	"bytes"
	"context"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/pouyatavakoli/safe-step/backend/internal/mail"
	"github.com/pouyatavakoli/safe-step/backend/internal/service"
)

func testHandler(logs io.Writer) http.Handler {
	logger := slog.New(slog.NewTextHandler(logs, nil))
	mailer := mail.NewLogMailer(slog.New(slog.NewTextHandler(io.Discard, nil)))
	return NewHandler(logger, service.New(nil), true, mailer, "http://localhost:3000")
}

func TestHealth(t *testing.T) {
	rec := httptest.NewRecorder()
	testHandler(io.Discard).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/health", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if got := strings.TrimSpace(rec.Body.String()); got != `{"status":"ok"}` {
		t.Fatalf("body = %q", got)
	}
}

func TestUnknownRouteAndMethod(t *testing.T) {
	handler := testHandler(io.Discard)

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/nothing", nil))
	assertError(t, rec, http.StatusNotFound, "not_found")

	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/health", nil))
	assertError(t, rec, http.StatusMethodNotAllowed, "method_not_allowed")
	if got := rec.Header().Get("Allow"); got != "GET, HEAD" {
		t.Fatalf("Allow = %q", got)
	}
}

func TestServer_Timeouts(t *testing.T) {
	server := NewServer(http.NotFoundHandler(), slog.New(slog.NewTextHandler(io.Discard, nil)))

	for name, timeout := range map[string]time.Duration{
		"read header": server.ReadHeaderTimeout,
		"read":        server.ReadTimeout,
		"write":       server.WriteTimeout,
		"idle":        server.IdleTimeout,
	} {
		if timeout <= 0 {
			t.Errorf("%s timeout is not set", name)
		}
	}
}

func TestServe_GracefulShutdown(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}

	started := make(chan struct{})
	release := make(chan struct{})
	handler := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		close(started)
		<-release
		w.WriteHeader(http.StatusNoContent)
	})
	server := NewServer(handler, slog.New(slog.NewTextHandler(io.Discard, nil)))
	shuttingDown := make(chan struct{})
	server.RegisterOnShutdown(func() { close(shuttingDown) })

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	served := make(chan error, 1)
	go func() { served <- Serve(ctx, server, listener) }()

	status := make(chan int, 1)
	go func() {
		response, err := http.Get("http://" + listener.Addr().String())
		if err != nil {
			status <- 0
			return
		}
		response.Body.Close()
		status <- response.StatusCode
	}()

	<-started
	cancel()
	<-shuttingDown
	close(release)

	if got := <-status; got != http.StatusNoContent {
		t.Fatalf("open request got status %d, want 204", got)
	}
	select {
	case err := <-served:
		if err != nil {
			t.Fatalf("Serve() = %v, want nil", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Serve() did not return")
	}
}

func TestCrossOriginPost_Rejected(t *testing.T) {
	a := testAPI(io.Discard)
	changed := false
	handler := a.middleware(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		changed = true
		w.WriteHeader(http.StatusNoContent)
	}))

	for _, tc := range []struct {
		name    string
		method  string
		headers map[string]string
		allowed bool
	}{
		{"cross-site POST", http.MethodPost, map[string]string{"Sec-Fetch-Site": "cross-site"}, false},
		{"same-site DELETE", http.MethodDelete, map[string]string{"Sec-Fetch-Site": "same-site"}, false},
		{"foreign Origin", http.MethodPost, map[string]string{"Origin": "https://evil.example.test"}, false},
		{"same-origin POST", http.MethodPost, map[string]string{"Sec-Fetch-Site": "same-origin"}, true},
		{"cross-site GET", http.MethodGet, map[string]string{"Sec-Fetch-Site": "cross-site"}, true},
		{"not a browser", http.MethodPost, nil, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			changed = false
			req := httptest.NewRequest(tc.method, "/api/test", nil)
			for key, value := range tc.headers {
				req.Header.Set(key, value)
			}
			rec := httptest.NewRecorder()

			handler.ServeHTTP(rec, req)

			if changed != tc.allowed {
				t.Fatalf("handler ran = %v, want %v", changed, tc.allowed)
			}
			if !tc.allowed {
				assertError(t, rec, http.StatusForbidden, "not_allowed")
			}
		})
	}
}

func TestPanic_Returns500(t *testing.T) {
	var logs bytes.Buffer
	handler := testAPI(&logs).middleware(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		panic("database exploded")
	}))
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/test", nil))

	assertError(t, rec, http.StatusInternalServerError, "internal")
	if strings.Contains(rec.Body.String(), "exploded") {
		t.Fatalf("response exposes the panic: %q", rec.Body.String())
	}
	for _, want := range []string{"database exploded", "status=500"} {
		if !strings.Contains(logs.String(), want) {
			t.Fatalf("logs lack %q: %q", want, logs.String())
		}
	}
}

func TestPanic_AfterResponseStartedAborts(t *testing.T) {
	handler := testAPI(io.Discard).middleware(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		panic("late")
	}))

	defer func() {
		if got := recover(); got != http.ErrAbortHandler {
			t.Fatalf("panic = %v, want http.ErrAbortHandler", got)
		}
	}()
	handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/api/test", nil))
}

func TestRequestLog_LeavesOutSecrets(t *testing.T) {
	var logs bytes.Buffer
	req := httptest.NewRequest(http.MethodPost, "/api/health?token=query-secret", strings.NewReader("body-secret"))
	req.Header.Set("Cookie", "session=cookie-secret")
	req.Header.Set("Authorization", "Bearer header-secret")

	testHandler(&logs).ServeHTTP(httptest.NewRecorder(), req)

	if !strings.Contains(logs.String(), "path=/api/health") {
		t.Fatalf("request not logged: %q", logs.String())
	}
	if strings.Contains(logs.String(), "secret") {
		t.Fatalf("logs hold a secret: %q", logs.String())
	}
}

// crossOriginStatus sends a request as a browser does through the front end on
// plain HTTP: with Origin, without Sec-Fetch-Site, and with the host of the API.
func crossOriginStatus(site, origin string) int {
	a := testAPI(io.Discard)
	a.siteURL = site
	req := httptest.NewRequest(http.MethodPost, "http://127.0.0.1:8080/api/test", nil)
	req.Header.Set("Origin", origin)
	rec := httptest.NewRecorder()
	a.middleware(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})).ServeHTTP(rec, req)
	return rec.Code
}

func TestCrossOrigin_TrustsSite(t *testing.T) {
	for site, origin := range map[string]string{
		"http://192.168.1.10:3000":      "http://192.168.1.10:3000",
		"http://192.168.1.10:3000/":     "http://192.168.1.10:3000",
		"https://Safe.Example.test:443": "https://safe.example.test",
		"http://safe.example.test:80/x": "http://safe.example.test",
	} {
		if got := crossOriginStatus(site, origin); got != http.StatusNoContent {
			t.Errorf("site %s, origin %s = %d; want 204", site, origin, got)
		}
	}
}

func TestCrossOrigin_RefusesOthers(t *testing.T) {
	const site = "http://192.168.1.10:3000"
	for _, origin := range []string{"http://192.168.1.10", "https://192.168.1.10:3000", "http://192.168.1.11:3000", "https://evil.example.test", "null"} {
		if got := crossOriginStatus(site, origin); got != http.StatusForbidden {
			t.Errorf("origin %s = %d; want 403", origin, got)
		}
	}
}
