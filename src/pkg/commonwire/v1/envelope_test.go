package commonwire

import (
	"errors"
	"testing"
)

const validRequest = `{"wire_version":"1.0","message_kind":"request","message_id":"msg_001","protocol_id":"hxx.task","protocol_version":"1.0.0","schema_version":"1.0.0","message_type":"task.submit","created_at":"2026-12-15T12:00:00Z","sender":{"type":"agent","id":"agent_alice"},"payload":{"task":"demo"}}`

func TestDecodeAndValidateRequest(t *testing.T) {
	message, err := Decode([]byte(validRequest))
	if err != nil {
		t.Fatal(err)
	}
	if err := message.ValidateSemantics(); err != nil {
		t.Fatal(err)
	}
}

func TestDecodeRejectsDuplicateKeys(t *testing.T) {
	for _, input := range []string{
		`{"wire_version":"1.0","wire_version":"1.0"}`,
		`{"payload":{"a":1,"\u0061":2}}`,
	} {
		if _, err := Decode([]byte(input)); err == nil {
			t.Fatalf("expected duplicate key rejection: %s", input)
		}
	}
}

func TestDecodeRejectsInvalidUTF8(t *testing.T) {
	input := append([]byte(`{"x":"`), 0xff)
	input = append(input, []byte(`"}`)...)
	if _, err := Decode([]byte(input)); err == nil {
		t.Fatal("expected invalid UTF-8 rejection")
	}
}

func TestStrictAndProfileDecodeUnknownFields(t *testing.T) {
	input := []byte(`{"wire_version":"1.0","message_kind":"request","message_id":"msg_1","protocol_id":"hxx.test","protocol_version":"1.0.0","schema_version":"1.0.0","message_type":"test.message","created_at":"2026-12-15T12:00:00Z","payload":{},"profile_data":{"x":1}}`)
	if _, err := Decode([]byte(input)); err == nil {
		t.Fatal("strict decoder must reject unknown envelope fields")
	}
	if _, err := DecodeProfileObject(input); err != nil {
		t.Fatalf("profile decoder should defer unknown fields to profile schema: %v", err)
	}
}

func TestResponseIdempotencyKeyIsNotRejectedByCommonSemantics(t *testing.T) {
	input := `{"wire_version":"1.0","message_kind":"response","message_id":"msg_2","protocol_id":"hxx.test","protocol_version":"1.0.0","schema_version":"1.0.0","message_type":"test.response","created_at":"2026-12-15T12:00:00Z","correlation":{"causation_id":"msg_1"},"result":{},"idempotency_key":"idem"}`
	env, err := Decode([]byte(input))
	if err != nil {
		t.Fatal(err)
	}
	if err := env.ValidateSemantics(); err != nil {
		t.Fatalf("common semantics imposed an unconfirmed restriction: %v", err)
	}
}

func TestDecodeRejectsMultipleValues(t *testing.T) {
	if _, err := Decode([]byte(validRequest + ` {}`)); !errors.Is(err, ErrTrailingJSON) {
		t.Fatalf("expected trailing JSON error, got %v", err)
	}
}

func TestResponseRequiresCausationAndSingleOutcome(t *testing.T) {
	input := `{"wire_version":"1.0","message_kind":"response","message_id":"msg_002","protocol_id":"hxx.task","protocol_version":"1.0.0","schema_version":"1.0.0","message_type":"task.submit.result","created_at":"2026-12-15T12:00:00Z","correlation":{"causation_id":"msg_001"},"result":{}}`
	message, err := Decode([]byte(input))
	if err != nil {
		t.Fatal(err)
	}
	if err := message.ValidateSemantics(); err != nil {
		t.Fatal(err)
	}
	message.Error = &CommonError{Code: "e", Category: "domain", Message: "failure"}
	if err := message.ValidateSemantics(); err == nil {
		t.Fatal("expected mutual exclusion error")
	}
}

func TestCriticalExtensionMustBePresent(t *testing.T) {
	input := `{"wire_version":"1.0","message_kind":"request","message_id":"msg_001","protocol_id":"hxx.task","protocol_version":"1.0.0","schema_version":"1.0.0","message_type":"task.submit","created_at":"2026-12-15T12:00:00Z","payload":{},"extensions":{},"critical_extensions":["https://example.test/ext"]}`
	message, err := Decode([]byte(input))
	if err != nil {
		t.Fatal(err)
	}
	if err := message.ValidateSemantics(); err != nil {
		t.Fatal(err)
	}
}

func TestAbsoluteURIRejectsMalformedPercentEscape(t *testing.T) {
	if err := ValidateAbsoluteURI("https://example.test/%zz"); err == nil {
		t.Fatal("expected malformed URI rejection")
	}
	if err := ValidateAbsoluteURI("urn:example:extension"); err != nil {
		t.Fatalf("valid absolute URI rejected: %v", err)
	}
}

func TestSchemaRegistryIsLocalAndComplete(t *testing.T) {
	registry, err := SchemaRegistry()
	if err != nil {
		t.Fatal(err)
	}
	if len(registry) != 14 {
		t.Fatalf("expected 14 schemas, got %d", len(registry))
	}
}
