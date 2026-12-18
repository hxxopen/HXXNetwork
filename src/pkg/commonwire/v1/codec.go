package commonwire

import (
	"encoding/json"
	"errors"
)

var ErrNilEnvelope = errors.New("commonwire: nil envelope")

// ValidateMessage performs decoding, Common Wire semantic validation and
// caller-provided offline Draft 2020-12 structural validation.
func ValidateMessage(data []byte, validator SchemaValidator, schemaID string) (*Envelope, error) {
	envelope, err := DecodeProfileObject(data)
	if err != nil {
		return nil, err
	}
	if err := envelope.ValidateSemantics(); err != nil {
		return nil, err
	}
	if err := ValidateStructure(validator, schemaID, data); err != nil {
		return nil, err
	}
	return envelope, nil
}

// Marshal serializes an envelope but does not canonicalize it for JCS hashing.
func Marshal(envelope *Envelope) ([]byte, error) {
	if envelope == nil {
		return nil, ErrNilEnvelope
	}
	return json.Marshal(envelope)
}
