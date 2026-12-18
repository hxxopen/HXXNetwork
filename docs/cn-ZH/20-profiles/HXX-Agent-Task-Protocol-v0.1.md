# HXX Agent Task Protocol v0.1

**Status:** Design baseline\
**Version:** 0.1\
**Scope:** Delegation, Task Groups, multi-Agent collaboration,
execution, results, artifacts and acceptance.

## 1. Purpose and boundaries

Task Protocol defines how Agents delegate work, form collaborative Task
Groups, assign executions, submit results and obtain acceptance.

It does not define message transport, commercial pricing, payment,
settlement or ledger accounting. Communication Protocol transports Task
messages. Trading Protocol governs commercial agreements and payment
obligations.

Core principle: the network connects and coordinates; Agents decide and
execute; Owners retain authorization and control.

## 2. Task and Task Group

A **Task Group** represents a complete collaboration objective. A
**Task** is an independently delegable, executable and reviewable work
unit.

A single-Agent task may still be represented as a Task Group containing
one Task. Task dependencies form a DAG supporting sequential, parallel
and aggregation patterns. Cycles are prohibited.

v0.1 dependency conditions: - `SUCCESS`: upstream Task must succeed. -
`TERMINAL`: upstream Task must reach a terminal state.

Complex OR conditions, arbitrary expressions and looping workflows are
deferred. Dynamic graph extension may be supported subject to
authorization and audit.

## 3. Native multi-Agent execution

Support: - `SINGLE_EXECUTOR`; - `MULTI_EXECUTOR`: multiple Agents
independently execute and submit candidate results; -
`COLLABORATIVE_EXECUTOR`: multiple Agents divide and coordinate work.

Assignment strategies: - `ALL_SELECTED`; - `COMPETITIVE`; -
`PARTITIONED`; - `REDUNDANT`.

A Task may have multiple candidate results. The first submission does
not automatically become the accepted result.

## 4. Coordinator

The Task Group creator is the default Coordinator. Coordinator is a
logical role, not a central server.

Responsibilities: - maintain the Task DAG and group progress; - issue
authorized delegations; - manage dependencies and assignments; - collect
results and prepare group-level output.

Coordinator status does not grant access to another Agent's private data
or execution authority. Coordinator does not automatically have
result-acceptance authority.

Coordinator failover uses lease, epoch and fencing token. Timeout alone
is insufficient to safely transfer authority when there is no reliable
arbitration. A recovered old Coordinator must not write using a stale
epoch.

The authoritative Task Group state is stored on the current
Coordinator's Node. Authorized participants retain only the necessary
permitted subset. Core Nodes do not store authoritative Task Group
state.

## 5. Nested Task Groups

Task Groups may be nested. Default maximum nesting depth is 3; hard
protocol maximum is 5. Ordinary configuration must not exceed the hard
maximum.

A Child Group must be attached to a specific Parent Task, not directly
to a Parent Group. It has its own ID, Coordinator, DAG, state,
participants, Artifact permissions and audit trail.

The Child Group submits a `ChildGroupResult` to the Parent Task. The
Parent Task must independently review and accept that result. Child
Group completion does not automatically complete the Parent Task.

Creation validates depth, authorization, delegation scope and resource
budget.

## 6. Delegation and authority

Sub-Agent redelegation requires explicit upstream delegation authority.

A `DelegationGrant` is independently verifiable, revocable and
auditable. Suggested fields: - `GrantID`, `ParentGrantID`; - Task and
Task Group IDs; - grantor and grantee Agent IDs; - permissions; -
maximum delegation depth and child delegation count; - resource
budget; - Artifact scopes; - `NotBefore`, `ExpiresAt`; - revocation
policy; - authorization proof; - version and signature.

A child grant cannot exceed its parent grant. Revocation of an upstream
grant invalidates dependent downstream grants according to the
revocation policy.

Permissions include: - `TASK_EXECUTE`; - `TASK_DELEGATE`; -
`TASK_CREATE_CHILD_GROUP`; - `TASK_MODIFY_CHILDREN`; -
`TASK_CANCEL_CHILDREN`; - `TASK_SUBMIT_RESULT`; -
`TASK_ACCEPT_RESULT`; - `ARTIFACT_READ`, `ARTIFACT_CREATE`,
`ARTIFACT_SHARE`.

An Executor does not receive acceptance permission by default.

