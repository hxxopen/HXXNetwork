# HXX Common Wire Go package

This package implements the Common Wire v1.0 message envelope and semantic checks. Draft 2020-12 Schema documents are embedded from the canonical assets under `docs/cn-ZH/30-engineering/common-wire-v1.0/v1.0/schemas`.

## Responsibilities

- `Decode` accepts only known Common Wire envelope fields; `DecodeProfileObject` permits profile-owned top-level fields for validation by the caller-provided Profile Schema. Both reject malformed JSON, invalid UTF-8, duplicate object keys, and trailing top-level values.
- Apply Common Wire semantic rules for message kind, identifiers, SemVer, timestamps, response causation/outcome, event idempotency, and critical extension syntax/membership. Response restrictions beyond the published schema are not inferred by the generic semantic layer.
- Expose `SchemaRegistry()` to a full Draft 2020-12 validator configured only with local schema resources.
- Keep protocol-specific payload validation and runtime authorization outside this package.

`ValidateStructure` delegates to an injected validator. This package does not pretend to implement JSON Schema itself. Applications must use a Draft 2020-12 implementation with offline `$ref` resolution. `NewLocalSchemaResolver` resolves only embedded `$id` values and never fetches network resources. No global message-size limit is defined here; transport/profile implementations must apply limits appropriate to their boundary. JSON number range/precision is governed by I-JSON/JCS where cryptographic processing applies and by the selected profile schema elsewhere.

## Schema synchronization

The files under `schemas/` are generated copies for Go embedding. The canonical source remains in `docs/`. After changing a canonical schema, run:

```bash
python tools/sync-commonwire-schemas.py
```

Then run `go test ./...` and the Common Wire conformance runner. Do not edit the embedded copies by hand.

## Cryptography

`Marshal` is ordinary JSON serialization, not RFC 8785 JCS. Do not use its output as a signing or hashing representation. Signature and domain-separated hash framing remain governed by approved integrity profiles; proposal fixtures do not authorize production use.
