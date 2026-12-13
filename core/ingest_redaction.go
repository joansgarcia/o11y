package core

import (
	"bytes"
	"encoding/json"
	"maps"
	"net/url"
	"regexp"
	"slices"
	"strings"
)

const RedactionMarker = "[redacted]"

// DefaultRedactionTerms are the key terms every Project redacts. A key is
// sensitive when, lowercased and without - or _, it holds one of them.
var DefaultRedactionTerms = []string{
	"password", "passwd", "pwd", "secret", "token", "apikey", "auth",
	"authorization", "cookie", "session", "csrf", "xsrf", "credential",
	"privatekey", "card", "cvv", "ssn",
}

var (
	jwtPattern      = regexp.MustCompile(`\beyJ[A-Za-z0-9_-]+\.[A-Za-z0-9_-]+\.[A-Za-z0-9_-]*`)
	bearerPattern   = regexp.MustCompile(`(?i)\b(bearer)\s+[A-Za-z0-9\-._~+/]+=*`)
	userinfoPattern = regexp.MustCompile(`\b([A-Za-z][A-Za-z0-9+.-]*://)[^\s/?#@:]+:[^\s/?#@]*@`)
	// relativeUserinfoPattern matches a URL without a scheme, which
	// userinfoPattern does not.
	relativeUserinfoPattern = regexp.MustCompile(`^//[^\s/?#@:]+:[^\s/?#@]*@`)
	// cardPattern finds runs of 13 to 19 digits, optionally grouped by
	// spaces or dashes; isCard then checks their Luhn digit.
	cardPattern = regexp.MustCompile(`\b\d(?:[ -]?\d){12,18}\b`)
	urlPattern  = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9+.-]*://`)
	// encodedParamsPattern finds an encoded ? or #, which starts the
	// parameters of a URL encoded inside another.
	encodedParamsPattern = regexp.MustCompile(`(?i)%3F|%23`)
)

type redactionRules struct {
	terms []string
}

func Redact(e RawEvent, terms []string) RawEvent {
	r := newRedactionRules(terms)

	e.Exceptions = slices.Clone(e.Exceptions)
	for i := range e.Exceptions {
		exception := &e.Exceptions[i]
		exception.Message = redactText(exception.Message)
		exception.RawStack = redactText(exception.RawStack)
	}
	e.Tags = r.redactMap(e.Tags)
	if e.Contexts != nil {
		contexts := *e.Contexts
		contexts.Runtime = r.redactMap(contexts.Runtime)
		contexts.OS = r.redactMap(contexts.OS)
		contexts.Browser = r.redactMap(contexts.Browser)
		e.Contexts = &contexts
	}
	if e.Request != nil {
		request := *e.Request
		request.URL = r.redactURL(request.URL)
		e.Request = &request
	}
	e.Extra = r.redactObject(e.Extra, r.redactString)
	e.Breadcrumbs = slices.Clone(e.Breadcrumbs)
	for i := range e.Breadcrumbs {
		breadcrumb := &e.Breadcrumbs[i]
		breadcrumb.Message = redactText(breadcrumb.Message)
		breadcrumb.Data = r.redactObject(breadcrumb.Data, r.redactDataString)
	}
	return e
}

func newRedactionRules(terms []string) redactionRules {
	all := make([]string, 0, len(DefaultRedactionTerms)+len(terms))
	for _, term := range slices.Concat(DefaultRedactionTerms, terms) {
		if term := normalizeKey(term); term != "" {
			all = append(all, term)
		}
	}
	return redactionRules{terms: all}
}

func (r redactionRules) isSensitive(key string) bool {
	key = normalizeKey(key)
	for _, term := range r.terms {
		if strings.Contains(key, term) {
			return true
		}
	}
	return false
}

func (r redactionRules) redactMap(m map[string]string) map[string]string {
	if m == nil {
		return nil
	}
	m = maps.Clone(m)
	for key := range m {
		if r.isSensitive(key) {
			m[key] = RedactionMarker
		}
	}
	return m
}

