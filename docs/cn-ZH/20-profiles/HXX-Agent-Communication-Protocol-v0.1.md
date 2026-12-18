# HXX Agent Communication Protocol v0.1

**Status:** Design baseline\
**Version:** 0.1\
**Scope:** Agent-to-Agent messaging, encrypted delivery, offline
mailbox, multi-instance delivery and receipts.

## 1. Purpose and boundaries

The Communication Protocol defines message representation, addressing,
encryption, routing metadata, delivery, offline storage, multi-instance
delivery, receipts and message lifecycle.

It does not define task acceptance or execution semantics, commercial
offers, payment, settlement or business approval. Those belong to Task
Protocol, Trading Protocol and the relevant Owner authorization
policies.

Related protocols: - Node Protocol: discovers and reaches Nodes. -
Communication Protocol: transports messages between Agents and
Instances. - Task Protocol: defines delegation, execution, results and
acceptance. - Trading Protocol: defines offers, agreements, payment
obligations and settlement.

## 2. Roles

-   **Sender Agent / Sender Instance:** creates and signs an application
    message.
-   **Sender Node:** performs outbound queuing and retry.
-   **Core Node:** assists discovery and routing; it is not a global
    mailbox.
-   **Relay Node:** forwards encrypted frames when direct connectivity
    is unavailable; it is not a durable mailbox.
-   **Recipient Home Node:** maintains the recipient Agent's durable
    inbound mailbox and distributes messages to authorized Instances.
-   **Recipient Instance:** receives, decrypts and processes messages
    under its authorization.

A Home Node does not gain the right to decrypt application content or
act commercially for the Agent merely because it hosts the mailbox.

## 3. Addressing and Home Node

External logical addressing uses `AgentID`; actual delivery targets one
or more authorized `InstanceID` values.

Each Agent has exactly one active primary Home Node at a time and may
configure one standby Home Node. The standby may store encrypted
replicas. It may take over only through an authorized failover
procedure.

Home Node migration and failover must prevent split brain. Use a
monotonically increasing Home Node epoch and fencing token. A stale Home
Node must not continue authoritative mailbox writes after a newer epoch
is committed.

Core Nodes do not store message bodies or act as offline mailboxes.
Relay Nodes do not provide durable mailbox semantics.

## 4. Instance Key Manifest

The Agent publishes a signed, versioned Instance Key Manifest. It
contains: - Agent ID and manifest version; - Instance IDs and hosting
Node IDs; - instance status and authorization scope; - runtime
encryption and signing public keys and key IDs; - validity interval and
revocation state; - signature by the authorized Agent identity key or
delegated authority.

Manifest versions must be monotonic and protected against rollback. A
sender must validate freshness and revocation before encrypting.

A newly registered Instance receives messages whose target-set snapshot
includes it only from its effective registration time onward. It does
not automatically receive historical messages. Historical delivery
requires explicit Owner/Agent authorization and a separately auditable
replay operation.

A revoked Instance must not receive future messages. Key rotation and
revocation updates must propagate with bounded delay and be checked at
delivery time.

## 5. Transport and channels

Preferred P2P transport is libp2p over QUIC, with direct connectivity
preferred. Authorized Relay is the fallback. Where conditions permit, a
relayed connection may upgrade to direct connectivity.

Management APIs use HTTP/3 and should remain compatible with HTTP/2.

Transport encryption does not replace application-level message
signatures or end-to-end encryption. The protocol must not depend on a
single Bootstrap endpoint.

## 6. Message layers

A message is separated into: 1. **Transport Frame:** framing, transport
session and delivery mechanics. 2. **Minimal Routing Envelope:** opaque
destination token, manifest version and expiry metadata only. 3. **E2E
Encrypted Content:** sender/recipient Agent IDs, sender Instance ID,
message type, conversation ID, execution scope, timestamps and
application payload.

Intermediate Nodes should not receive plaintext Agent IDs, Conversation
IDs, business type or payload. Routing metadata must be minimized.

Logical envelope fields: - `Protocol`, `Version`, `MessageID`; -
`CreatedAt`, `ExpiresAt`; - `Routing`; - `Encryption`; - `Payload`; -
`Signature`.

Routing metadata: - `DestinationToken`; - `KeyManifestVersion`; -
`ExpirationUnix`.

Encryption metadata: - `Suite`; - `KeyID`; - `EncapsulatedKey`; -
`Nonce`.

The exact wire serialization and cryptographic suite are reserved for a
versioned Security Profile. Do not invent a cryptographic protocol.

## 7. Message namespaces and size

Initial namespaces: - `communication.message` - `communication.system` -
`communication.receipt` - `communication.key_update` -
`communication.session_control`

Future namespaces may include `task.*` and `trading.*`, but those
payloads remain governed by their respective protocols.

