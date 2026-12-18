# HXX Network Common Wire v1.0
## Protocol Specification and Engineering Baseline

**Status:** Draft for implementation / release candidate  
**Specification version:** 1.0  
**Wire version:** `1.0`  
**Schema dialect:** JSON Schema Draft 2020-12  
**Canonical JSON:** RFC 8785 (JCS)  
**Encoding:** UTF-8  
**Decision baseline:** HN-01.17-001 through HN-01.17-079

---

## 1. Purpose and scope

HXX Network Common Wire defines the shared message-envelope and common data conventions used across HXX Network protocols. It provides interoperable foundations without defining application-specific business semantics.

Common Wire standardizes:

- message envelope structure and message kinds;
- identifiers, timestamps, subject references and object references;
- common error, pagination, idempotency and correlation conventions;
- extension identification and critical-extension handling;
- version fields and compatibility boundaries;
- integrity and signature responsibilities;
- schema validation and conformance levels.

Common Wire does **not** define domain workflows, authorization policy, transport framing, application state machines, or the business meaning of protocol payloads.

## 2. Architectural model

The wire architecture has three distinct layers:

1. **Common Wire** — shared envelope, common types and interoperability rules.
2. **Protocol Profile** — protocol-specific message types, payload schemas, semantic rules and compatibility policy.
3. **Transport Binding** — mapping to HTTP, HTTP/2, HTTP/3, QUIC, local IPC or other transports.

Transport-specific values such as HTTP status codes, QUIC stream identifiers and connection metadata MUST NOT be inserted into the Common Wire envelope unless a separately defined protocol profile explicitly models them as domain data.

Protocol payloads and domain-object metadata remain separate. A message envelope describes message delivery and protocol context; domain metadata describes the referenced business object.

## 3. Normative language

The key words **MUST**, **MUST NOT**, **REQUIRED**, **SHOULD**, **SHOULD NOT** and **MAY** are to be interpreted as normative requirements.

## 4. Encoding and JSON rules

A V1 Common Wire message is represented as a JSON object encoded as UTF-8.

- JSON schemas use Draft 2020-12.
- JSON used for JCS hashing or signing MUST be canonicalized according to RFC 8785.
- JCS output is encoded as UTF-8 before cryptographic processing.
- Binary objects are hashed as their original byte sequence, not as a JSON representation.
- Implementations MUST reject malformed JSON and values that violate the applicable profile schema.
- Implementations MUST NOT assume that JSON Schema `format` annotations are automatically asserted. Validators MUST enable assertion for formats relied upon by the profile, and MUST additionally perform semantic checks where specified below.

## 5. Identifiers

An identifier is an opaque string. Common Wire defines its representation constraints, not a universal generation algorithm.

Unless a profile narrows the syntax, an identifier:

- MUST contain 1 to 512 characters;
- MUST begin with an ASCII letter or digit;
- MAY contain ASCII letters, digits, `.`, `_`, `~`, `:`, and `-` thereafter;
- MUST NOT be reassigned within its defined uniqueness scope.

The relevant protocol or object domain defines identifier generation and uniqueness scope. Common Wire does not mandate UUIDv7 or any other single generation algorithm.

## 6. Timestamps

Timestamps use the RFC 3339 UTC form with uppercase `T` and `Z`.

- The year range is `0001` through `9999`.
- The timezone MUST be UTC and represented by `Z`.
- Fractional seconds MAY contain 1 through 9 decimal digits.
- Leap seconds are not permitted in V1.
- A timestamp is not, by itself, proof of global ordering, causality or trusted time.

Structural validation checks lexical form. Semantic validation MUST check that the date exists in the Gregorian calendar (for example, `2026-02-30T12:00:00Z` is invalid).

## 7. Subject references

A subject reference identifies a participant without imposing a particular identity system:

```json
{
  "type": "agent",
  "id": "agent_alice"
}
```

