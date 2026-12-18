package commonwire

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"regexp"
	"time"
	"unicode/utf8"
)

const Version = "1.0"

type MessageKind string

const (
	MessageRequest  MessageKind = "request"
	MessageResponse MessageKind = "response"
	MessageEvent    MessageKind = "event"
)

type Subject struct {
	Type string `json:"type"`
	ID   string `json:"id"`
}
type Correlation struct {
	CorrelationID string `json:"correlation_id,omitempty"`
	CausationID   string `json:"causation_id,omitempty"`
	ParentID      string `json:"parent_id,omitempty"`
}
type IntegrityRecord struct {
	IntegrityVersion string `json:"integrity_version"`
	Algorithm        string `json:"algorithm"`
	Encoding         string `json:"encoding"`
	Value            string `json:"value"`
	Canonicalization string `json:"canonicalization"`
	HashScope        string `json:"hash_scope"`
}

type CommonError struct {
	Code       string          `json:"code"`
	Category   string          `json:"category"`
	Message    string          `json:"message"`
	Retryable  bool            `json:"retryable"`
	RetryAfter *uint64         `json:"retry_after,omitempty"`
	Details    json.RawMessage `json:"details,omitempty"`
}

// Envelope carries Common Wire fields. Profile payloads remain opaque JSON.
type Envelope struct {
	WireVersion        string                     `json:"wire_version"`
	MessageKind        MessageKind                `json:"message_kind"`
	MessageID          string                     `json:"message_id"`
	ProtocolID         string                     `json:"protocol_id"`
	ProtocolVersion    string                     `json:"protocol_version"`
	SchemaVersion      string                     `json:"schema_version"`
	MessageType        string                     `json:"message_type"`
	CreatedAt          string                     `json:"created_at"`
	Sender             *Subject                   `json:"sender,omitempty"`
	Recipient          *Subject                   `json:"recipient,omitempty"`
	Correlation        *Correlation               `json:"correlation,omitempty"`
	IdempotencyKey     string                     `json:"idempotency_key,omitempty"`
	Extensions         map[string]json.RawMessage `json:"extensions,omitempty"`
	CriticalExtensions []string                   `json:"critical_extensions,omitempty"`
	Payload            json.RawMessage            `json:"payload,omitempty"`
	Result             json.RawMessage            `json:"result,omitempty"`
	Error              *CommonError               `json:"error,omitempty"`
}

var (
	ErrTrailingJSON   = errors.New("commonwire: multiple JSON values are not allowed")
	semverPattern     = regexp.MustCompile(`^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)(-((0|[1-9][0-9]*|[0-9A-Za-z-]*[A-Za-z-][0-9A-Za-z-]*)(\.(0|[1-9][0-9]*|[0-9A-Za-z-]*[A-Za-z-][0-9A-Za-z-]*))*))?(\+[0-9A-Za-z-]+(\.[0-9A-Za-z-]+)*)?$`)
	identifierPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._~:-]{0,511}$`)
	protocolIDPattern = regexp.MustCompile(`^[a-z][a-z0-9.-]{0,127}$`)
	uriSchemePattern  = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9+.-]*:`)
	timestampPattern  = regexp.MustCompile(`^(000[1-9]|00[1-9][0-9]|0[1-9][0-9]{2}|[1-9][0-9]{3})-(0[1-9]|1[0-2])-(0[1-9]|[12][0-9]|3[01])T([01][0-9]|2[0-3]):[0-5][0-9]:[0-5][0-9](\.[0-9]{1,9})?Z$`)
)

// DecodeObject decodes one JSON object, preserving the distinction between absent
// fields and JSON null where RawMessage fields are used. Duplicate object keys
// and multiple top-level values are rejected before unmarshalling.
func DecodeObject(data []byte) (*Envelope, error) {
	envelope, fields, err := decodeEnvelopeObject(data)
	if err != nil {
		return nil, err
	}
	allowed := map[string]struct{}{"wire_version": {}, "message_kind": {}, "message_id": {}, "protocol_id": {}, "protocol_version": {}, "schema_version": {}, "message_type": {}, "created_at": {}, "sender": {}, "recipient": {}, "correlation": {}, "idempotency_key": {}, "extensions": {}, "critical_extensions": {}, "payload": {}, "result": {}, "error": {}}
	for name := range fields {
		if _, ok := allowed[name]; !ok {
			return nil, fmt.Errorf("commonwire: unknown envelope field %q", name)
		}
	}
	return envelope, nil
}

