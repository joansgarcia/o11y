package apis

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/netip"
	"net/url"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/joansgarcia/o11y/core"
)

const maxRequestBody = 64 << 10

const (
	codeInvalidBootstrapToken  = "invalid_bootstrap_token"
	codeInvalidCredentials     = "invalid_credentials"
	codeUnauthenticated        = "unauthenticated"
	codeCSRFRejected           = "csrf_rejected"
	codeInvalidRequest         = "invalid_request"
	codeNotFound               = "not_found"
	codeValidationFailed       = "validation_failed"
	codeTooManyAttempts        = "too_many_attempts"
	codeRealtimeOverloaded     = "realtime_overloaded"
	codeInternal               = "internal_error"
	codePasswordChangeRequired = "password_change_required"
	codeLastAdmin              = "last_admin"
	codeOwnPassword            = "own_password"
)

var knownErrors = []struct {
	err     error
	status  int
	code    string
	message string
}{
	{core.ErrInvalidCredentials, http.StatusUnauthorized, codeInvalidCredentials, "the email or the password is wrong"},
	{core.ErrPasswordChangeRequired, http.StatusForbidden, codePasswordChangeRequired, "change the temporary password first"},
	{core.ErrAdminNotFound, http.StatusNotFound, codeNotFound, "the admin does not exist"},
	{core.ErrLastAdmin, http.StatusConflict, codeLastAdmin, "the last admin cannot be deleted"},
	{core.ErrOwnPassword, http.StatusConflict, codeOwnPassword, "change your own password with your current one"},
	{core.ErrProjectNotFound, http.StatusNotFound, codeNotFound, "the project does not exist"},
	{core.ErrKeyNotFound, http.StatusNotFound, codeNotFound, "the ingest key does not exist or is revoked"},
	{core.ErrIssueNotFound, http.StatusNotFound, codeNotFound, "the issue does not exist"},
	{core.ErrEventNotFound, http.StatusNotFound, codeNotFound, "the event does not exist"},
	{core.ErrInvalidStatus, http.StatusBadRequest, codeInvalidRequest, "the status is not valid"},
	{core.ErrInvalidSort, http.StatusBadRequest, codeInvalidRequest, "the sort is not valid"},
	{core.ErrInvalidLimit, http.StatusBadRequest, codeInvalidRequest, "the limit is not valid"},
	{core.ErrInvalidCursor, http.StatusBadRequest, codeInvalidRequest, "the cursor is not valid"},
	{core.ErrInvalidBootstrapToken, http.StatusForbidden, codeInvalidBootstrapToken, "the installation URL is no longer valid"},
}

// API is the REST API the web UI calls, same-origin and authenticated by
// the session cookie. Its routes live in one api_<subdomain>.go file each.
type API struct {
	APIConfig
	streams atomic.Int64
}

type APIConfig struct {
	Logger            *slog.Logger
	Proxies           []netip.Prefix
	Version           string
	Data              *core.DB
	Admins            *core.Admins
	Projects          *core.Projects
	Hub               *core.Hub
	SSEMaxConnections int
	Now               func() time.Time
}

type adminKey struct{}

type apiError struct {
	Code    string        `json:"code"`
	Message string        `json:"message"`
	Details []fieldDetail `json:"details"`
}

type fieldDetail struct {
	Field string `json:"field"`
	Code  string `json:"code"`
}

func NewAPI(config APIConfig) *API {
	return &API{APIConfig: config}
}

func (a *API) register(mux *http.ServeMux) {
	routes := map[string]http.Handler{}
	a.bindAdmins(routes)
	a.bindAuth(routes)
	a.bindIssues(routes)
	a.bindProjects(routes)
	a.bindRealtime(routes)
	a.bindVersion(routes)
	for pattern, handler := range routes {
		mux.Handle(pattern, rejectCrossSite(handler))
	}
}

func (a *API) authenticate(next http.HandlerFunc) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie(sessionCookie)
		if err != nil {
			writeUnauthenticated(w)
			return
		}
		admin, ok, err := a.Admins.ResolveSession(r.Context(), cookie.Value)
		if err != nil {
			a.fail(w, err)
			return
		}
		if !ok {
			writeUnauthenticated(w)
			return
		}
		next(w, r.WithContext(context.WithValue(r.Context(), adminKey{}, admin)))
	})
}

func (a *API) fail(w http.ResponseWriter, err error) {
	var invalid *core.ValidationError
	var limited *core.LimitError
	switch {
	case errors.As(err, &invalid):
		details := make([]fieldDetail, len(invalid.Fields))
		for i, f := range invalid.Fields {
			details[i] = fieldDetail(f)
		}
		writeError(w, http.StatusBadRequest, apiError{Code: codeValidationFailed, Message: "some fields are invalid", Details: details})
	case errors.As(err, &limited):
		w.Header().Set("Retry-After", strconv.Itoa(limited.RetryAfter()))
		writeError(w, http.StatusTooManyRequests, apiError{Code: codeTooManyAttempts, Message: "too many sign-in attempts"})
	default:
		for _, known := range knownErrors {
			if errors.Is(err, known.err) {
				writeError(w, known.status, apiError{Code: known.code, Message: known.message})
				return
			}
		}
		a.Logger.Error("api request failed", "err", err)
		writeError(w, http.StatusInternalServerError, apiError{Code: codeInternal, Message: "internal error"})
	}
}

// respondJSON receives body already built, even when err is set, so building
// it from the zero values of a failed call must be safe.
func (a *API) respondJSON(w http.ResponseWriter, err error, status int, body any) {
	if err != nil {
		a.fail(w, err)
		return
	}
	writeJSON(w, status, body)
}

func (a *API) respondStatus(w http.ResponseWriter, err error, status int) {
	if err != nil {
		a.fail(w, err)
		return
	}
	w.WriteHeader(status)
}

// rejectCrossSite answers 403 csrf_rejected to a request that may change
// state unless the browser marks it same-origin or its Origin is this host.
// SameSite=Lax already keeps the session cookie off a cross-site POST; this
// also covers sibling subdomains, which count as the same site.
func rejectCrossSite(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet || r.Method == http.MethodHead || isSameOrigin(r) {
			next.ServeHTTP(w, r)
			return
		}
		writeError(w, http.StatusForbidden, apiError{Code: codeCSRFRejected, Message: "cross-site requests are not allowed"})
	})
}

func contextAdmin(r *http.Request) core.Admin {
	return r.Context().Value(adminKey{}).(core.Admin)
}

func decode(w http.ResponseWriter, r *http.Request, v any) bool {
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxRequestBody)).Decode(v); err != nil {
		writeError(w, http.StatusBadRequest, apiError{Code: codeInvalidRequest, Message: "the body is not valid JSON"})
		return false
	}
	return true
}

func writeUnauthenticated(w http.ResponseWriter) {
	writeError(w, http.StatusUnauthorized, apiError{Code: codeUnauthenticated, Message: "sign in first"})
}

func writeError(w http.ResponseWriter, status int, e apiError) {
	if e.Details == nil {
		e.Details = []fieldDetail{}
	}
	writeJSON(w, status, map[string]apiError{"error": e})
}

func mapItems[T, U any](values []T, toItem func(T) U) []U {
	items := make([]U, len(values))
	for i, value := range values {
		items[i] = toItem(value)
	}
	return items
}

func isSameOrigin(r *http.Request) bool {
	if r.Header.Get("Sec-Fetch-Site") == "same-origin" {
		return true
	}
	origin, err := url.Parse(r.Header.Get("Origin"))
	return err == nil && origin.Host != "" && strings.EqualFold(origin.Host, r.Host)
}
