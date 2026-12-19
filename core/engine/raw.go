package engine

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

const (
	MaxEvents                  = 100
	maxEventSize               = 128 << 10
	maxExceptions              = 5
	maxFrames                  = 100
	maxExceptionMessageLength  = 8192
	maxTags                    = 50
	maxTagValueLength          = 200
	maxUserIDLength            = 200
	maxExtraSize               = 16 << 10
	maxBreadcrumbs             = 100
	maxBreadcrumbMessageLength = 1024
	maxGroupKeyParts           = 10
	maxGroupKeyPartLength      = 200
)

const DefaultEnvironment = "production"

const (
	msgInvalidBody        = "body must be a JSON object with an events array"
	msgBatchSize          = "events must hold between 1 and %d Events"
	msgInvalidEvents      = "the batch has invalid Events"
	msgLargeEvents        = "the batch has Events over %d bytes"
	msgLargeEvent         = "the Event holds more than %d bytes"
	msgNotObject          = "each Event must be a JSON object"
	msgWrongType          = "%s has the wrong type"
	msgInvalidID          = "event_id must be a UUID"
	msgMissingTime        = "timestamp is required"
	msgInvalidTime        = "timestamp must be an RFC 3339 date in UTC with milliseconds"
	msgMissingPlatform    = "platform is required"
	msgMissingSDK         = "sdk.name and sdk.version are required"
	msgExceptionCount     = "exceptions must hold between 1 and %d exceptions"
	msgMissingType        = "exceptions[%d].type is required"
	msgLongMessage        = "exceptions[%d].message holds more than %d characters"
	msgFrameCount         = "exceptions[%d].frames holds more than %d frames"
	msgNegativePosition   = "exceptions[%d].frames[%d] has a negative lineno or colno"
	msgInvalidLevel       = "level must be fatal, error or warning"
	msgInvalidMechanism   = "mechanism must be onerror, unhandledrejection, uncaughtException or manual"
	msgTagCount           = "tags holds more than %d tags"
	msgLongTag            = "tags.%s holds more than %d characters"
	msgUserID             = "user.id must hold between 1 and %d characters"
	msgExtraNotObject     = "extra must be a JSON object"
	msgLargeExtra         = "extra holds more than %d bytes"
	msgBreadcrumbCount    = "breadcrumbs holds more than %d Breadcrumbs"
	msgBreadcrumbTime     = "breadcrumbs[%d].timestamp must be an RFC 3339 date in UTC with milliseconds"
	msgBreadcrumbType     = "breadcrumbs[%d].type is required"
	msgBreadcrumbMessage  = "breadcrumbs[%d].message holds more than %d characters"
	msgBreadcrumbData     = "breadcrumbs[%d].data must be a JSON object"
	msgGroupKeyCount      = "group_key must hold between 1 and %d strings"
	msgGroupKeyPartLength = "group_key[%d] must hold between 1 and %d characters"
)

const (
	LevelFatal   Level = "fatal"
	LevelError   Level = "error"
	LevelWarning Level = "warning"
)

const (
	MechanismOnError            Mechanism = "onerror"
	MechanismUnhandledRejection Mechanism = "unhandledrejection"
	MechanismUncaughtException  Mechanism = "uncaughtException"
	MechanismManual             Mechanism = "manual"
)

var (
	knownLevels     = []Level{LevelFatal, LevelError, LevelWarning}
	knownMechanisms = []Mechanism{MechanismOnError, MechanismUnhandledRejection, MechanismUncaughtException, MechanismManual}
)

var (
	uuidPattern      = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)
	timestampPattern = regexp.MustCompile(`^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}\.[0-9]{3,9}(Z|\+00:00)$`)
)

var jsonNames sync.Map

type Timestamp string

type Level string

type Mechanism string

