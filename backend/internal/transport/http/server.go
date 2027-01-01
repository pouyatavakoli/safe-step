// Package httpapi is the HTTP transport of the SafeStep API.
package httpapi

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"runtime/debug"
	"strings"
	"time"

	"github.com/pouyatavakoli/safe-step/backend/internal/mail"
	"github.com/pouyatavakoli/safe-step/backend/internal/payment"
	"github.com/pouyatavakoli/safe-step/backend/internal/service"
)

const (
	readHeaderTimeout = 5 * time.Second
	readTimeout       = 15 * time.Second
	writeTimeout      = 30 * time.Second
	idleTimeout       = 60 * time.Second
	shutdownTimeout   = 10 * time.Second
)

// NewHandler returns the root handler of the API. The optional payments
// provider enables test payments; when it is omitted payments are off.
func NewHandler(
	logger *slog.Logger,
	svc *service.Service,
	cookieSecure bool,
	mailer mail.Mailer,
	appURL string,
	providers ...payment.Provider,
) http.Handler {
	a := &api{logger: logger, siteURL: appURL}
	var pay payment.Provider
	if len(providers) > 0 && providers[0] != nil {
		pay = providers[0]
	} else {
		// No provider was passed: payments are off.
		pay, _ = payment.FromConfig("")
	}
	auth := &authAPI{
		api:          a,
		service:      svc,
		cookieSecure: cookieSecure,
		mailer:       mailer,
		appURL:       appURL,
	}
	places := &placesAPI{api: a, service: svc}
	users := &usersAPI{api: a, service: svc}
	content := &contentAPI{api: a, service: svc}
	aspects := &aspectsAPI{api: a, service: svc}
	images := &imagesAPI{api: a, service: svc}
	cats := &catsAPI{api: a, service: svc}
	donations := &donationsAPI{api: a, service: svc, payments: pay}

	notifications := &notificationsAPI{api: a, service: svc}
	admin := &adminAPI{api: a, service: svc}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", a.health)
	mux.HandleFunc("GET /api/cities", places.listCities)
	mux.HandleFunc("GET /api/cities/{slug}/map", places.mapAreas)
	mux.HandleFunc("GET /api/cities/{city}/neighborhoods/{slug}", places.neighborhood)
	mux.HandleFunc("GET /api/cities/{city}/neighborhoods/{slug}/contents", content.list)
	mux.Handle("POST /api/cities/{city}/neighborhoods/{slug}/contents", auth.RequireLogin(http.HandlerFunc(content.create)))
	mux.HandleFunc("GET /api/contents/{id}", content.get)
	mux.HandleFunc("GET /api/contents/{id}/thread", content.thread)
	mux.HandleFunc("GET /api/contents/{id}/neighbors", content.neighbors)
	mux.Handle("POST /api/contents/{id}/replies", auth.RequireLogin(http.HandlerFunc(content.reply)))
	mux.Handle("PATCH /api/contents/{id}", auth.RequireLogin(http.HandlerFunc(content.edit)))
	mux.Handle("DELETE /api/contents/{id}", auth.RequireLogin(http.HandlerFunc(content.remove)))
	mux.Handle("PUT /api/contents/{id}/vote", auth.RequireLogin(http.HandlerFunc(content.vote)))
	mux.Handle("POST /api/contents/{id}/reports", auth.RequireLogin(http.HandlerFunc(content.reportContent)))
	mux.Handle("POST /api/users/{id}/reports", auth.RequireLogin(http.HandlerFunc(content.reportUser)))
	mux.Handle("POST /api/cats/{id}/reports", auth.RequireLogin(http.HandlerFunc(content.reportCat)))
	mux.HandleFunc("GET /api/cats/shop", cats.listShop)
	mux.HandleFunc("GET /api/cats/friends", cats.listFriends)
	mux.HandleFunc("GET /api/cities/{city}/cats", cats.listCityCats)
	mux.Handle("GET /api/me/cats", auth.RequireLogin(http.HandlerFunc(cats.myCats)))
	mux.Handle("PATCH /api/cats/{id}", auth.RequireLogin(http.HandlerFunc(cats.updateCat)))
	mux.Handle("POST /api/donations", auth.RequireLogin(http.HandlerFunc(donations.startDonation)))
	mux.Handle("GET /api/donations/{id}", auth.RequireLogin(http.HandlerFunc(donations.getDonation)))
	mux.Handle("GET /api/me/donations", auth.RequireLogin(http.HandlerFunc(donations.myDonations)))
	if pay != nil && pay.Mode() == "test" {
		mux.Handle("POST /api/sample/payments/{id}", auth.RequireLogin(http.HandlerFunc(donations.samplePayment)))
	}
	mux.HandleFunc("GET /api/users/{id}", users.profile)
	mux.HandleFunc("GET /api/users/{id}/contents", users.contents)
	mux.HandleFunc("GET /api/aspects", aspects.list)
	mux.Handle("POST /api/images", auth.RequireLogin(http.HandlerFunc(images.upload)))
	mux.HandleFunc("GET /api/images/{id}", images.read)
	mux.HandleFunc("POST /api/auth/register", auth.register)
	mux.HandleFunc("POST /api/auth/login", auth.login)
	mux.HandleFunc("POST /api/auth/logout", auth.logout)
	mux.Handle("GET /api/me", auth.RequireLogin(http.HandlerFunc(auth.me)))
	mux.Handle("PATCH /api/me", auth.RequireLogin(http.HandlerFunc(auth.updateProfile)))
	mux.Handle("PUT /api/me/email", auth.RequireLogin(http.HandlerFunc(auth.changeEmail)))
	mux.Handle("PUT /api/me/password", auth.RequireLogin(http.HandlerFunc(auth.changePassword)))
	mux.Handle("POST /api/me/sessions/end-others", auth.RequireLogin(http.HandlerFunc(auth.endOtherSessions)))
	mux.Handle("POST /api/me/delete", auth.RequireLogin(http.HandlerFunc(auth.deleteAccount)))
	mux.Handle("PUT /api/me/cities/{id}", auth.RequireLogin(http.HandlerFunc(auth.linkCity)))
	mux.Handle("DELETE /api/me/cities/{id}", auth.RequireLogin(http.HandlerFunc(auth.unlinkCity)))
	mux.Handle("POST /api/me/application", auth.RequireLogin(http.HandlerFunc(auth.apply)))
	mux.Handle("GET /api/admin/me", auth.RequireAdmin(http.HandlerFunc(auth.me)))
	mux.Handle("GET /api/admin/stats", auth.RequireAdmin(http.HandlerFunc(admin.stats)))
	mux.Handle("GET /api/admin/aspects", auth.RequireAdmin(http.HandlerFunc(admin.aspects)))
	mux.Handle("POST /api/admin/aspects", auth.RequireAdmin(http.HandlerFunc(admin.addAspect)))
	mux.Handle("PATCH /api/admin/aspects/{id}", auth.RequireAdmin(http.HandlerFunc(admin.updateAspect)))
	mux.Handle("GET /api/admin/settings", auth.RequireAdmin(http.HandlerFunc(admin.settings)))
	mux.Handle("PUT /api/admin/settings/{key}", auth.RequireAdmin(http.HandlerFunc(admin.updateSetting)))
	mux.Handle("GET /api/admin/activity", auth.RequireAdmin(http.HandlerFunc(admin.activity)))
	mux.Handle("GET /api/admin/reports", auth.RequireAdmin(http.HandlerFunc(admin.reports)))
	mux.Handle("GET /api/admin/users", auth.RequireAdmin(http.HandlerFunc(admin.users)))
	mux.Handle("POST /api/admin/users/{id}/ban", auth.RequireAdmin(http.HandlerFunc(admin.banUser)))
	mux.Handle("DELETE /api/admin/users/{id}/ban", auth.RequireAdmin(http.HandlerFunc(admin.liftBan)))
	mux.Handle("POST /api/admin/reports/{id}/resolve", auth.RequireAdmin(http.HandlerFunc(admin.resolveReport)))
	mux.Handle("GET /api/admin/cities/{city}/neighborhoods", auth.RequireAdmin(http.HandlerFunc(admin.adminNeighborhoods)))
	mux.Handle("PATCH /api/admin/cities/{city}/neighborhoods", auth.RequireAdmin(http.HandlerFunc(admin.setNeighborhoodsStatus)))
	mux.Handle("POST /api/admin/cities/{city}/neighborhoods", auth.RequireAdmin(http.HandlerFunc(admin.addNeighborhoods)))
	mux.Handle("PATCH /api/admin/cities/{city}/neighborhoods/{id}", auth.RequireAdmin(http.HandlerFunc(admin.renameNeighborhood)))
	mux.Handle("DELETE /api/admin/cities/{city}/neighborhoods/{id}", auth.RequireAdmin(http.HandlerFunc(admin.deleteNeighborhood)))
	mux.Handle("POST /api/admin/cities", auth.RequireAdmin(http.HandlerFunc(admin.createCity)))
	mux.Handle("PATCH /api/admin/cities/{id}", auth.RequireAdmin(http.HandlerFunc(admin.updateCity)))
	mux.Handle("DELETE /api/admin/cities/{id}", auth.RequireAdmin(http.HandlerFunc(admin.deleteCity)))
	mux.Handle("GET /api/admin/applications", auth.RequireAdmin(http.HandlerFunc(admin.applications)))
	mux.Handle("POST /api/admin/applications/{id}/decide", auth.RequireAdmin(http.HandlerFunc(admin.decideApplication)))
	mux.Handle("GET /api/admin/team", auth.RequireAdmin(http.HandlerFunc(admin.team)))
	mux.Handle("DELETE /api/admin/team/{id}", auth.RequireAdmin(http.HandlerFunc(admin.removeAdmin)))
	mux.Handle("POST /api/admin/team/{id}/grants", auth.RequireAdmin(http.HandlerFunc(admin.grantPermission)))
	mux.Handle("DELETE /api/admin/grants/{id}", auth.RequireAdmin(http.HandlerFunc(admin.revokeGrant)))
	mux.Handle("GET /api/admin/contents", auth.RequireAdmin(http.HandlerFunc(admin.contents)))
	mux.Handle("PATCH /api/admin/contents/{id}", auth.RequireAdmin(http.HandlerFunc(admin.updateContent)))
	mux.Handle("GET /api/admin/cats", auth.RequireAdmin(http.HandlerFunc(admin.cats)))
	mux.Handle("PATCH /api/admin/cats/{id}", auth.RequireAdmin(http.HandlerFunc(admin.updateCat)))
	mux.Handle("PUT /api/admin/cats/prices/{breed}", auth.RequireAdmin(http.HandlerFunc(admin.setCatPrice)))
	mux.Handle("GET /api/admin/donations", auth.RequireAdmin(http.HandlerFunc(admin.donations)))
	mux.Handle("GET /api/admin/donations/{id}", auth.RequireAdmin(http.HandlerFunc(admin.donation)))
	mux.Handle("POST /api/admin/donations/{id}/delete", auth.RequireAdmin(http.HandlerFunc(admin.deleteDonation)))
	mux.Handle("GET /api/admin/income", auth.RequireAdmin(http.HandlerFunc(admin.income)))
	mux.HandleFunc("POST /api/auth/password/forgot", auth.forgotPassword)
	mux.HandleFunc("POST /api/auth/password/reset", auth.resetPassword)
	mux.HandleFunc("POST /api/auth/email/verify", auth.verifyEmail)
	mux.HandleFunc("POST /api/auth/email/resend", auth.resendVerification)
	mux.Handle("GET /api/notifications", auth.RequireLogin(http.HandlerFunc(notifications.list)))
	mux.Handle("POST /api/notifications/read", auth.RequireLogin(http.HandlerFunc(notifications.markRead)))

	return backgroundHandler{
		Handler: a.middleware(auth.loadUser(a.routes(mux))),
		wait:    auth.wait,
	}
}

