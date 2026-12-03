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

	"github.com/joansgarcia/trace/core"
)

// maxRequestBody bounds the JSON body of a request, in bytes.
const maxRequestBody = 64 << 10

// The error codes of the API of the UI. They are stable and never
// translated: the UI translates them.
const (
	codeInvalidBootstrapToken = "invalid_bootstrap_token"
	codeInvalidCredentials    = "invalid_credentials"
	codeUnauthenticated       = "unauthenticated"
	codeCSRFRejected          = "csrf_rejected"
	codeInvalidRequest        = "invalid_request"
	codeNotFound              = "not_found"
	codeValidationFailed      = "validation_failed"
	codeTooManyAttempts       = "too_many_attempts"
	codeInternal              = "internal_error"
)

// API is the REST API the web UI calls, same-origin and authenticated by
// the session cookie. Its routes live in one api_<subdomain>.go file each.
type API struct {
	logger   *slog.Logger
	proxies  []netip.Prefix
	version  string
	data     *core.DB
	admins   *core.Admins
	projects *core.Projects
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

// NewAPI returns the API of the UI, reporting version. Requests from proxies
// resolve their scheme, which decides whether the session cookie is Secure,
// through the forwarding headers.
func NewAPI(logger *slog.Logger, proxies []netip.Prefix, version string, data *core.DB, admins *core.Admins, projects *core.Projects) *API {
	return &API{logger: logger, proxies: proxies, version: version, data: data, admins: admins, projects: projects}
}

// register adds the routes of every subdomain to mux, all behind
// rejectCrossSite, so no route can miss the CSRF check.
func (a *API) register(mux *http.ServeMux) {
	routes := map[string]http.Handler{}
	a.bindAuth(routes)
	a.bindIssues(routes)
	a.bindProjects(routes)
	a.bindVersion(routes)
	for pattern, handler := range routes {
		mux.Handle(pattern, rejectCrossSite(handler))
	}
}

// authenticate serves next only for a request with a session, and puts its
// Admin in the context.
func (a *API) authenticate(next http.HandlerFunc) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie(sessionCookie)
		if err != nil {
			writeUnauthenticated(w)
			return
		}
		admin, ok, err := a.admins.ResolveSession(r.Context(), cookie.Value)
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

// fail writes the error response of err, a known error of core or an
// internal one.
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
	case errors.Is(err, core.ErrProjectNotFound):
		writeError(w, http.StatusNotFound, apiError{Code: codeNotFound, Message: "the project does not exist"})
	case errors.Is(err, core.ErrKeyNotFound):
		writeError(w, http.StatusNotFound, apiError{Code: codeNotFound, Message: "the ingest key does not exist or is revoked"})
	case errors.Is(err, core.ErrInvalidBootstrapToken):
		writeError(w, http.StatusForbidden, apiError{Code: codeInvalidBootstrapToken, Message: "the installation URL is no longer valid"})
	default:
		a.logger.Error("api request failed", "err", err)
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

// contextAdmin returns the Admin that authenticate put in the context of r.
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
