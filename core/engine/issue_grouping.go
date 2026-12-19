package engine

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"regexp"
	"strconv"
	"strings"
)

const GroupingVersion = 1

const minHash = 8

var placeholders = []struct {
	pattern     *regexp.Regexp
	placeholder string
}{
	{regexp.MustCompile(`[A-Za-z][A-Za-z0-9+.-]*://\S+`), "<url>"},
	{regexp.MustCompile(`[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}`), "<email>"},
	{regexp.MustCompile(`(?i)\b[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}\b`), "<uuid>"},
	{regexp.MustCompile(`(?i)\b0x[0-9a-f]+\b`), "<hex>"},
}

var (
	quotedPattern  = regexp.MustCompile("(^|[^A-Za-z0-9])(\"[^\"]*\"|'[^']*'|`[^`]*`)")
	longHexPattern = regexp.MustCompile(`(?i)\b[0-9a-f]{8,}\b`)
	numberPattern  = regexp.MustCompile(`\b\d+(?:\.\d+)?\b`)
	hashPattern    = regexp.MustCompile(`^[A-Za-z0-9_]+$`)
	hexPattern     = regexp.MustCompile(`^[0-9a-fA-F]+$`)
)

type GroupKey struct {
	Version    int
	Hash       string
	Components []string
}

func ComputeGroupKey(e RawEvent) GroupKey {
	var components []string
	switch {
	case len(e.GroupKey) > 0:
		for _, part := range e.GroupKey {
			components = append(components, "custom: "+part)
		}
	case hasFrames(e, true):
		components = frameComponents(e, true)
	case hasFrames(e, false):
		components = frameComponents(e, false)
	default:
		for _, exception := range e.Exceptions {
			components = append(components, "type: "+exception.Type, "message: "+normalizeMessage(exception.Message))
		}
	}

	encoded, _ := json.Marshal(append([]string{"v" + strconv.Itoa(GroupingVersion)}, components...))
	sum := sha256.Sum256(encoded)
	return GroupKey{Version: GroupingVersion, Hash: hex.EncodeToString(sum[:]), Components: components}
}

func NormalizeFilename(filename string) string {
	filename = strings.ReplaceAll(filename, `\`, "/")
	if _, rest, ok := strings.Cut(filename, "://"); ok {
		filename = ""
		if slash := strings.IndexByte(rest, '/'); slash >= 0 {
			filename = rest[slash:]
		}
	}
	if end := strings.IndexAny(filename, "?#"); end >= 0 {
		filename = filename[:end]
	}

	var segments []string
	for _, segment := range strings.Split(filename, "/") {
		if segment != "" {
			segments = append(segments, replaceHashes(segment))
		}
	}
	if len(segments) > 2 {
		segments = segments[len(segments)-2:]
	}
	return strings.Join(segments, "/")
}

func hasFrames(e RawEvent, inApp bool) bool {
	for _, exception := range e.Exceptions {
		for _, frame := range exception.Frames {
			if frame.Filename != "" && (!inApp || frame.IsInApp()) {
				return true
			}
		}
	}
	return false
}

func frameComponents(e RawEvent, inApp bool) []string {
	var components []string
	for _, exception := range e.Exceptions {
		components = append(components, "type: "+exception.Type)
		previous := ""
		for _, frame := range exception.Frames {
			if frame.Filename == "" || (inApp && !frame.IsInApp()) {
				continue
			}
			component := "frame: " + NormalizeFilename(frame.Filename)
			if function := frame.Function; function != "" && function != "<anonymous>" {
				component = "frame: " + function + " @ " + NormalizeFilename(frame.Filename)
			}
			if component != previous {
				components = append(components, component)
			}
			previous = component
		}
	}
	return components
}

func normalizeMessage(message string) string {
	for _, p := range placeholders {
		message = p.pattern.ReplaceAllString(message, p.placeholder)
	}
	message = quotedPattern.ReplaceAllString(message, "${1}<str>")
	message = longHexPattern.ReplaceAllStringFunc(message, func(s string) string {
		if strings.ContainsAny(s, "0123456789") {
			return "<hex>"
		}
		return s
	})
	return numberPattern.ReplaceAllString(message, "<num>")
}

func replaceHashes(segment string) string {
	tokens := strings.FieldsFunc(segment, func(r rune) bool { return r == '.' || r == '-' })
	for _, token := range tokens {
		if len(token) >= minHash && hashPattern.MatchString(token) && (strings.ContainsAny(token, "0123456789") || hexPattern.MatchString(token)) {
			segment = strings.Replace(segment, token, "<hash>", 1)
		}
	}
	return segment
}