func (r redactionRules) redactObject(raw json.RawMessage, text func(string) string) json.RawMessage {
	if len(raw) == 0 {
		return raw
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	var value any
	if err := decoder.Decode(&value); err != nil {
		// Validation compacted raw as a JSON object, so this never happens;
		// redact it whole rather than store it unredacted.
		return json.RawMessage(`{}`)
	}

	var b bytes.Buffer
	encoder := json.NewEncoder(&b)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(r.redactValue(value, text)); err != nil {
		return json.RawMessage(`{}`)
	}
	return bytes.TrimSuffix(b.Bytes(), []byte("\n"))
}

func (r redactionRules) redactValue(value any, text func(string) string) any {
	switch v := value.(type) {
	case map[string]any:
		for key, child := range v {
			if r.isSensitive(key) {
				v[key] = RedactionMarker
				continue
			}
			v[key] = r.redactValue(child, text)
		}
	case []any:
		for i, child := range v {
			v[i] = r.redactValue(child, text)
		}
	case string:
		return text(v)
	}
	return value
}

func (r redactionRules) redactString(s string) string {
	if urlPattern.MatchString(s) {
		return r.redactURL(s)
	}
	return redactText(s)
}

// redactDataString redacts a string of Breadcrumb data, which only URLs
// have rules for.
func (r redactionRules) redactDataString(s string) string {
	if urlPattern.MatchString(s) {
		return r.redactURL(s)
	}
	return s
}

func (r redactionRules) redactURL(u string) string {
	u = redactText(u)
	u = relativeUserinfoPattern.ReplaceAllLiteralString(u, "//"+RedactionMarker+"@")
	return redactParams(u, func(param string) string {
		return r.redactEncodedURL(r.redactParam(param))
	})
}

func (r redactionRules) redactParam(param string) string {
	start := 0
	for {
		name, _, hasValue := strings.Cut(param[start:], "=")
		if !hasValue {
			return param
		}
		equals := start + len(name)
		name = name[strings.LastIndexByte(name, '?')+1:]
		if r.isSensitive(decodeQuery(name)) {
			return param[:equals+1] + RedactionMarker
		}
		nested := strings.IndexByte(param[equals:], '?')
		if nested < 0 {
			return param
		}
		start = equals + nested + 1
	}
}

func (r redactionRules) redactEncodedURL(param string) string {
	if !encodedParamsPattern.MatchString(param) {
		return param
	}
	start := strings.IndexByte(param, '=') + 1
	value := decodeQuery(param[start:])
	redacted := redactParams(value, r.redactParam)
	if redacted == value {
		return param
	}
	return param[:start] + url.QueryEscape(redacted)
}

func redactParams(u string, redact func(string) string) string {
	start := strings.IndexAny(u, "?#")
	if start < 0 {
		return u
	}

	var b strings.Builder
	b.WriteString(u[:start])
	rest := u[start:]
	for {
		end := strings.IndexAny(rest, "&#")
		if end < 0 {
			b.WriteString(redact(rest))
			return b.String()
		}
		b.WriteString(redact(rest[:end]))
		b.WriteByte(rest[end])
		rest = rest[end+1:]
	}
}

func decodeQuery(s string) string {
	decoded, err := url.QueryUnescape(s)
	if err != nil {
		return s
	}
	return decoded
}

func redactText(s string) string {
	if s == "" {
		return s
	}
	s = jwtPattern.ReplaceAllString(s, RedactionMarker)
	s = bearerPattern.ReplaceAllString(s, "${1} "+RedactionMarker)
	s = userinfoPattern.ReplaceAllString(s, "${1}"+RedactionMarker+"@")
	return cardPattern.ReplaceAllStringFunc(s, func(digits string) string {
		if isCard(digits) {
			return RedactionMarker
		}
		return digits
	})
}

func isCard(s string) bool {
	digits := strings.NewReplacer(" ", "", "-", "").Replace(s)
	if len(digits) < 13 || len(digits) > 19 {
		return false
	}
	sum := 0
	for i := range len(digits) {
		d := int(digits[len(digits)-1-i] - '0')
		if i%2 == 1 {
			d *= 2
			if d > 9 {
				d -= 9
			}
		}
		sum += d
	}
	return sum%10 == 0
}

func normalizeKey(s string) string {
	return strings.NewReplacer("-", "", "_", "").Replace(strings.ToLower(s))
}