`type` is a profile-governed subject category token. `id` follows the identifier rules. Profiles MAY define additional subject categories and MAY require or prohibit sender and recipient fields for particular message types.

## 8. Object references

An object reference identifies a domain object and optionally pins a version or integrity value:

```json
{
  "object_type": "document",
  "object_id": "doc_123",
  "object_version": 7,
  "object_hash": {
    "algorithm": "SHA-256",
    "encoding": "base64url-nopad",
    "value": "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA",
    "canonicalization": "RFC8785",
    "hash_scope": "domain-object"
  }
}
```

The common fields are `object_type`, `object_id`, `object_version` and `object_hash`.

Reference forms include:

- **Identity Reference** — identifies the logical object.
- **Version Reference** — identifies a particular object version.
- **Integrity-Pinned Reference** — additionally binds the reference to a content digest.

If `object_hash` is present, `object_version` MUST also be present. Reference resolution and access authorization are separate operations: a valid reference does not grant permission to read or modify the referenced object.

## 9. Integrity model

Integrity mechanisms have distinct responsibilities:

- **Hash** — detects content changes relative to a digest.
- **Signature** — authenticates a signed representation under a key and verification policy.
- **Proof** — establishes a claim under a defined proof system.
- **Checkpoint** — records a state or history boundary.
- **Chain** — links records or events according to a separately defined protocol.

V1 uses SHA-256 as the default hash algorithm. Digest values use Base64URL encoding without padding. A SHA-256 digest therefore has 43 Base64URL characters and decodes to exactly 32 bytes.

JSON hash input uses JCS canonicalization followed by UTF-8 encoding. Binary hash input uses raw bytes. Integrity records MUST identify the hash scope. The exact domain-separation framing and digest preimage construction are defined by the applicable integrity or protocol profile; implementations MUST NOT infer a universal framing from the `hash_scope` label alone.

An integrity record identifies at least the algorithm, encoding, digest value, canonicalization and hash scope. Historical integrity records MUST be verified using the algorithm and rules under which they were created. Implementations MUST NOT silently recompute and overwrite historical proof material using a newer algorithm.

## 10. Envelope model

Common Wire defines three message kinds:

- `request`
- `response`
- `event`

The common envelope fields are:

| Field | Requirement | Meaning |
|---|---|---|
| `wire_version` | Required | Common Wire version; V1 is `1.0` |
| `message_kind` | Required | `request`, `response` or `event` |
| `message_id` | Required | Unique message identifier |
| `protocol_id` | Required | Stable protocol identifier, e.g. `hxx.task` |
| `protocol_version` | Required | Protocol SemVer |
| `schema_version` | Required | Schema SemVer |
| `message_type` | Required | Profile-registered message type |
| `created_at` | Required | UTC timestamp |
| `sender` | Profile-defined | Subject reference of sender |
| `recipient` | Profile-defined | Subject reference of recipient |
| `correlation` | Optional | Correlation context |
| `idempotency_key` | Request only | Request deduplication key |
| `extensions` | Optional | URI-keyed extension values |
| `critical_extensions` | Optional | Critical extension URI list |
| `payload` | Request/Event required | Profile-defined request or event payload |

Common Wire does not enumerate `protocol_id` or `message_type`; those are registered and constrained by protocol profiles.

### 10.1 Request

A request MUST contain `payload`. It MAY contain `idempotency_key`. Sender and recipient requirements are defined by the applicable profile.

### 10.2 Response

A response MUST correlate to the request it answers. `correlation.causation_id` is REQUIRED and identifies the triggering message.

A response MUST contain exactly one of:

- `result`, constrained by the protocol profile; or
- `error`, using the Common Wire error model.

It MUST NOT contain both and MUST NOT contain neither.

### 10.3 Event

An event MUST contain `payload`. It MAY be broadcast and therefore does not universally require `recipient`. An event MUST NOT contain `idempotency_key`.

### 10.4 Illustrative request

