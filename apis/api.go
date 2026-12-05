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

	"github.com/joansgarcia/trace/core"
)

// maxRequestBody bounds the JSON body of a request, in bytes.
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
	case errors.Is(err, core.ErrInvalidCredentials):
		writeError(w, http.StatusUnauthorized, apiError{Code: codeInvalidCredentials, Message: "the email or the password is wrong"})
	case errors.Is(err, core.ErrPasswordChangeRequired):
		writeError(w, http.StatusForbidden, apiError{Code: codePasswordChangeRequired, Message: "change the temporary password first"})
	case errors.Is(err, core.ErrAdminNotFound):
		writeError(w, http.StatusNotFound, apiError{Code: codeNotFound, Message: "the admin does not exist"})
	case errors.Is(err, core.ErrLastAdmin):
		writeError(w, http.StatusConflict, apiError{Code: codeLastAdmin, Message: "the last admin cannot be deleted"})
	case errors.Is(err, core.ErrOwnPassword):
		writeError(w, http.StatusConflict, apiError{Code: codeOwnPassword, Message: "change your own password with your current one"})
	case errors.Is(err, core.ErrProjectNotFound):
		writeError(w, http.StatusNotFound, apiError{Code: codeNotFound, Message: "the project does not exist"})
	case errors.Is(err, core.ErrKeyNotFound):
		writeError(w, http.StatusNotFound, apiError{Code: codeNotFound, Message: "the ingest key does not exist or is revoked"})
	case errors.Is(err, core.ErrIssueNotFound):
		writeError(w, http.StatusNotFound, apiError{Code: codeNotFound, Message: "the issue does not exist"})
	case errors.Is(err, core.ErrEventNotFound):
		writeError(w, http.StatusNotFound, apiError{Code: codeNotFound, Message: "the event does not exist"})
	case errors.Is(err, core.ErrInvalidStatus), errors.Is(err, core.ErrInvalidSort):
		writeError(w, http.StatusBadRequest, apiError{Code: codeInvalidRequest, Message: "the status or the sort is not valid"})
	case errors.Is(err, core.ErrInvalidBootstrapToken):
		writeError(w, http.StatusForbidden, apiError{Code: codeInvalidBootstrapToken, Message: "the installation URL is no longer valid"})
	default:
		a.Logger.Error("api request failed", "err", err)
		writeError(w, http.StatusInternalServerError, apiError{Code: codeInternal, Message: "internal error"})
	}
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

func isSameOrigin(r *http.Request) bool {
	if r.Header.Get("Sec-Fetch-Site") == "same-origin" {
		return true
	}
	origin, err := url.Parse(r.Header.Get("Origin"))
	return err == nil && origin.Host != "" && strings.EqualFold(origin.Host, r.Host)
}
