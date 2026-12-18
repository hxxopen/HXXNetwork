# Crypto Design Proposal — Common Wire v1.0

**Status: Proposed; requires explicit approval. Not part of the confirmed Decision Baseline.**

This proposal closes two interoperability gaps without changing the already-confirmed three-layer architecture.

## P1. SHA-256 domain-separated input framing

For profiles that require a domain-separated SHA-256 digest, define the preimage as:

`MAGIC || VERSION || DOMAIN_LENGTH || DOMAIN_ID || PAYLOAD_LENGTH || PAYLOAD`

| Field | Encoding | Rule |
|---|---|---|
| MAGIC | ASCII bytes | `HXX-CW-DOMAIN` followed by `0x00` |
| VERSION | unsigned 16-bit big-endian | V1 value `1` |
| DOMAIN_LENGTH | unsigned 32-bit big-endian | Number of following DOMAIN_ID octets |
| DOMAIN_ID | ASCII | 1–128 octets; lowercase ASCII letters, digits, `.`, `_`, `:`, `/`, `-`; first octet must be a letter or digit |
| PAYLOAD_LENGTH | unsigned 64-bit big-endian | Number of following PAYLOAD octets |
| PAYLOAD | octets | Exact bytes defined by the calling profile |

Digest: `SHA-256(preimage)`.

Reject unknown framing versions, invalid domain IDs, length mismatches, and lengths that cannot be represented by the field width. Do not normalize, trim, case-fold, or otherwise rewrite DOMAIN_ID. This construction prevents ambiguity between concatenated fields and separates digest uses; it does not replace authentication, authorization, freshness, or collision-resistance requirements.

## P2. Envelope signature input

For the profile fixture in this package only:

1. The envelope has exactly one top-level `signature` member, which is excluded from the signed object. It must not be duplicated (duplicate JSON member names are rejected before canonicalization).
2. All other members are covered, including `signature_context.algorithm` and `signature_context.key_id`.
3. Canonicalize the remaining object using RFC 8785 JCS and encode the result as UTF-8.
4. Apply P1 framing with domain ID `hxx.common-wire.envelope-signature.v1`; the resulting framed octets are the Ed25519 message.
5. Ed25519 signs those octets directly. Do not add an extra SHA-256 pre-hash. Ed25519 internally applies its specified SHA-512 construction.
6. Verification MUST use the algorithm and key selection rules defined by the applicable Security Profile. This fixture does not define a universal key-discovery or trust model.

The Common Wire base schema is not changed to require a `signature` or `signature_context` property. A concrete Protocol/Security Profile must define their schema and semantics.

## P3. JCS implementation constraints

Use a conforming RFC 8785 implementation, not a hand-written number formatter. Inputs must satisfy I-JSON constraints: no duplicate object names, valid Unicode strings, and numbers representable as IEEE-754 binary64. Preserve Unicode code points exactly; do not apply NFC/NFD normalization. Property sorting follows ECMAScript UTF-16 code-unit ordering. NaN and Infinity are rejected.

## Test coverage and limits

The package includes RFC 8785 Appendix B numeric fixtures, string/property-order fixtures, RFC 8032 Ed25519 Test 1, a proposal-only SHA-256 framing vector, and a profile-scoped envelope signature fixture. The included Node implementation follows the RFC 8785 Appendix A ECMAScript reference approach; this is one implementation, not proof of cross-vendor JCS interoperability. A second independent JCS implementation and cross-language test run remain required before claiming full cryptographic interoperability.