```json
{
  "wire_version": "1.0",
  "message_kind": "request",
  "message_id": "msg_01",
  "protocol_id": "hxx.task",
  "protocol_version": "1.0.0",
  "schema_version": "1.0.0",
  "message_type": "task.submit",
  "created_at": "2026-12-15T12:00:00Z",
  "sender": {"type": "agent", "id": "agent_alice"},
  "payload": {"task": "example"}
}
```

This example is illustrative; the payload shown is not a normative task schema.

## 11. Correlation

The correlation object may contain:

- `correlation_id` — groups messages within a logical interaction;
- `causation_id` — identifies the message that directly caused this message;
- `parent_id` — identifies a parent interaction or message according to the profile.

At least one of these fields MUST be present when a correlation object is present. Cross-protocol propagation is subject to privacy and security policy.

## 12. Error model

A common error object contains:

| Field | Requirement | Meaning |
|---|---|---|
| `code` | Required | Stable machine-readable code |
| `category` | Required | `transport`, `protocol`, `security` or `domain` |
| `message` | Required | Human-readable explanation |
| `retryable` | Required | Whether retry may be appropriate |
| `retry_after` | Optional | Non-negative retry delay in seconds |
| `details` | Optional | Profile-defined structured details |

Error codes are namespaced by their owning protocol. A receiver MUST NOT infer that an error is retryable solely from its category. `retry_after` is guidance, not a guarantee that a retry will succeed.

## 13. Pagination

Common Wire supports cursor-based pagination. A cursor is opaque and MUST be bound by the service to the relevant query context. A cursor is not an authorization credential.

Profiles define default and maximum page limits and the consistency/snapshot semantics. Where snapshot-consistent pagination is supported, the profile defines how `snapshot_id` is created, retained and validated.

## 14. Idempotency

An idempotency key is used to recognize retries of a request within a defined scope. The scope MUST isolate at least the relevant principal, protocol, operation and resource context.

The profile defines:

- which request types support idempotency;
- how the semantic request fingerprint is computed;
- the idempotency record retention period;
- behavior when the same key is reused with a different fingerprint.

Idempotency does not provide exactly-once message delivery. It provides deduplication behavior within the profile's stated scope and retention window.

## 15. Extensions

Extensions are carried in the `extensions` object, whose keys are absolute URI identifiers and whose values are extension-defined JSON values.

- An extension URI is an identifier, not an instruction to fetch a resource.
- Implementations MUST NOT automatically dereference extension URIs.
- URI strings are compared exactly; implementations MUST NOT apply implicit lowercasing, percent-decoding or lossy normalization.
- Unknown ordinary JSON properties are not extensions.
- A critical extension URI MUST appear as a key in `extensions`.
- A receiver that does not support a listed critical extension MUST reject processing of the message.

`critical_extensions` MUST contain unique URI strings. The semantic validator checks membership against the exact keys of `extensions` and checks receiver support.

## 16. Versioning and compatibility

Version fields have independent meanings:

| Field | V1 rule |
|---|---|
| `wire_version` | Fixed string `1.0` |
| `protocol_version` | SemVer 2.0.0 |
| `schema_version` | SemVer 2.0.0 |
| `extension_version` | SemVer 2.0.0 |
| `integrity_version` | Independent integrity specification; V1 `1.0` |
| `object_version` | Positive integer |

SemVer values MUST follow Semantic Versioning 2.0.0 syntax, including the rule that numeric prerelease identifiers MUST NOT contain leading zeroes. Compatibility is determined by the protocol profile's compatibility policy, not by naive lexical comparison. Profiles MUST state whether prerelease versions are accepted in production.

Wire, protocol, schema, object, integrity and extension versions are managed independently. Published schema artifacts MUST NOT be modified in place; changes require a new versioned publication. Implementations MUST reject unsupported wire versions rather than silently interpreting them as V1.

## 17. Envelope signatures and payload integrity

Three integrity scopes remain separate:

