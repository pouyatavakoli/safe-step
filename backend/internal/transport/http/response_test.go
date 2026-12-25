package httpapi

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/pouyatavakoli/safe-step/backend/internal/service"
)

func testAPI(logs io.Writer) *api {
	return &api{logger: slog.New(slog.NewTextHandler(logs, nil))}
}

// assertError checks the status and the one error shape.
func assertError(t *testing.T, rec *httptest.ResponseRecorder, status int, code string) {
	t.Helper()

	if rec.Code != status {
		t.Fatalf("status = %d, want %d (body %q)", rec.Code, status, rec.Body.String())
	}
	if got := rec.Header().Get("Content-Type"); got != "application/json; charset=utf-8" {
		t.Fatalf("Content-Type = %q", got)
	}
	var body errorBody
	decoder := json.NewDecoder(bytes.NewReader(rec.Body.Bytes()))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&body); err != nil {
		t.Fatalf("decode error body %q: %v", rec.Body.String(), err)
	}
	if body.Error.Code != code || body.Error.Message == "" {
		t.Fatalf("error = %+v, want code %q and a message", body.Error, code)
	}
}

func TestErrorMapping(t *testing.T) {
	for _, tc := range []struct {
		name   string
		err    error
		status int
		code   string
	}{
		{"invalid", service.ErrInvalid, http.StatusBadRequest, "invalid"},
		{"not allowed", service.ErrNotAllowed, http.StatusForbidden, "not_allowed"},
		{"not found", service.ErrNotFound, http.StatusNotFound, "not_found"},
		{"conflict", service.ErrConflict, http.StatusConflict, "conflict"},
		{"wrapped", fmt.Errorf("save: %w", service.ErrConflict), http.StatusConflict, "conflict"},
		{"other", errors.New("boom"), http.StatusInternalServerError, "internal"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			testAPI(io.Discard).writeError(rec, tc.err)
			assertError(t, rec, tc.status, tc.code)
		})
	}
}

func TestInternalError_NotExposed(t *testing.T) {
	const secret = "relation users does not exist"

	for _, tc := range []struct {
		name   string
		err    error
		logged bool
	}{
		{"internal", errors.New(secret), true},
		{"wrapped shared error", fmt.Errorf("%w: %s", service.ErrInvalid, secret), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var logs bytes.Buffer
			rec := httptest.NewRecorder()

			testAPI(&logs).writeError(rec, tc.err)

			if strings.Contains(rec.Body.String(), secret) {
				t.Fatalf("response exposes error text: %q", rec.Body.String())
			}
			if got := strings.Contains(logs.String(), secret); got != tc.logged {
				t.Fatalf("logged = %v, want %v (logs %q)", got, tc.logged, logs.String())
			}
		})
	}
}

func TestBody_TooLargeOrUnknownField(t *testing.T) {
	// padded returns a valid body of exactly size bytes.
	padded := func(size int) string {
		return `{"name":"` + strings.Repeat("a", size-len(`{"name":""}`)) + `"}`
	}

	for _, tc := range []struct {
		name  string
		body  string
		valid bool
	}{
		{"valid", `{"name":"a"}`, true},
		{"exactly 1 MB", padded(maxBodyBytes), true},
		{"over 1 MB", padded(maxBodyBytes + 1), false},
		{"trailing space over 1 MB", `{"name":"a"}` + strings.Repeat(" ", maxBodyBytes), false},
		{"unknown field", `{"name":"a","is_owner":true}`, false},
		{"two values", `{"name":"a"}{"name":"b"}`, false},
		{"malformed", `{"name":`, false},
		{"empty", ``, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var dst struct {
				Name string `json:"name"`
			}
			req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(tc.body))

			err := readJSON(httptest.NewRecorder(), req, &dst)

			if tc.valid && err != nil {
				t.Fatalf("readJSON() = %v, want nil", err)
			}
			if !tc.valid && !errors.Is(err, service.ErrInvalid) {
				t.Fatalf("readJSON() = %v, want ErrInvalid", err)
			}
		})
	}
}