type RawEvent struct {
	EventID     string            `json:"event_id"`
	Timestamp   Timestamp         `json:"timestamp"`
	Platform    string            `json:"platform"`
	SDK         SDK               `json:"sdk"`
	Level       Level             `json:"level"`
	Handled     *bool             `json:"handled,omitempty"`
	Mechanism   Mechanism         `json:"mechanism,omitempty"`
	Exceptions  []Exception       `json:"exceptions"`
	Environment string            `json:"environment"`
	Release     string            `json:"release,omitempty"`
	Tags        map[string]string `json:"tags,omitempty"`
	Contexts    *Contexts         `json:"contexts,omitempty"`
	Request     *Request          `json:"request,omitempty"`
	User        *User             `json:"user,omitempty"`
	Extra       json.RawMessage   `json:"extra,omitempty"`
	Breadcrumbs []Breadcrumb      `json:"breadcrumbs,omitempty"`
	GroupKey    []string          `json:"group_key,omitempty"`
}

type Contexts struct {
	Runtime map[string]string `json:"runtime,omitempty"`
	OS      map[string]string `json:"os,omitempty"`
	Browser map[string]string `json:"browser,omitempty"`
}

type Request struct {
	URL    string `json:"url,omitempty"`
	Method string `json:"method,omitempty"`
}

type SDK struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

type User struct {
	ID string `json:"id"`
}

type Exception struct {
	Type     string  `json:"type"`
	Message  string  `json:"message"`
	Frames   []Frame `json:"frames"`
	RawStack string  `json:"raw_stack,omitempty"`
}

type Frame struct {
	Function string `json:"function"`
	Filename string `json:"filename"`
	Lineno   int    `json:"lineno,omitempty"`
	Colno    int    `json:"colno,omitempty"`
	InApp    *bool  `json:"in_app,omitempty"`
}

type Breadcrumb struct {
	Timestamp Timestamp       `json:"timestamp"`
	Type      string          `json:"type"`
	Message   string          `json:"message,omitempty"`
	Data      json.RawMessage `json:"data,omitempty"`
}

type BatchError struct {
	Message  string
	Details  []Detail
	TooLarge bool
}

type Detail struct {
	Index   int    `json:"index"`
	Message string `json:"message"`
}

type batch struct {
	Events []json.RawMessage `json:"events"`
}

func DecodeBatch(body []byte) ([]RawEvent, error) {
	var b batch
	if err := decodeCaseSensitive(body, &b); err != nil {
		return nil, &BatchError{Message: msgInvalidBody}
	}
	if len(b.Events) == 0 || len(b.Events) > MaxEvents {
		return nil, &BatchError{Message: fmt.Sprintf(msgBatchSize, MaxEvents)}
	}

	var large []Detail
	for i, raw := range b.Events {
		if len(raw) > maxEventSize {
			large = append(large, Detail{Index: i, Message: fmt.Sprintf(msgLargeEvent, maxEventSize)})
		}
	}
	if large != nil {
		return nil, &BatchError{Message: fmt.Sprintf(msgLargeEvents, maxEventSize), Details: large, TooLarge: true}
	}

	events := make([]RawEvent, len(b.Events))
	var details []Detail
	for i, raw := range b.Events {
		event, err := decodeEvent(raw)
		if err != nil {
			details = append(details, Detail{Index: i, Message: err.Error()})
			continue
		}
		events[i] = event
	}
	if details != nil {
		return nil, &BatchError{Message: msgInvalidEvents, Details: details}
	}
	return events, nil
}

// UnmarshalJSON decodes an Event, ignoring the keys that only match a field
// when case is ignored. Every type of an Event has such a method, since
// encoding/json alone would read "Level" as "level".
func (e *RawEvent) UnmarshalJSON(data []byte) error {
	type plain RawEvent
	return decodeCaseSensitive(data, (*plain)(e))
}

func (l *Level) UnmarshalJSON(data []byte) error {
	return decodeNonEmpty(data, (*string)(l), msgInvalidLevel)
}

func (m *Mechanism) UnmarshalJSON(data []byte) error {
	return decodeNonEmpty(data, (*string)(m), msgInvalidMechanism)
}

func (s *SDK) UnmarshalJSON(data []byte) error {
	type plain SDK
	return decodeCaseSensitive(data, (*plain)(s))
}

func (c *Contexts) UnmarshalJSON(data []byte) error {
	type plain Contexts
	return decodeCaseSensitive(data, (*plain)(c))
}

