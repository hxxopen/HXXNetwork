package commonwire

import (
	"encoding/base64"
	"testing"
)

func TestIntegrityRecordRequires32ByteDigest(t *testing.T) {
	digest := base64.RawURLEncoding.EncodeToString(make([]byte, 32))
	valid := IntegrityRecord{IntegrityVersion: "1.0", Algorithm: "SHA-256", Encoding: "base64url-nopad", Value: digest, Canonicalization: "RFC8785", HashScope: "domain-object"}
	if err := valid.Validate(); err != nil {
		t.Fatal(err)
	}
	valid.Value = base64.RawURLEncoding.EncodeToString(make([]byte, 31))
	if err := valid.Validate(); err == nil {
		t.Fatal("expected invalid digest length")
	}
}

func TestCriticalExtensionSupportIsRuntimeCheck(t *testing.T) {
	message := &Envelope{CriticalExtensions: []string{"https://example.test/ext"}}
	if err := message.ValidateCriticalExtensions(nil); err == nil {
		t.Fatal("expected unsupported critical extension")
	}
	if err := message.ValidateCriticalExtensions(map[string]struct{}{"https://example.test/ext": {}}); err != nil {
		t.Fatal(err)
	}
}