// middleware wraps every request. Logging is outermost, so it also records
// rejected requests and recovered panics.
func (a *api) middleware(next http.Handler) http.Handler {
	return a.logRequests(a.recoverPanics(a.rejectCrossOrigin(next)))
}

// logRequests logs one line per request. It leaves out the query string,
// headers and bodies, which can carry tokens and cookies.
func (a *api) logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		recorder := &statusRecorder{ResponseWriter: w}
		defer func() {
			status := recorder.status
			if status == 0 {
				status = http.StatusOK
			}
			a.logger.Info("request",
				"method", r.Method,
				"path", r.URL.Path,
				"status", status,
				"duration", time.Since(start))
		}()
		next.ServeHTTP(recorder, r)
	})
}

// recoverPanics turns a panic into a logged 500. If the response has already
// started, it aborts the connection so the client sees it is incomplete.
func (a *api) recoverPanics(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		recorder := &statusRecorder{ResponseWriter: w}
		defer func() {
			value := recover()
			if value == nil {
				return
			}
			if value == http.ErrAbortHandler {
				panic(value)
			}
			a.logger.Error("panic", "value", fmt.Sprint(value), "stack", string(debug.Stack()))
			if recorder.status != 0 {
				panic(http.ErrAbortHandler)
			}
			a.writeErrorStatus(w, http.StatusInternalServerError, "internal", "internal error")
		}()
		next.ServeHTTP(recorder, r)
	})
}

