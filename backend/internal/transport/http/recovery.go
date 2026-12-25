package httpapi

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"runtime/debug"

	"github.com/pouyatavakoli/safe-step/backend/internal/mail"
	"github.com/pouyatavakoli/safe-step/backend/internal/service"
)

type emailRequest struct {
	Email string `json:"email"`
}

type resetPasswordRequest struct {
	Token    string `json:"token"`
	Password string `json:"password"`
}

type verifyEmailRequest struct {
	Token string `json:"token"`
}

// goBackground runs recovery work after the response was sent. WithoutCancel
// keeps the work alive when the request ends, a recovered panic cannot crash
// the server, and wait keeps the database open until every job has finished.
func (a *authAPI) goBackground(fn func()) {
	a.background.Add(1)
	go func() {
		defer a.background.Done()
		defer func() {
			if value := recover(); value != nil {
				a.logger.Error("recovery panic", "value", fmt.Sprint(value), "stack", string(debug.Stack()))
			}
		}()
		fn()
	}()
}

func (a *authAPI) wait() {
	a.background.Wait()
}

// forgotPassword answers 202 whether or not the account exists, so it never
// reveals who has an account. The lookup and mail happen in the background so
// response time does not depend on whether the address is registered.
func (a *authAPI) forgotPassword(w http.ResponseWriter, r *http.Request) {
	var req emailRequest
	if err := readJSON(w, r, &req); err != nil {
		a.writeError(w, err)
		return
	}

	ctx := context.WithoutCancel(r.Context())
	a.goBackground(func() { a.sendResetLink(ctx, req.Email) })
	w.WriteHeader(http.StatusAccepted)
}

// resendVerification also answers 202 for unknown, invalid and already
// verified addresses, and needs no login.
func (a *authAPI) resendVerification(w http.ResponseWriter, r *http.Request) {
	var req emailRequest
	if err := readJSON(w, r, &req); err != nil {
		a.writeError(w, err)
		return
	}

	ctx := context.WithoutCancel(r.Context())
	a.goBackground(func() { a.sendVerificationLink(ctx, req.Email) })
	w.WriteHeader(http.StatusAccepted)
}

func (a *authAPI) sendResetLink(ctx context.Context, email string) {
	user, err := a.service.UserByEmail(email)
	if err != nil {
		if !errors.Is(err, service.ErrNotFound) && !errors.Is(err, service.ErrInvalid) {
			a.logger.Error("password reset lookup", "error", err)
		}
		return
	}

	token, err := a.service.CreateToken(user.ID, "password_reset")
	if err != nil {
		a.logger.Error("create password reset token", "error", err)
		return
	}
	if err := a.send(ctx, mail.ResetPassword(a.appURL, user.Email, token)); err != nil {
		a.logger.Error("send password reset mail", "error", err)
	}
}

func (a *authAPI) sendVerificationLink(ctx context.Context, email string) {
	user, err := a.service.UserByEmail(email)
	if err != nil {
		if !errors.Is(err, service.ErrNotFound) && !errors.Is(err, service.ErrInvalid) {
			a.logger.Error("email verification lookup", "error", err)
		}
		return
	}
	if user.IsVerified {
		return
	}

	a.sendVerifyEmail(ctx, user.ID, user.Email)
}

// sendVerifyEmail creates a verification token and mails its link. It logs any
// failure without the token or message so callers can still complete.
func (a *authAPI) sendVerifyEmail(ctx context.Context, userID uint, email string) {
	token, err := a.service.CreateToken(userID, "email_verify")
	if err != nil {
		a.logger.Error("create email verify token", "error", err)
		return
	}
	if err := a.send(ctx, mail.VerifyEmail(a.appURL, email, token)); err != nil {
		a.logger.Error("send email verify mail", "error", err)
	}
}

func (a *authAPI) send(ctx context.Context, message mail.Message) error {
	if a.mailer == nil {
		return errors.New("mailer not configured")
	}
	return a.mailer.Send(ctx, message)
}

func (a *authAPI) resetPassword(w http.ResponseWriter, r *http.Request) {
	var req resetPasswordRequest
	if err := readJSON(w, r, &req); err != nil {
		a.writeError(w, err)
		return
	}

	// ResetPassword returns ErrInvalid for a bad token or password, which
	// writeError maps to 400. It also deletes all of the user's sessions.
	if err := a.service.ResetPassword(req.Token, req.Password); err != nil {
		a.writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (a *authAPI) verifyEmail(w http.ResponseWriter, r *http.Request) {
	var req verifyEmailRequest
	if err := readJSON(w, r, &req); err != nil {
		a.writeError(w, err)
		return
	}

	if err := a.service.VerifyEmail(req.Token); err != nil {
		a.writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