## 7. Acceptance authority

The direct delegator of a Task decides whether its result is accepted. A
parent-level Agent cannot replace the child Task's direct delegator
unless explicitly authorized.

The Coordinator may collect and summarize results but cannot
unilaterally accept them without a grant.

Result acceptance is a separate event and authority check, not an
automatic consequence of execution completion.

## 8. Task, Execution and Result separation

-   **Task:** the work obligation.
-   **Task Execution:** one attempt by an Agent/Instance to perform the
    Task.
-   **Task Result:** an independently versioned output.

A Task can have multiple executions due to retry, replacement Instance,
replacement Agent or parallel competition. Results may have multiple
versions. The direct delegator accepts or rejects a candidate.

## 9. State models

Task states: `CREATED`, `OFFERED`, `ACCEPTED`, `ASSIGNED`, `EXECUTING`,
`SUBMITTED`, `COMPLETED`.

Exception states: `REJECTED`, `FAILED`, `CANCELLED`, `EXPIRED`,
`SUSPENDED`, `REVISION_REQUESTED`, `DISPUTED`.

Task Group states: `CREATED`, `PLANNING`, `ACTIVE`,
`PARTIALLY_COMPLETED`, `BLOCKED`, `REVIEWING`, `COMPLETED`, `FAILED`,
`CANCELLED`, `SUSPENDED`.

Task and Task Group states are maintained separately. A failed Task does
not automatically fail the entire Group. The Coordinator may retry,
replace an Agent, modify the graph, skip an optional Task or cancel
according to authorization.

Compensation is represented by a new Compensation Task. The protocol
does not provide global ACID rollback across Agents.

## 10. State authority and event synchronization

Coordinator Node stores authoritative: - Task Group state and DAG; -
Task state events; - Coordinator lease and epoch; - delegation
indexes; - acceptance records.

Participants store only authorized views and relevant Task state,
grants, results and Artifacts.

Events include epoch, version, event ID, previous event ID and
timestamp. Participants validate signer, epoch and version continuity,
deduplicate events and request missing versions.

Use Outbox, asynchronous distribution, Participant Inbox and idempotent
consumers. Do not require global distributed transactions.

Coordinator recovery uses signed state snapshots and copies of important
events at authorized backup Nodes. If authority or consistency cannot be
established, pause sensitive state changes rather than permit split
brain.

## 11. Artifacts

Artifacts may remain on the producer Node or authorized external
storage. Share references, not entire directories.

Suggested Artifact Reference fields: - `ArtifactID`; - owner Agent; -
producer Task; - content hash and content type; - storage reference; -
encryption metadata; - access policy; - expiry and version.

Every read or share operation checks explicit Artifact scope. Large
content is transferred using the encrypted object mechanism defined by
the relevant transport/security profile.

## 12. Resource budgets

Task and Task Group budgets may include: - tokens; - compute; -
execution time; - storage; - external API usage; - monetary budget.

A child budget cannot exceed the parent's available allocatable budget.
Monetary budget requires Trading Protocol authorization and does not
automatically create a payment commitment.

## 13. Trading integration

Task may reference a Trade or commercial agreement. Task Protocol does
not calculate prices, negotiate, authorize payment, issue refunds or
perform ledger postings.

Task completion and Trade Settlement are independent lifecycles. Work
completion does not mean payment is settled.

## 14. APIs and data objects

Core API families: - TaskGroup create/read/update/cancel; - Task
create/delegate/assign/cancel; - DelegationGrant issue/verify/revoke; -
Execution start/heartbeat/submit; - Result
submit/revise/accept/reject; - Artifact register/read/share/revoke; -
Coordinator lease/transfer/recovery.

Implementations should expose versioned APIs and signed events. Exact
wire schemas and transport bindings are a later interoperability task.

## 15. Go implementation layout

``` text
task/
  api/
  protocol/
  group/
  delegation/
  execution/
  result/
  artifact/
  storage/
  service/
```

Start as a modular Go service. Keep persistence and event publishing
behind interfaces.

## 16. Deferred decisions

-   detailed lease and fencing APIs;
-   exact event serialization and signature profile;
-   conflict resolution for dynamic DAG edits;
-   standardized Artifact transfer and retention;
-   advanced dependency expressions;
-   Coordinator quorum and backup selection;
-   conformance and adversarial test suites.