// rejectCrossOrigin refuses state-changing requests sent by another origin.
// GET, HEAD and OPTIONS always pass, so they must never change data. The front
// end replaces Host with the address of the API. So without Sec-Fetch-Site, which
// browsers leave out on plain HTTP, only its known address shows that a request
// comes from the site.
func (a *api) rejectCrossOrigin(next http.Handler) http.Handler {
	protection := http.NewCrossOriginProtection()
	if origin := originOf(a.siteURL); origin != "" {
		if err := protection.AddTrustedOrigin(origin); err != nil {
			a.logger.Error("address of the site is not trusted", "origin", origin, "error", err)
		}
	}
	protection.SetDenyHandler(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		a.writeErrorStatus(w, http.StatusForbidden, "not_allowed", "cross-origin request not allowed")
	}))
	return protection.Handler(next)
}

// originOf returns the origin of an address as browsers send it: in lower case
// and without the default port. It is empty for anything but http and https.
func originOf(address string) string {
	u, err := url.Parse(strings.ToLower(address))
	if err != nil || u.Host == "" {
		return ""
	}
	switch u.Scheme {
	case "http":
		return "http://" + strings.TrimSuffix(u.Host, ":80")
	case "https":
		return "https://" + strings.TrimSuffix(u.Host, ":443")
	}
	return ""
}