1. **Domain Object Hash** — covers the domain object under its object-specific rules and excludes envelope context.
2. **Payload Integrity** — covers a protocol-defined payload representation and is specified by the relevant protocol/integrity profile.
3. **Envelope Signature** — signs the canonicalized envelope representation, excluding the signature container itself.

Envelope signature canonicalization uses RFC 8785 JCS and UTF-8. The signature algorithm, key identifier, key resolution and verification policy are defined by the applicable Security Profile. Common Wire does not require every message to be signed and does not mandate one universal signature algorithm.

A verifier MUST reconstruct the exact signature input according to the relevant profile. Altering any covered field MUST cause signature verification to fail.

## 18. Validation model

Validation is divided into three levels.

### L1 — Structural validation

Performed using JSON Schema Draft 2020-12 and includes types, required fields, enumerations, lexical patterns and object shape. A validator MUST resolve `$ref` only from the packaged local schema registry; implementations MUST NOT fetch schemas over the network. The Common Wire envelope has no global byte-size limit in v1.0; transport bindings and protocol profiles MUST define appropriate input limits for their boundary.

### L2 — Semantic validation

Performed by a protocol-aware validator and includes:

- real calendar-date validation and leap-second rejection;
- SemVer validation;
- absolute URI validation and exact-string comparison;
- critical-extension membership and support checks;
- response causation requirements;
- object-reference dependencies;
- digest decoding and byte-length checks;
- JCS, hash and signature verification;
- profile-specific payload semantics.

### L3 — Runtime validation

Performed by runtime and security components and includes identity, authorization, resource access, state-machine conditions, replay protection, execution policy and other live operational constraints.

Passing L1 does not imply passing L2 or L3. JSON Schema MUST NOT be used as a substitute for authorization or runtime state validation.

## 19. Schema packaging rules

The Common Wire schema package:

- uses JSON Schema Draft 2020-12;
- assigns a stable `$id` to every published schema;
- uses `$defs`, `$ref` and `allOf` for reusable composition;
- keeps common base schemas composable;
- applies `unevaluatedProperties: false` at final message/profile roots where closed-object behavior is required;
- keeps extension values only under the explicit extension container;
- pins schema dependencies to published versions;
- supports offline validation with all dependencies included;
- MUST NOT rely on network retrieval during validation;
- MUST NOT contain cyclic schema references.

A base schema SHOULD NOT use `additionalProperties: false` where that would prevent legitimate composition through `allOf`.

## 20. Conformance

Three conformance levels are defined:

- **Structural** — passes the applicable structural schema and structural test suite.
- **Semantic** — passes Structural plus all applicable semantic tests.
- **Full** — passes Structural, Semantic and the applicable Runtime Profile tests.

An SDK or implementation MUST declare the conformance level and profiles it supports. No implementation is required to support every runtime capability defined by every protocol.

## 21. Baseline conformance test catalogue

The following 22 cases form the V1 baseline catalogue. The test runner and profile determine which layer executes each case.

| ID | Test | Expected |
|---|---|---|
| CW-001 | Valid Request envelope | Pass |
| CW-002 | Valid Response envelope | Pass |
| CW-003 | Valid Event envelope | Pass |
| CW-004 | Missing `message_id` | Reject |
| CW-005 | Unsupported `wire_version` | Reject |
| CW-006 | Invalid `message_kind` | Reject |
| CW-007 | Response contains both `result` and `error` | Reject |
| CW-008 | Response lacks `causation_id` | Reject |
| CW-009 | Event contains `idempotency_key` | Reject |
| CW-010 | Unknown envelope property at closed profile root | Reject |
| CW-011 | Non-UTC timestamp | Reject |
| CW-012 | Leap-second timestamp | Reject |
| CW-013 | Timestamp with more than 9 fractional digits | Reject |
| CW-014 | Impossible calendar date (e.g. February 30) | Reject |
| CW-015 | Invalid SemVer value | Reject |
| CW-016 | Relative extension URI | Reject |
| CW-017 | Critical extension absent from `extensions` | Reject |
| CW-018 | Unsupported critical extension | Reject |
| CW-019 | Duplicate critical extension URI | Reject |
| CW-020 | Valid SHA-256 Base64URL digest | Pass |
| CW-021 | Digest decodes to a length other than 32 bytes | Reject |
| CW-022 | Payload violates the selected Protocol Profile schema | Reject |