// Decode is an alias for DecodeObject.
func Decode(data []byte) (*Envelope, error) { return DecodeObject(data) }

// DecodeProfileObject decodes a Common Wire object while allowing additional
// top-level fields for a caller-selected Profile schema to validate. Unknown
// fields are not retained on Envelope; callers must preserve the original bytes
// when forwarding profile-specific data.
func DecodeProfileObject(data []byte) (*Envelope, error) {
	envelope, _, err := decodeEnvelopeObject(data)
	return envelope, err
}

func decodeEnvelopeObject(data []byte) (*Envelope, map[string]json.RawMessage, error) {
	if !utf8.Valid(data) {
		return nil, nil, errors.New("commonwire: JSON input must be valid UTF-8")
	}
	if err := rejectDuplicateKeys(data); err != nil {
		return nil, nil, err
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return nil, nil, fmt.Errorf("commonwire: expected JSON object: %w", err)
	}
	if fields == nil {
		return nil, nil, errors.New("commonwire: envelope root must be an object")
	}
	var envelope Envelope
	if err := json.Unmarshal(data, &envelope); err != nil {
		return nil, nil, err
	}
	return &envelope, fields, nil
}

// ValidateSemantics applies Common Wire rules independent of profile schemas.
func (e *Envelope) ValidateSemantics() error {
	if e == nil {
		return errors.New("commonwire: nil envelope")
	}
	if e.WireVersion != Version {
		return fmt.Errorf("commonwire: unsupported wire_version %q", e.WireVersion)
	}
	if e.MessageKind != MessageRequest && e.MessageKind != MessageResponse && e.MessageKind != MessageEvent {
		return fmt.Errorf("commonwire: unsupported message_kind %q", e.MessageKind)
	}
	if !identifierPattern.MatchString(e.MessageID) {
		return errors.New("commonwire: invalid message_id")
	}
	if !protocolIDPattern.MatchString(e.ProtocolID) {
		return errors.New("commonwire: invalid protocol_id")
	}
	if !semverPattern.MatchString(e.ProtocolVersion) || !semverPattern.MatchString(e.SchemaVersion) {
		return errors.New("commonwire: invalid protocol_version or schema_version")
	}
	if e.MessageType == "" {
		return errors.New("commonwire: message_type is required")
	}
	if err := validateTimestamp(e.CreatedAt); err != nil {
		return fmt.Errorf("commonwire: invalid created_at: %w", err)
	}
	if e.Correlation != nil && e.Correlation.CorrelationID == "" && e.Correlation.CausationID == "" && e.Correlation.ParentID == "" {
		return errors.New("commonwire: empty correlation object")
	}
	if e.MessageKind == MessageResponse {
		if e.Correlation == nil || e.Correlation.CausationID == "" {
			return errors.New("commonwire: response requires correlation.causation_id")
		}
		resultPresent, errorPresent := hasJSONValue(e.Result), e.Error != nil
		if resultPresent == errorPresent {
			return errors.New("commonwire: response requires exactly one of result or error")
		}
	}
	if e.MessageKind == MessageRequest || e.MessageKind == MessageEvent {
		if !hasJSONValue(e.Payload) {
			return fmt.Errorf("commonwire: %s requires payload", e.MessageKind)
		}
	}
	if e.MessageKind == MessageEvent && e.IdempotencyKey != "" {
		return errors.New("commonwire: event MUST NOT contain idempotency_key")
	}
	if e.CriticalExtensions != nil {
		if e.Extensions == nil {
			return errors.New("commonwire: critical_extensions requires extensions")
		}
		seen := make(map[string]struct{}, len(e.CriticalExtensions))
		for _, uri := range e.CriticalExtensions {
			if err := ValidateAbsoluteURI(uri); err != nil {
				return fmt.Errorf("commonwire: invalid absolute extension URI %q", uri)
			}
			if _, ok := seen[uri]; ok {
				return fmt.Errorf("commonwire: duplicate critical extension %q", uri)
			}
			seen[uri] = struct{}{}
		}
	}
	return nil
}