// statusRecorder remembers the status of a response.
type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (s *statusRecorder) WriteHeader(status int) {
	// 1xx responses are interim; the final status follows.
	if s.status == 0 && status >= http.StatusOK {
		s.status = status
	}
	s.ResponseWriter.WriteHeader(status)
}

func (s *statusRecorder) Write(b []byte) (int, error) {
	if s.status == 0 {
		s.status = http.StatusOK
	}
	return s.ResponseWriter.Write(b)
}

// Unwrap lets http.ResponseController reach the underlying writer.
func (s *statusRecorder) Unwrap() http.ResponseWriter { return s.ResponseWriter }

func (a *api) health(w http.ResponseWriter, _ *http.Request) {
	a.writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// routes serves mux, but answers unknown paths and wrong methods in the API's
// error shape instead of the mux's plain text.
func (a *api) routes(mux *http.ServeMux) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		handler, pattern := mux.Handler(r)
		if pattern != "" {
			mux.ServeHTTP(w, r)
			return
		}

		// Run the mux's own error handler only to learn its status and headers.
		probe := &probeWriter{header: http.Header{}}
		handler.ServeHTTP(probe, r)
		if probe.status == http.StatusMethodNotAllowed {
			w.Header().Set("Allow", probe.header.Get("Allow"))
			a.writeErrorStatus(w, probe.status, "method_not_allowed", "method not allowed")
			return
		}
		a.writeErrorStatus(w, http.StatusNotFound, "not_found", "not found")
	})
}

// probeWriter keeps the status and headers of a response and drops the body.
type probeWriter struct {
	header http.Header
	status int
}

func (p *probeWriter) Header() http.Header         { return p.header }
func (p *probeWriter) WriteHeader(status int)      { p.status = status }
func (p *probeWriter) Write(b []byte) (int, error) { return len(b), nil }

// backgroundHandler is a root handler that can wait for work started after a
// response was sent, such as sending a recovery email.
type backgroundHandler struct {
	http.Handler
	wait func()
}

func (h backgroundHandler) Wait() { h.wait() }

// waitAtMost runs wait, but gives up after limit.
func waitAtMost(wait func(), limit time.Duration) {
	done := make(chan struct{})
	go func() {
		defer close(done)
		wait()
	}()
	select {
	case <-done:
	case <-time.After(limit):
	}
}

// NewServer returns a server for handler with every timeout set.
func NewServer(handler http.Handler, logger *slog.Logger) *http.Server {
	return &http.Server{
		Handler:           handler,
		ReadHeaderTimeout: readHeaderTimeout,
		ReadTimeout:       readTimeout,
		WriteTimeout:      writeTimeout,
		IdleTimeout:       idleTimeout,
		ErrorLog:          slog.NewLogLogger(logger.Handler(), slog.LevelError),
	}
}

// Serve serves on listener until ctx is cancelled, then stops accepting
// connections and waits up to shutdownTimeout for open requests to finish.
// It then waits up to shutdownTimeout for background work, so the database
// stays open for it, but a stuck mail server cannot block the shutdown.
func Serve(ctx context.Context, server *http.Server, listener net.Listener) error {
	if worker, ok := server.Handler.(interface{ Wait() }); ok {
		defer waitAtMost(worker.Wait, shutdownTimeout)
	}
	served := make(chan error, 1)
	go func() { served <- server.Serve(listener) }()

	select {
	case err := <-served:
		return err
	case <-ctx.Done():
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		return errors.Join(err, server.Close())
	}
	if err := <-served; !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}