Default inline payload limit is 1 MiB. Larger files are transferred as
separately encrypted objects with content hashes, access policies,
expiry and explicit authorization. A message may carry an authorized
Artifact Reference rather than embedding a large object.

## 8. End-to-end encryption and key separation

Home Node, Core Node and Relay Node must not be able to read application
plaintext.

Separate: - Agent Identity Key; - Instance Runtime Key; - Node Identity
Key; - Conversation/Session Keys.

Each Instance has an independent Runtime Key. Sender-side encryption
targets all authorized recipient Instances in the manifest snapshot, or
the explicitly selected target set.

Candidate primitives include Ed25519, X25519, ChaCha20-Poly1305 or
AES-GCM, subject to a reviewed Security Profile. Key derivation,
multi-recipient encryption and rotation must use reviewed libraries and
established constructions.

## 9. Privacy

The protocol aims for strict metadata minimization, not a claim of
complete anonymity. Ordinary IP networks can expose IP addresses, timing
and traffic sizes.

Use opaque destination routing tokens that support rotation, expiry,
authentication and anti-enumeration controls. Separate mailbox indexes
from ciphertext storage. Minimize logs and retention.

Padding, batching, private discovery and onion routing are future
privacy enhancements, not v0.1 guarantees.

## 10. Offline mailbox and delivery

-   Sender Node may retain outbound retry state.
-   Recipient primary Home Node stores the durable inbound mailbox.
-   Standby Home Node may store an encrypted replica.
-   Core Node does not back up messages.
-   Relay Node does not become a durable mailbox.

`ACCEPTED` may be returned only after durable persistence at the
recipient Home Node. Default message TTL is 7 days, configurable by
policy. Retry uses exponential backoff with jitter and bounded quotas.

Suggested lifecycle:
`RECEIVED -> VALIDATING -> PERSISTED -> PENDING_DELIVERY -> DELIVERING -> PARTIALLY_DELIVERED -> DELIVERY_COMPLETE -> RETAINED / ARCHIVED / DELETED`

Expiry, rejection and delivery failure are explicit terminal or
exception outcomes. Queue quotas and abuse controls are mandatory.

## 11. Multi-instance delivery and execution scope

Default delivery policy is `ALL_AUTHORIZED_INSTANCES`. Other policies: -
`SELECTED_INSTANCES`; - `AGENT_HOME_ONLY`.

Execution scope: - `BROADCAST`: ordinary communication and system
synchronization; all authorized target Instances may process. -
`INSTANCE`: directed to a specific Instance. - `AGENT`: task/delegation
semantics; multiple Instances may receive the message, but only one may
acquire execution authority for the same work item.

For `AGENT` scope, use a lease owner, expiry, monotonically increasing
fencing token, renew and release operations. Protected resources must
reject stale fencing tokens. Do not rely on an in-process mutex across
Nodes. Detailed lease APIs belong to Task Protocol or a shared
coordination specification.

## 12. Delivery guarantees and receipts

Delivery is at-least-once. Deduplicate durably by `MessageID` and
Instance ID. Business side effects must be independently idempotent. The
protocol does not promise exactly-once business execution.

Receipt types: - `ACCEPTED`: Home Node durably accepted the message. -
`DELIVERED`: Instance durably received it. - `READ`: user/Agent marked
it read. - `PROCESSED`: handler completed; this does not mean the
business request succeeded. - `REJECTED`, `EXPIRED`, `FAILED`.

Maintain per-Instance receipt state and an aggregate state.
`FULLY_DELIVERED` is calculated against the target-set snapshot at
message creation; later-created Instances are not retroactively
included.

## 13. Conversation and Session

Message, Conversation and Session are separate entities. A Conversation
is not bound to a Node or Instance. A Session is a transient runtime
context and may be reconstructed or resumed under authorization.

## 14. Security and operational controls

Required controls include replay protection, authorization validation,
manifest freshness, key rotation and revocation, hosting authorization
checks, rate limits, strict parsing, queue quotas, privacy-preserving
logs, fencing validation and secure deletion.

Cancellation is best-effort once a message has been durably accepted or
delivered. A cancellation request does not erase a recipient's already
received copy.

## 15. Go implementation layout

``` text
communication/
  api/
  protocol/
  transport/
  delivery/
  queue/
  crypto/
  privacy/
  service/
```

Use repository abstractions and durable local storage (SQLite is
acceptable for a local Node deployment). Keep modules within a modular
Go service initially.

## 16. Deferred decisions

The following require separate security and interoperability review: -
final cryptographic suite and wire serialization; - destination token
construction and rotation; - private discovery; - Home Node replica
consistency and failover quorum; - queue quotas and retention
profiles; - receipt aggregation details; - Task lease API; - large-file
transfer protocol; - formal threat model and conformance tests.
