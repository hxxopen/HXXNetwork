# HXX Network source workspace

This is the Go implementation workspace. It starts as a modular monolith: domain modules have explicit boundaries and may be extracted into separate deployables only when operational requirements justify it.

## Layout

- `cmd/hxxnode`: node executable entry point.
- `internal/app`: dependency wiring and application lifecycle.
- `internal/platform`: configuration, transport, storage, messaging and observability adapters.
- `internal/modules`: domain modules aligned with protocol boundaries. Modules expose interfaces; they do not access each other's storage directly.
- `pkg/commonwire/v1`: Common Wire v1.0 envelope decoding, semantic validation helpers, and embedded canonical schema assets. Structural validation uses a full offline Draft 2020-12 validator through the package interface.
- `api/openapi`: transport binding API descriptions; domain protocols remain transport-independent.
- `build`, `deploy`: build and local deployment assets.

## Boundaries

- Domain state changes go through owning module APIs.
- Cross-module interaction uses interfaces and explicit request/event contracts.
- Runtime identity, authorization, platform and correlation data travel in explicit execution context.
- External effects use idempotency and outbox/inbox patterns where required by the profile.
- Protocol schemas and conformance artifacts stay canonical under repository `docs/`; generated embedding copies are synchronized with `python tools/sync-commonwire-schemas.py`.

## Local development

`go run ./cmd/hxxnode` starts the development node after bootstrap implementation is added. No production behavior is implemented by this skeleton.