A release package MUST provide concrete JSON inputs for these cases, expected outcomes, and an executable test harness. Cases involving runtime support or a protocol-specific payload MUST identify the required profile/runtime fixture rather than being misrepresented as a Common-only structural test.

## 22. Cryptographic test vectors

The release package MUST include deterministic vectors containing fixed inputs and expected outputs for:

- RFC 8785 canonicalization;
- canonical UTF-8 bytes;
- SHA-256 digest bytes and Base64URL-no-padding representation;
- domain-separated hash input construction;
- envelope signature input construction;
- signature-container exclusion;
- successful signature verification;
- verification failure after a covered field is modified;
- equivalent canonical output for JSON objects with different property ordering.

Signature vectors MUST identify their test suite. An Ed25519 vector may be used as a deterministic conformance fixture, but this does not make Ed25519 the only permitted Common Wire signature algorithm. Algorithm policy remains the responsibility of the Security Profile.

## 23. Publication and lifecycle

A release contains the specification, schemas, test vectors, conformance requirements, executable validation tools and release notes.

Before publication, maintainers SHOULD:

1. validate every JSON document;
2. validate schemas with a Draft 2020-12 implementation;
3. resolve every `$ref` offline;
4. run positive and negative vectors;
5. run cryptographic vectors against independent implementations where practical;
6. record tool versions and test results;
7. publish immutable versioned artifacts and checksums.

The stable schema namespace for this version is:

`https://schemas.hxx.network/common/v1.0/`

This URI is a stable schema identifier. Validation MUST work offline using the packaged schema files; it does not require network access.

---

## Appendix A. Recommended package layout

```text
common-wire/
└── v1.0/
    ├── README.md
    ├── specification/
    │   ├── common-wire-v1.0.md
    │   ├── error-model-v1.0.md
    │   ├── integrity-model-v1.0.md
    │   └── compatibility-v1.0.md
    ├── schemas/
    │   ├── common/
    │   └── envelope/
    ├── test-vectors/
    │   ├── valid/
    │   ├── invalid/
    │   ├── semantic/
    │   └── cryptographic/
    ├── conformance/
    │   ├── test-suite.json
    │   └── requirements.json
    └── tools/
        └── run-conformance.py
```

## Appendix B. Decision baseline

This specification records the confirmed decisions HN-01.17-001 through HN-01.17-079. It is intended to be the implementation-facing Common Wire V1 baseline. Any change to a normative rule requires an explicit versioning and change-control decision; implementation convenience alone does not authorize silent divergence.


## Cryptographic interoperability clarification (Rev3 review note)

The Common Wire v1.0 baseline selects RFC 8785 JCS and SHA-256, but does not by itself standardize a universal digest preimage framing or a universal Envelope signature member layout. Those details are profile-defined until a separate proposal is explicitly approved.

JCS implementations MUST follow RFC 8785, including I-JSON input constraints, ECMAScript-compatible IEEE-754 binary64 number serialization, UTF-16 code-unit property ordering, UTF-8 output, and preservation of Unicode strings without normalization. Duplicate object member names, NaN, and Infinity are invalid for cryptographic canonicalization.

Ed25519 is included in this engineering package as a conformance test algorithm using the public RFC 8032 Test 1 vector. This does not make Ed25519 the only algorithm permitted by Common Wire; algorithm selection remains a Security Profile responsibility.

See `decision-proposals/crypto-design-proposal.md` for proposed deterministic domain-separation framing and a profile-scoped Envelope signature input construction. These proposals are not normative Common Wire v1.0 requirements until approved.