func (r *Request) UnmarshalJSON(data []byte) error {
	type plain Request
	return decodeCaseSensitive(data, (*plain)(r))
}

func (u *User) UnmarshalJSON(data []byte) error {
	type plain User
	return decodeCaseSensitive(data, (*plain)(u))
}

func (e *Exception) UnmarshalJSON(data []byte) error {
	type plain Exception
	return decodeCaseSensitive(data, (*plain)(e))
}

func (f *Frame) UnmarshalJSON(data []byte) error {
	type plain Frame
	return decodeCaseSensitive(data, (*plain)(f))
}

func (f Frame) IsInApp() bool {
	return f.InApp != nil && *f.InApp
}

func (b *Breadcrumb) UnmarshalJSON(data []byte) error {
	type plain Breadcrumb
	return decodeCaseSensitive(data, (*plain)(b))
}

func (e *BatchError) Error() string {
	return e.Message
}

func decodeEvent(raw json.RawMessage) (RawEvent, error) {
	if !bytes.HasPrefix(bytes.TrimSpace(raw), []byte("{")) {
		return RawEvent{}, errors.New(msgNotObject)
	}
	var event RawEvent
	if err := json.Unmarshal(raw, &event); err != nil {
		var typeErr *json.UnmarshalTypeError
		if errors.As(err, &typeErr) {
			return RawEvent{}, fmt.Errorf(msgWrongType, typeErr.Field)
		}
		return RawEvent{}, err
	}
	event.EventID = strings.ToLower(event.EventID)
	if event.Level == "" {
		event.Level = LevelError
	}
	if event.Environment == "" {
		event.Environment = DefaultEnvironment
	}

	switch {
	case !uuidPattern.MatchString(event.EventID):
		return RawEvent{}, errors.New(msgInvalidID)
	case event.Timestamp == "":
		return RawEvent{}, errors.New(msgMissingTime)
	case !isTimestamp(event.Timestamp):
		return RawEvent{}, errors.New(msgInvalidTime)
	case event.Platform == "":
		return RawEvent{}, errors.New(msgMissingPlatform)
	case event.SDK.Name == "" || event.SDK.Version == "":
		return RawEvent{}, errors.New(msgMissingSDK)
	case len(event.Exceptions) == 0 || len(event.Exceptions) > maxExceptions:
		return RawEvent{}, fmt.Errorf(msgExceptionCount, maxExceptions)
	case !slices.Contains(knownLevels, event.Level):
		return RawEvent{}, errors.New(msgInvalidLevel)
	case event.Mechanism != "" && !slices.Contains(knownMechanisms, event.Mechanism):
		return RawEvent{}, errors.New(msgInvalidMechanism)
	}
	for i, exception := range event.Exceptions {
		if err := checkException(i, exception); err != nil {
			return RawEvent{}, err
		}
	}
	if err := checkTags(event.Tags); err != nil {
		return RawEvent{}, err
	}
	if err := checkUser(event.User); err != nil {
		return RawEvent{}, err
	}
	extra, err := checkExtra(event.Extra)
	if err != nil {
		return RawEvent{}, err
	}
	event.Extra = extra
	if err := checkBreadcrumbs(event.Breadcrumbs); err != nil {
		return RawEvent{}, err
	}
	if err := checkGroupKey(event.GroupKey); err != nil {
		return RawEvent{}, err
	}
	return event, nil
}

func checkException(i int, exception Exception) error {
	switch {
	case exception.Type == "":
		return fmt.Errorf(msgMissingType, i)
	case utf8.RuneCountInString(exception.Message) > maxExceptionMessageLength:
		return fmt.Errorf(msgLongMessage, i, maxExceptionMessageLength)
	case len(exception.Frames) > maxFrames:
		return fmt.Errorf(msgFrameCount, i, maxFrames)
	}
	for j, frame := range exception.Frames {
		if frame.Lineno < 0 || frame.Colno < 0 {
			return fmt.Errorf(msgNegativePosition, i, j)
		}
	}
	return nil
}

