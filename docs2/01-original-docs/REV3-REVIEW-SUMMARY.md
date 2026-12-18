# HXX Network Common Wire v1.0 — Crypto Review Rev3

## Outcome

- Cryptographic review runner: **33/33 passed**.
- Existing structural/semantic conformance suite: **25/25 passed**.
- JSON Schema Draft 2020-12 meta-validation: passed.
- Local schema references: 20/20 resolved (from the conformance runner).
- RFC 8032 Ed25519: Python `cryptography` signs/verifies Test 1; OpenSSL independently verifies Test 2.
- RFC 8785: V8/Node.js implementation exercised against Appendix B binary64 vectors and property/string fixtures.

## Important limitations

1. Only one JCS implementation (ECMAScript/V8) was executed. A second independent JCS implementation and cross-language JCS agreement test remain outstanding.
2. SHA-256 domain-separation framing and Envelope signature input framing are **proposals**, not confirmed Decision Baseline requirements.
3. CW-018 uses a local capability fixture, not a live receiving runtime. CW-022 uses a local profile fixture, not a deployed HXX Protocol Profile.
4. The Ed25519 fixtures are test-only keys and do not establish production key management, trust, revocation, authorization, replay prevention, or rotation behavior.
5. This package is an engineering review artifact, not a production interoperability certification or frozen normative release.

## Run

```bash
python tools/run_conformance.py
python tools/run_crypto_vectors.py
```

Requirements: Python 3, `jsonschema`, `cryptography`, Node.js, and OpenSSL. The runner's test exit status is authoritative; unrelated Python startup warmup diagnostics may appear on stderr in this environment.

## References

- RFC 8785 — JSON Canonicalization Scheme: https://www.rfc-editor.org/rfc/rfc8785
- RFC 8032 — EdDSA: Ed25519 and Ed448: https://www.rfc-editor.org/rfc/rfc8032
