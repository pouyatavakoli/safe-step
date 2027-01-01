package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/pouyatavakoli/safe-step/backend/internal/mail"
	"github.com/pouyatavakoli/safe-step/backend/internal/models"
	"github.com/pouyatavakoli/safe-step/backend/internal/service"
	"github.com/pouyatavakoli/safe-step/backend/internal/testutil"
)

// captureMailer records the messages an endpoint sends, or fails on demand.
type captureMailer struct {
	mu       sync.Mutex
	messages []mail.Message
	err      error
}

func (m *captureMailer) Send(_ context.Context, msg mail.Message) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.err != nil {
		return m.err
	}
	m.messages = append(m.messages, msg)
	return nil
}

func (m *captureMailer) all() []mail.Message {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]mail.Message(nil), m.messages...)
}

// waitForMessages waits for background mail work to record want messages.
func waitForMessages(t *testing.T, mailer *captureMailer, want int) []mail.Message {
	t.Helper()

	deadline := time.Now().Add(5 * time.Second)
	for {
		messages := mailer.all()
		if len(messages) >= want {
			return messages
		}
		if time.Now().After(deadline) {
			t.Fatalf("got %d messages, want %d", len(messages), want)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// waitForBackground waits for the work a handler started after responding.
func waitForBackground(t *testing.T, handler http.Handler) {
	t.Helper()

	worker, ok := handler.(interface{ Wait() })
	if !ok {
		t.Fatal("handler does not wait for background work")
	}
	worker.Wait()
}

// blockingMailer holds Send until the test releases it.
type blockingMailer struct {
	started chan struct{}
	release chan struct{}
}

func (m *blockingMailer) Send(_ context.Context, _ mail.Message) error {
	close(m.started)
	<-m.release
	return nil
}

// lockedBuffer is a bytes.Buffer safe for concurrent log writes and reads.
type lockedBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *lockedBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *lockedBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

func (b *lockedBuffer) Reset() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.buf.Reset()
}

func waitForLogToken(t *testing.T, read func() string) string {
	t.Helper()

	deadline := time.Now().Add(5 * time.Second)
	for {
		if match := tokenPattern.FindStringSubmatch(read()); len(match) == 2 {
			return match[1]
		}
		if time.Now().After(deadline) {
			t.Fatal("no token appeared in the log")
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// authTestWithMailer returns the API with a fixed clock and a capturing mailer.
func authTestWithMailer(t *testing.T) (http.Handler, *service.Service, *captureMailer) {
	t.Helper()

	svc := service.New(testutil.NewDB(t))
	svc.Now = func() time.Time { return testNow }
	mailer := &captureMailer{}
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	handler := NewHandler(logger, svc, true, mailer, "http://localhost:3000")
	return handler, svc, mailer
}

var tokenPattern = regexp.MustCompile(`token=([0-9a-f]{64})`)

// tokenFromMessage returns the token embedded in the emailed link.
func tokenFromMessage(t *testing.T, msg mail.Message) string {
	t.Helper()

	match := tokenPattern.FindStringSubmatch(msg.Text)
	if len(match) != 2 {
		t.Fatalf("no token in message %q", msg.Text)
	}
	return match[1]
}

func emailBody(email string) string {
	data, _ := json.Marshal(emailRequest{Email: email})
	return string(data)
}

func TestForgotAndResend_SameResponse(t *testing.T) {
	handler, svc, mailer := authTestWithMailer(t)
	user := registerUser(t, svc)

	for _, tc := range []struct {
		path        string
		wantSubject string
		wantLink    string
	}{
		{"/api/auth/password/forgot", "Reset your SafeStep password", "/reset-password?token="},
		{"/api/auth/email/resend", "Verify your SafeStep email", "/verify-email?token="},
	} {
		existing := send(handler, http.MethodPost, tc.path, emailBody(user.Email), nil)
		unknown := send(handler, http.MethodPost, tc.path, emailBody("nobody@example.test"), nil)
		invalid := send(handler, http.MethodPost, tc.path, emailBody("not-an-email"), nil)

		for _, rec := range []*http.Response{existing.Result(), unknown.Result(), invalid.Result()} {
			if rec.StatusCode != http.StatusAccepted {
				t.Fatalf("%s status = %d, want 202", tc.path, rec.StatusCode)
			}
		}
		if existing.Body.String() != unknown.Body.String() || existing.Body.String() != invalid.Body.String() {
			t.Fatalf("different responses for %s: %q vs %q vs %q", tc.path,
				existing.Body.String(), unknown.Body.String(), invalid.Body.String())
		}
		if existing.Body.String() != "" {
			t.Fatalf("expected empty 202 body, got %q", existing.Body.String())
		}

		waitForBackground(t, handler)
		messages := mailer.all()
		if len(messages) != 1 {
			t.Fatalf("%s sent %d messages, want 1", tc.path, len(messages))
		}
		if messages[0].To != user.Email || messages[0].Subject != tc.wantSubject ||
			!strings.Contains(messages[0].Text, "http://localhost:3000"+tc.wantLink) {
			t.Fatalf("%s message = %+v", tc.path, messages[0])
		}
		// Tokens only appear in the emailed link, never in the response.
		if strings.Contains(existing.Body.String(), tokenFromMessage(t, messages[0])) {
			t.Fatalf("%s response leaked the token", tc.path)
		}
		mailer.messages = nil
	}
}

func TestForgot_DoesNotWaitForMailer(t *testing.T) {
	for _, path := range []string{"/api/auth/password/forgot", "/api/auth/email/resend"} {
		t.Run(path, func(t *testing.T) {
			svc := service.New(testutil.NewDB(t))
			svc.Now = func() time.Time { return testNow }
			mailer := &blockingMailer{
				started: make(chan struct{}),
				release: make(chan struct{}),
			}
			logger := slog.New(slog.NewTextHandler(io.Discard, nil))
			handler := NewHandler(logger, svc, true, mailer, "http://localhost:3000")
			user := registerUser(t, svc)

			done := make(chan *httptest.ResponseRecorder, 1)
			go func() {
				done <- send(handler, http.MethodPost, path, emailBody(user.Email), nil)
			}()

			select {
			case rec := <-done:
				if rec.Code != http.StatusAccepted {
					t.Fatalf("status = %d, want 202", rec.Code)
				}
			case <-time.After(2 * time.Second):
				close(mailer.release)
				t.Fatal("response waited for the mailer")
			}

			select {
			case <-mailer.started:
			case <-time.After(2 * time.Second):
				close(mailer.release)
				t.Fatal("background mail work did not start")
			}
			close(mailer.release)
			waitForBackground(t, handler)
		})
	}
}

func TestServe_WaitsForBackgroundMail(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	svc := service.New(testutil.NewDB(t))
	mailer := &blockingMailer{
		started: make(chan struct{}),
		release: make(chan struct{}),
	}
	handler := NewHandler(logger, svc, true, mailer, "http://localhost:3000")
	user := registerUser(t, svc)

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("Listen: %v", err)
	}
	server := NewServer(handler, logger)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	served := make(chan error, 1)
	go func() { served <- Serve(ctx, server, listener) }()

	resp, err := http.Post("http://"+listener.Addr().String()+"/api/auth/password/forgot",
		"application/json", strings.NewReader(emailBody(user.Email)))
	if err != nil {
		close(mailer.release)
		t.Fatalf("POST forgot: %v", err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusAccepted {
		close(mailer.release)
		t.Fatalf("forgot status = %d, want 202", resp.StatusCode)
	}
	select {
	case <-mailer.started:
	case <-time.After(2 * time.Second):
		close(mailer.release)
		t.Fatal("background mail work did not start")
	}

	cancel()
	select {
	case <-served:
		close(mailer.release)
		t.Fatal("Serve returned before background mail finished")
	case <-time.After(100 * time.Millisecond):
	}

	close(mailer.release)
	select {
	case err := <-served:
		if err != nil {
			t.Fatalf("Serve() = %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Serve did not return after background mail finished")
	}
}

func TestWaitAtMost_GivesUp(t *testing.T) {
	release := make(chan struct{})
	defer close(release)

	returned := make(chan struct{})
	go func() {
		defer close(returned)
		waitAtMost(func() { <-release }, 10*time.Millisecond)
	}()
	select {
	case <-returned:
	case <-time.After(2 * time.Second):
		t.Fatal("waitAtMost did not give up")
	}
}

func TestReset_EndsAllSessions(t *testing.T) {
	handler, svc, mailer := authTestWithMailer(t)
	user := registerUser(t, svc)

	short, _, err := svc.CreateSession(user.ID, false)
	if err != nil {
		t.Fatalf("CreateSession (short): %v", err)
	}
	long, _, err := svc.CreateSession(user.ID, true)
	if err != nil {
		t.Fatalf("CreateSession (long): %v", err)
	}
	for _, value := range []string{short, long} {
		if rec := send(handler, http.MethodGet, "/api/me", "",
			&http.Cookie{Name: sessionCookieName, Value: value}); rec.Code != http.StatusOK {
			t.Fatalf("session works before reset: status = %d", rec.Code)
		}
	}

	forgot := send(handler, http.MethodPost, "/api/auth/password/forgot", emailBody(user.Email), nil)
	if forgot.Code != http.StatusAccepted {
		t.Fatalf("forgot status = %d", forgot.Code)
	}
	messages := waitForMessages(t, mailer, 1)
	if len(messages) != 1 {
		t.Fatalf("mails = %d, want 1", len(messages))
	}
	token := tokenFromMessage(t, messages[0])

	const newPassword = "a-brand-new-password"
	reset := send(handler, http.MethodPost, "/api/auth/password/reset",
		`{"token":"`+token+`","password":"`+newPassword+`"}`, nil)
	if reset.Code != http.StatusNoContent {
		t.Fatalf("reset status = %d, body %q", reset.Code, reset.Body.String())
	}
	if reset.Body.String() != "" {
		t.Fatalf("reset response body = %q, want empty", reset.Body.String())
	}

	for _, value := range []string{short, long} {
		assertError(t, send(handler, http.MethodGet, "/api/me", "",
			&http.Cookie{Name: sessionCookieName, Value: value}),
			http.StatusUnauthorized, "unauthorized")
	}
	var count int64
	if err := svc.DB.Model(&models.Session{}).Where("user_id = ?", user.ID).Count(&count).Error; err != nil {
		t.Fatalf("count sessions: %v", err)
	}
	if count != 0 {
		t.Fatalf("%d sessions left after reset", count)
	}

	if _, err := svc.Authenticate(user.Email, testPassword); !errors.Is(err, service.ErrNotAllowed) {
		t.Fatalf("old password error = %v, want ErrNotAllowed", err)
	}
	if _, err := svc.Authenticate(user.Email, newPassword); err != nil {
		t.Fatalf("new password rejected: %v", err)
	}

	// The same link cannot be used twice.
	assertError(t, send(handler, http.MethodPost, "/api/auth/password/reset",
		`{"token":"`+token+`","password":"another-password"}`, nil),
		http.StatusBadRequest, "invalid")
}

func TestReset_BannedUser(t *testing.T) {
	handler, svc, mailer := authTestWithMailer(t)
	user := registerUser(t, svc)
	testutil.Ban(t, svc.DB, user, nil)

	forgot := send(handler, http.MethodPost, "/api/auth/password/forgot", emailBody(user.Email), nil)
	if forgot.Code != http.StatusAccepted {
		t.Fatalf("forgot status = %d", forgot.Code)
	}
	messages := waitForMessages(t, mailer, 1)
	if len(messages) != 1 {
		t.Fatalf("mails = %d, want 1", len(messages))
	}
	token := tokenFromMessage(t, messages[0])

	const newPassword = "banned-reset-password"
	reset := send(handler, http.MethodPost, "/api/auth/password/reset",
		`{"token":"`+token+`","password":"`+newPassword+`"}`, nil)
	if reset.Code != http.StatusNoContent {
		t.Fatalf("reset status = %d, body %q", reset.Code, reset.Body.String())
	}
	if _, err := svc.Authenticate(user.Email, newPassword); err != nil {
		t.Fatalf("banned user could not log in with new password: %v", err)
	}

	// The ban stays active.
	name := "Should Still Be Banned"
	if _, err := svc.UpdateProfile(user.ID, &name, nil, nil); !errors.Is(err, service.ErrNotAllowed) {
		t.Fatalf("write error = %v, want ErrNotAllowed (ban still active)", err)
	}
}

func TestReset_BadToken(t *testing.T) {
	handler, svc, mailer := authTestWithMailer(t)
	user := registerUser(t, svc)

	forgot := send(handler, http.MethodPost, "/api/auth/password/forgot", emailBody(user.Email), nil)
	if forgot.Code != http.StatusAccepted {
		t.Fatalf("forgot status = %d", forgot.Code)
	}
	goodToken := tokenFromMessage(t, waitForMessages(t, mailer, 1)[0])
	verifyToken, err := svc.CreateToken(user.ID, "email_verify")
	if err != nil {
		t.Fatalf("CreateToken: %v", err)
	}
	for _, tc := range []struct {
		name     string
		token    string
		password string
	}{
		{"malformed", "not-a-token", "valid-password"},
		{"unknown", strings.Repeat("a", 64), "valid-password"},
		{"wrong purpose", verifyToken, "valid-password"},
		{"short password", goodToken, "short"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body, _ := json.Marshal(resetPasswordRequest{Token: tc.token, Password: tc.password})
			assertError(t, send(handler, http.MethodPost, "/api/auth/password/reset", string(body), nil),
				http.StatusBadRequest, "invalid")
		})
	}

	expiredToken, err := svc.CreateToken(user.ID, "password_reset")
	if err != nil {
		t.Fatalf("CreateToken: %v", err)
	}
	svc.Now = func() time.Time { return testNow.Add(2 * time.Hour) }
	body, _ := json.Marshal(resetPasswordRequest{Token: expiredToken, Password: "valid-password"})
	assertError(t, send(handler, http.MethodPost, "/api/auth/password/reset", string(body), nil),
		http.StatusBadRequest, "invalid")

	// None of the failed attempts changed the password.
	if _, err := svc.Authenticate(user.Email, testPassword); err != nil {
		t.Fatalf("password changed after bad reset attempts: %v", err)
	}
}

func TestVerify_Success(t *testing.T) {
	handler, svc, mailer := authTestWithMailer(t)
	user := testutil.User(t, svc.DB)
	user.Email = "verify-me@example.test"
	if err := svc.DB.Save(&user).Error; err != nil {
		t.Fatalf("set email: %v", err)
	}

	// Resend without login sends a link; verifying it works.
	resend := send(handler, http.MethodPost, "/api/auth/email/resend", emailBody(user.Email), nil)
	if resend.Code != http.StatusAccepted {
		t.Fatalf("resend status = %d", resend.Code)
	}
	messages := waitForMessages(t, mailer, 1)
	if len(messages) != 1 {
		t.Fatalf("mails = %d, want 1", len(messages))
	}
	token := tokenFromMessage(t, messages[0])

	verify := send(handler, http.MethodPost, "/api/auth/email/verify", `{"token":"`+token+`"}`, nil)
	if verify.Code != http.StatusNoContent {
		t.Fatalf("verify status = %d, body %q", verify.Code, verify.Body.String())
	}
	if verify.Body.String() != "" {
		t.Fatalf("verify response body = %q, want empty", verify.Body.String())
	}

	var after models.User
	if err := svc.DB.First(&after, user.ID).Error; err != nil {
		t.Fatalf("load user: %v", err)
	}
	if !after.IsVerified {
		t.Fatal("user is not verified")
	}

	// Reusing the token fails, and no verification mail is sent once verified.
	assertError(t, send(handler, http.MethodPost, "/api/auth/email/verify", `{"token":"`+token+`"}`, nil),
		http.StatusBadRequest, "invalid")
	mailer.messages = nil
	if rec := send(handler, http.MethodPost, "/api/auth/email/resend", emailBody(user.Email), nil); rec.Code != http.StatusAccepted {
		t.Fatalf("resend status = %d", rec.Code)
	}
	waitForBackground(t, handler)
	if len(mailer.all()) != 0 {
		t.Fatalf("resend sent %d mails to a verified user, want 0", len(mailer.all()))
	}
}

func TestVerify_BadToken(t *testing.T) {
	handler, svc, _ := authTestWithMailer(t)
	user := registerUser(t, svc)

	resetToken, err := svc.CreateToken(user.ID, "password_reset")
	if err != nil {
		t.Fatalf("CreateToken: %v", err)
	}

	for _, token := range []string{"not-a-token", strings.Repeat("b", 64), resetToken} {
		assertError(t, send(handler, http.MethodPost, "/api/auth/email/verify", `{"token":"`+token+`"}`, nil),
			http.StatusBadRequest, "invalid")
	}
}

func TestRegister_MailFailureStillSucceeds(t *testing.T) {
	handler, svc, mailer := authTestWithMailer(t)
	mailer.err = errors.New("mail delivery unavailable")

	body := `{"email":"sara@example.test","password":"` + testPassword + `","display_name":"Sara"}`
	rec := send(handler, http.MethodPost, "/api/auth/register", body, nil)
	if rec.Code != http.StatusCreated {
		t.Fatalf("register status = %d, body %q", rec.Code, rec.Body.String())
	}
	cookie := responseCookie(t, rec)
	if me := send(handler, http.MethodGet, "/api/me", "", cookie); me.Code != http.StatusOK {
		t.Fatalf("me status = %d", me.Code)
	}
	var user models.User
	if err := svc.DB.Where("email = ?", "sara@example.test").First(&user).Error; err != nil {
		t.Fatalf("user was not created: %v", err)
	}
	if user.IsVerified {
		t.Fatal("user should not be verified when verification mail failed")
	}
	if len(mailer.all()) != 0 {
		t.Fatalf("expected no sent verification mail, got %d", len(mailer.all()))
	}
}

func TestRecovery_LinksFromDevelopmentLogWorkAndTokensStayPrivate(t *testing.T) {
	var buf lockedBuffer
	logger := slog.New(slog.NewTextHandler(&buf, nil))
	svc := service.New(testutil.NewDB(t))
	svc.Now = func() time.Time { return testNow }
	handler := NewHandler(logger, svc, true, mail.NewLogMailer(logger), "http://localhost:3000")
	user := testutil.User(t, svc.DB)
	user.Email = "flow@example.test"
	if err := svc.DB.Save(&user).Error; err != nil {
		t.Fatalf("set email: %v", err)
	}

	// The development log contains the emailed links.
	forgot := send(handler, http.MethodPost, "/api/auth/password/forgot", emailBody(user.Email), nil)
	if forgot.Code != http.StatusAccepted {
		t.Fatalf("forgot status = %d", forgot.Code)
	}
	resetToken := waitForLogToken(t, buf.String)
	if reset := send(handler, http.MethodPost, "/api/auth/password/reset",
		`{"token":"`+resetToken+`","password":"flow-new-password"}`, nil); reset.Code != http.StatusNoContent {
		t.Fatalf("reset status = %d, body %q", reset.Code, reset.Body.String())
	}

	buf.Reset()
	resend := send(handler, http.MethodPost, "/api/auth/email/resend", emailBody(user.Email), nil)
	if resend.Code != http.StatusAccepted {
		t.Fatalf("resend status = %d", resend.Code)
	}
	verifyToken := waitForLogToken(t, buf.String)
	if verify := send(handler, http.MethodPost, "/api/auth/email/verify", `{"token":"`+verifyToken+`"}`, nil); verify.Code != http.StatusNoContent {
		t.Fatalf("verify status = %d, body %q", verify.Code, verify.Body.String())
	}

	// Tokens are in the email log only, never in API responses or request logs.
	for _, tok := range []string{resetToken, verifyToken} {
		if strings.Contains(forgot.Body.String(), tok) || strings.Contains(resend.Body.String(), tok) {
			t.Fatalf("API response leaked token %s", tok)
		}
		for _, line := range strings.Split(buf.String(), "\n") {
			if strings.Contains(line, `msg="request"`) && strings.Contains(line, tok) {
				t.Fatalf("request log leaked token %s: %s", tok, line)
			}
		}
	}
}