func checkTags(tags map[string]string) error {
	if len(tags) > maxTags {
		return fmt.Errorf(msgTagCount, maxTags)
	}
	for name, value := range tags {
		if utf8.RuneCountInString(value) > maxTagValueLength {
			return fmt.Errorf(msgLongTag, name, maxTagValueLength)
		}
	}
	return nil
}

func checkUser(user *User) error {
	if user == nil {
		return nil
	}
	if n := utf8.RuneCountInString(user.ID); n == 0 || n > maxUserIDLength {
		return fmt.Errorf(msgUserID, maxUserIDLength)
	}
	return nil
}

func checkExtra(extra json.RawMessage) (json.RawMessage, error) {
	compact, err := compactObject(extra)
	switch {
	case err != nil:
		return nil, errors.New(msgExtraNotObject)
	case len(compact) > maxExtraSize:
		return nil, fmt.Errorf(msgLargeExtra, maxExtraSize)
	}
	return compact, nil
}

func checkBreadcrumbs(breadcrumbs []Breadcrumb) error {
	if len(breadcrumbs) > maxBreadcrumbs {
		return fmt.Errorf(msgBreadcrumbCount, maxBreadcrumbs)
	}
	for i := range breadcrumbs {
		breadcrumb := &breadcrumbs[i]
		switch {
		case !isTimestamp(breadcrumb.Timestamp):
			return fmt.Errorf(msgBreadcrumbTime, i)
		case breadcrumb.Type == "":
			return fmt.Errorf(msgBreadcrumbType, i)
		case utf8.RuneCountInString(breadcrumb.Message) > maxBreadcrumbMessageLength:
			return fmt.Errorf(msgBreadcrumbMessage, i, maxBreadcrumbMessageLength)
		}
		data, err := compactObject(breadcrumb.Data)
		if err != nil {
			return fmt.Errorf(msgBreadcrumbData, i)
		}
		breadcrumb.Data = data
	}
	return nil
}

func checkGroupKey(key []string) error {
	if key == nil {
		return nil
	}
	if len(key) == 0 || len(key) > maxGroupKeyParts {
		return fmt.Errorf(msgGroupKeyCount, maxGroupKeyParts)
	}
	for i, part := range key {
		if n := utf8.RuneCountInString(part); n == 0 || n > maxGroupKeyPartLength {
			return fmt.Errorf(msgGroupKeyPartLength, i, maxGroupKeyPartLength)
		}
	}
	return nil
}

func isTimestamp(t Timestamp) bool {
	if !timestampPattern.MatchString(string(t)) {
		return false
	}
	_, err := time.Parse(time.RFC3339Nano, string(t))
	return err == nil
}

func compactObject(raw json.RawMessage) (json.RawMessage, error) {
	if len(raw) == 0 || string(raw) == "null" {
		return nil, nil
	}
	if !bytes.HasPrefix(raw, []byte("{")) {
		return nil, errors.New("not a JSON object")
	}
	var compact bytes.Buffer
	if err := json.Compact(&compact, raw); err != nil {
		return nil, err
	}
	return compact.Bytes(), nil
}

func decodeCaseSensitive(data []byte, v any) error {
	var object map[string]json.RawMessage
	if err := json.Unmarshal(data, &object); err != nil {
		return err
	}
	names := listJSONNames(reflect.TypeOf(v).Elem())
	maps.DeleteFunc(object, func(key string, _ json.RawMessage) bool { return !names[key] })
	exact, err := json.Marshal(object)
	if err != nil {
		return err
	}
	return json.Unmarshal(exact, v)
}

func listJSONNames(t reflect.Type) map[string]bool {
	if names, ok := jsonNames.Load(t); ok {
		return names.(map[string]bool)
	}
	names := make(map[string]bool, t.NumField())
	for i := range t.NumField() {
		name, _, _ := strings.Cut(t.Field(i).Tag.Get("json"), ",")
		if name != "" && name != "-" {
			names[name] = true
		}
	}
	jsonNames.Store(t, names)
	return names
}

func decodeNonEmpty(data []byte, s *string, message string) error {
	if string(data) == "null" {
		return nil
	}
	var value string
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	if value == "" {
		return errors.New(message)
	}
	*s = value
	return nil
}