// ValidateSemanticFields validates reusable Common Wire field rules that are
// independent of the envelope message kind and profile payload.
func ValidateSemanticFields(protocolVersion, schemaVersion, timestamp string) error {
	if !semverPattern.MatchString(protocolVersion) || !semverPattern.MatchString(schemaVersion) {
		return errors.New("commonwire: invalid protocol_version or schema_version")
	}
	return validateTimestamp(timestamp)
}

// ValidateAbsoluteURI checks absolute URI syntax without fetching or normalizing it.
func ValidateAbsoluteURI(value string) error {
	if !uriSchemePattern.MatchString(value) {
		return errors.New("commonwire: URI must be absolute")
	}
	parsed, err := url.Parse(value)
	if err != nil || parsed.Scheme == "" || parsed.String() != value {
		return errors.New("commonwire: invalid absolute URI")
	}
	return nil
}

func hasJSONValue(raw json.RawMessage) bool {
	raw = bytes.TrimSpace(raw)
	return len(raw) > 0 && !bytes.Equal(raw, []byte("null"))
}

func validateTimestamp(value string) error {
	if !timestampPattern.MatchString(value) {
		return errors.New("timestamp must use UTC Z suffix")
	}
	if len(value) >= 20 && value[19] == '.' {
		fraction := value[20 : len(value)-1]
		if len(fraction) < 1 || len(fraction) > 9 {
			return errors.New("fractional seconds must contain 1 to 9 digits")
		}
	}
	_, err := time.Parse(time.RFC3339Nano, value)
	return err
}

func rejectDuplicateKeys(data []byte) error {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	if err := consumeValue(decoder); err != nil {
		return err
	}
	if _, err := decoder.Token(); !errors.Is(err, io.EOF) {
		if err == nil {
			return ErrTrailingJSON
		}
		return err
	}
	return nil
}

func consumeValue(decoder *json.Decoder) error {
	token, err := decoder.Token()
	if err != nil {
		return err
	}
	delim, ok := token.(json.Delim)
	if !ok {
		return nil
	}
	switch delim {
	case '{':
		seen := map[string]struct{}{}
		for decoder.More() {
			keyToken, err := decoder.Token()
			if err != nil {
				return err
			}
			key, ok := keyToken.(string)
			if !ok {
				return errors.New("commonwire: object key is not string")
			}
			if _, exists := seen[key]; exists {
				return fmt.Errorf("commonwire: duplicate JSON object key %q", key)
			}
			seen[key] = struct{}{}
			if err := consumeValue(decoder); err != nil {
				return err
			}
		}
		_, err = decoder.Token()
		return err
	case '[':
		for decoder.More() {
			if err := consumeValue(decoder); err != nil {
				return err
			}
		}
		_, err = decoder.Token()
		return err
	default:
		return fmt.Errorf("commonwire: unexpected JSON delimiter %q", delim)
	}
}

// ValidateCriticalExtensions rejects listed extensions unavailable to this receiver.
func (e *Envelope) ValidateCriticalExtensions(supported map[string]struct{}) error {
	if e == nil {
		return errors.New("commonwire: nil envelope")
	}
	for _, uri := range e.CriticalExtensions {
		if _, ok := supported[uri]; !ok {
			return fmt.Errorf("commonwire: unsupported critical extension %q", uri)
		}
	}
	return nil
}

// Validate checks the Common Wire v1.0 SHA-256 integrity-record constraints.
func (r IntegrityRecord) Validate() error {
	if r.IntegrityVersion != Version {
		return fmt.Errorf("commonwire: unsupported integrity_version %q", r.IntegrityVersion)
	}
	if r.Algorithm != "SHA-256" || r.Encoding != "base64url-nopad" {
		return errors.New("commonwire: unsupported integrity algorithm or encoding")
	}
	if r.Canonicalization != "RFC8785" && r.Canonicalization != "RAW" {
		return errors.New("commonwire: unsupported canonicalization")
	}
	if r.HashScope == "" {
		return errors.New("commonwire: hash_scope is required")
	}
	decoded, err := base64.RawURLEncoding.DecodeString(r.Value)
	if err != nil || len(decoded) != 32 {
		return errors.New("commonwire: SHA-256 digest must decode to 32 bytes")
	}
	return nil
}
