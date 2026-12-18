# HXX Agent Network

# Agent Selection Management Protocol (ASMP) v0.1

**Status:** Design decisions confirmed\
**Version:** 0.1\
**Scope:** Candidate discovery participation, evaluation, selection
decisions, policy composition, re-selection, audit and explainability.

------------------------------------------------------------------------

## 1. Purpose

The Agent Selection Management Protocol (ASMP) defines how an authorized
task requester identifies, invites, evaluates and selects Agent(s) for a
Task or Task Group.

ASMP separates the decision about **who should be selected** from the
authority to **execute a Task** and from any **commercial commitment**.

ASMP is designed for an open, multi-node Agent network. It must preserve
requester authority, candidate-owner autonomy, explainable decisions,
privacy, and verifiable history.

### 1.1 Normative principles

1.  Discovery does not imply consent to participate.
2.  Capability publication or availability does not imply acceptance of
    a task.
3.  Candidate participation does not imply acceptance of a Task
    Assignment.
4.  A Selection Decision does not itself grant execution authority.
5.  A Selection Decision does not itself create a commercial
    transaction.
6.  Hard eligibility requirements cannot be overridden by ranking
    scores.
7.  Finalized decisions and frozen snapshots are immutable.
8.  Re-selection creates a new Selection Round; it never rewrites
    history.
9.  Audit evidence is verifiable without requiring global replication of
    private data.
10. Every action must be performed by an authorized actor within an
    explicit scope.

------------------------------------------------------------------------

## 2. Protocol boundaries and dependencies

### 2.1 ASMP responsibilities

ASMP is responsible for:

-   Selection authority and delegated selection permissions.
-   Selection mode and selection pattern.
-   Candidate participation and invitation lifecycle.
-   Eligibility filtering, multidimensional assessment and policy-based
    ranking.
-   Candidate pool expansion and freeze.
-   Final Selection Decision creation and supersession.
-   Selection policy resolution and snapshots.
-   Selection audit and explanation.

### 2.2 Responsibilities of other protocols

  -----------------------------------------------------------------------
  Protocol / Layer        Responsibility          ASMP relationship
  ----------------------- ----------------------- -----------------------
  Identity                Owner, Organization,    Provides identity and
                          Node, Agent and         signature verification
                          Instance identities     

  Node Protocol           Node identity,          Provides node-level
                          connectivity and        routing and trust
                          routing                 context

  Communication Protocol  Message delivery and    Delivers invitations,
                          receipts                responses and protocol
                                                  events

  Discovery & Capability  Capability publication, Supplies candidate
                          search, verification    discovery and
                          and availability        capability evidence

  Identity & Trust /      Trust assessments and   Supplies independently
  Reputation              reputation evidence     governed trust and
                                                  reputation data

  Task Protocol           Task Group, Task,       Consumes finalized
                          Assignment, execution,  selection decisions and
                          lease, fencing, result  controls execution
                          and acceptance          

  Trading Protocol        Quotes, negotiation,    Handles commercial
                          commercial commitments  commitments
                          and account obligations independently

  Risk Control            Risk limits,            Supplies mandatory risk
                          restrictions and        constraints
                          approval requirements   

  Governance Layer        Protocol rules, trust   Supplies network-wide
                          roots and governance    constraints
                          decisions               
  -----------------------------------------------------------------------

ASMP may reference evidence and events from these protocols. It must not
become the authoritative owner of their state.

### 2.3 Key separation

-   **Selection:** ASMP determines the selected Agent set and their
    selection roles.
-   **Assignment:** Task Protocol creates and manages execution
    assignments.
-   **Execution:** Task Protocol manages execution state, leases, epochs
    and fencing tokens.
-   **Transaction:** Trading Protocol manages quotes, agreements and
    commercial obligations.
-   **Settlement:** Payment and settlement protocols manage payment
    evidence and settlement state.

A Coordinator's authority to decompose or delegate a Task does not
automatically grant selection authority, execution authority,
result-acceptance authority or commercial authority.

------------------------------------------------------------------------

## 3. ASMP-01 --- Selection Authority

### 3.1 Decision

Adopt a requester-led hybrid authorization model.

-   The direct requester/delegator of a Task is the default final
    selection authority.
-   The requester may delegate selection authority to a Coordinator, a
    designated Agent, or an automatic selection policy.
-   A delegate may act only within the granted scope and constraints.
-   High-risk, high-value or specially classified Tasks may require
    additional Owner or Organization approval.
-   Selection authority is independent from Task execution, transaction
    commitment and result acceptance authority.
-   Selection authority is not implicitly included in `TASK_DELEGATE`.

### 3.2 Suggested permission identifiers

Task Protocol delegation grants may expose separate permissions:

-   `TASK_SELECT_AGENT`
-   `TASK_SELECT_EXECUTOR_GROUP`
-   `TASK_INVITE_CANDIDATES`
-   `TASK_APPROVE_SELECTION`
-   `TASK_CONFIGURE_SELECTION_POLICY`

These permissions should be independently grantable and revocable. A
permission to invite candidates does not imply permission to finalize a
selection.

### 3.3 Authorization checks

Before finalization, the system must validate:

-   The authority identity and signature.
-   The permission required for the requested action.
-   Task and Selection Round scope.
-   Resource, budget and time constraints.
-   Grant validity and revocation state.
-   Required approvals.
-   Applicable Governance and Risk constraints.

------------------------------------------------------------------------

## 4. ASMP-02 --- Selection Mode

### 4.1 Supported modes

  -----------------------------------------------------------------------
  Mode                                Meaning
  ----------------------------------- -----------------------------------
  `MANUAL`                            An authorized party manually
                                      chooses from eligible candidates

  `AUTOMATIC`                         The system finalizes a choice under
                                      explicit prior authorization and a
                                      defined policy

  `COMPETITIVE`                       Candidates participate in a
                                      competition and are evaluated under
                                      defined criteria

  `HYBRID`                            The system discovers, filters,
                                      assesses and ranks; an authorized
                                      party confirms, unless policy
                                      explicitly permits automatic
                                      confirmation
  -----------------------------------------------------------------------

Default mode: `HYBRID`.

### 4.2 Policy scope

-   Each Task may specify its own mode.
-   Owner and Organization policies may define defaults and constraints.
-   A Coordinator may change a child Task's mode only within delegated
    authority.
-   Risk Policy may force `MANUAL` or `HYBRID` and prohibit automatic
    finalization for specified risk classes.

### 4.3 Immutable round configuration

Each Selection Round stores the effective policy snapshot used by that
round. A policy change must not silently alter an existing round. A
material change requires a new round or an explicitly authorized restart
that preserves the original history.

### 4.4 Competitive mode boundary

Three different concepts must not be conflated:

-   ASMP competition determines who is invited to compete and who is
    selected.
-   Task Protocol competition governs assignment and execution
    arrangements among multiple candidates.
-   Trading Protocol governs quotes, negotiation and commercial
    commitments.

A competitive selection does not necessarily select the lowest or
highest price. The applicable policy determines the trade-off among
price, capability, quality, reliability and delivery.

------------------------------------------------------------------------

## 5. ASMP-03 --- Selection Pattern

### 5.1 Supported patterns

  -----------------------------------------------------------------------
  Pattern                             Meaning
  ----------------------------------- -----------------------------------
  `SINGLE_EXECUTOR`                   One Agent is selected to execute
                                      the Task

  `MULTI_EXECUTOR`                    Multiple Agents are selected for
                                      partitioned or coordinated work

  `PRIMARY_AND_BACKUP`                A primary Agent and one or more
                                      backup Agents are selected

  `REDUNDANT_EXECUTION`               Multiple Agents independently
                                      execute the same or substantially
                                      equivalent work for comparison or
                                      resilience
  -----------------------------------------------------------------------

Default pattern: `SINGLE_EXECUTOR`.

### 5.2 Mapping to Task Protocol

  -----------------------------------------------------------------------
  ASMP pattern                        Task Protocol execution
                                      configuration
  ----------------------------------- -----------------------------------
  `SINGLE_EXECUTOR`                   `SINGLE_EXECUTOR`

  `MULTI_EXECUTOR`                    `MULTI_EXECUTOR` or
                                      `COLLABORATIVE_EXECUTOR`, as
                                      appropriate

  `PRIMARY_AND_BACKUP`                `SINGLE_EXECUTOR` with backup
                                      candidate configuration

  `REDUNDANT_EXECUTION`               `MULTI_EXECUTOR` with `REDUNDANT`
                                      allocation strategy
  -----------------------------------------------------------------------

ASMP chooses the Agent set and selection roles. Task Protocol defines
actual assignments, execution coordination, leases and failover.

`COLLABORATIVE_EXECUTOR` describes interactive joint execution; it is
not synonymous with redundant execution.

------------------------------------------------------------------------

## 6. ASMP-04 --- Candidate Evaluation Model

### 6.1 Three-stage evaluation

Adopt **hard eligibility filtering + multidimensional assessment +
policy-based ranking**.

#### Stage 1: Eligibility Filter

A candidate must pass applicable hard requirements before entering
ranking. Typical checks include:

-   Identity validity and status.
-   Node status and required security posture.
-   Capability publication status and capability version.
-   Authorization and Owner participation constraints.
-   Minimum schema and protocol compatibility.
-   Execution-mode compatibility.
-   Availability and deadline feasibility.
-   Trust and Risk requirements.
-   Budget and resource constraints.

Eligibility outcomes should distinguish:

-   `ALLOW`
-   `ALLOW_WITH_LIMITS`
-   `REQUIRE_VERIFICATION`
-   `REQUIRE_OWNER_APPROVAL`
-   `DENY`

A candidate requiring verification or approval must not be treated as
fully eligible until the requirement is satisfied. A ranking score
cannot override a denial or mandatory approval.

#### Stage 2: Candidate Assessment

Keep dimensions independently visible. Suggested dimensions:

-   `CAPABILITY_FIT`
-   `SCHEMA_COMPATIBILITY`
-   `VERIFICATION`
-   `REPUTATION`
-   `AVAILABILITY`
-   `COST`
-   `PERFORMANCE`
-   `SECURITY`

Additional task-specific dimensions may be introduced through versioned
policy extensions.

Do not collapse Trust, Reputation, Verification and current Capability
Fit into one opaque value:

-   Capability Fit measures suitability for this Task.
-   Verification describes supporting evidence.
-   Trust Assessment is a current authorization/risk gate.
-   Reputation describes historical performance or behavior.
-   Selection Score is a task-specific ranking output.

Agent Reputation and Capability Reputation remain separate. Missing data
must be represented as `UNKNOWN`, not silently converted to zero or a
perfect score. New Agents must not be automatically treated as low
quality merely because they lack history.

#### Stage 3: Policy-based Ranking

Ranking weights are task-policy-specific. A conceptual model is:

`Score(candidate) = Σ(weight[i] × normalized_dimension_score[i])`

The weights and normalization rules must be explicit and versioned. A
score is a recommendation aid, not an authorization decision and not a
replacement for hard constraints.

Examples:

-   Low-cost document processing: cost and baseline quality.
-   Security audit: security, verification and specialist capability.
-   Urgent task: availability and performance.
-   Long-term commercial engagement: delivery reliability and commercial
    reputation.

### 6.2 Assessment record

Suggested structure:

``` text
CandidateAssessment
    CandidateID
    EligibilityStatus
    RejectionReasons[]
    TrustAssessmentRef
    CapabilityMatch
    SchemaCompatibility
    VerificationAssessment
    ReputationSnapshotRef
    AvailabilitySnapshotRef
    CostAssessment
    PerformanceAssessment
    SecurityAssessment
    TotalScore              // nullable
    Ranking                 // nullable
    PolicyVersion
    EvaluatedAt
```

Assessment records should preserve the evidence and snapshots needed to
reproduce the decision. Unknown values must remain distinguishable from
zero values.

------------------------------------------------------------------------

## 7. ASMP-05 --- Selection Decision & Authorization Workflow

### 7.1 Workflow

A Selection Round proceeds through discovery, invitation, filtering,
assessment, ranking, candidate-pool freeze, decision, optional approval
and finalization.

Assessment and ranking produce recommendations. Only an authorized actor
or explicitly authorized automatic policy can create a formal Selection
Decision.

### 7.2 Selection Round lifecycle

Suggested states:

-   `CREATED`
-   `DISCOVERING`
-   `INVITING`
-   `POOL_EXPANDING`
-   `FILTERING`
-   `ASSESSING`
-   `RANKING`
-   `POOL_FROZEN`
-   `AWAITING_DECISION`
-   `AWAITING_APPROVAL`
-   `FINALIZED`
-   `NO_CANDIDATE`
-   `EXPIRED`
-   `CANCELLED`
-   `SUPERSEDED`

Implementations may expose internal sub-states, but must preserve the
semantic distinctions above.

### 7.3 Finalization decision

Adopt **atomic authorization validation and immutable finalization**.

Immediately before finalization, re-check:

-   Selection authority and permission scope.
-   Grant validity and revocation state.
-   Approval requirements and approval records.
-   Candidate eligibility and participation status.
-   Required policy and evidence validity.
-   Applicable Risk and Governance constraints.

If all checks pass, atomically create the formal Selection Decision. No
partially finalized decision may be visible.

Automatic selection is permitted only when a prior explicit
authorization covers the Task type, scope, budget, time and applicable
constraints.

A finalized decision cannot be edited or deleted. It can only be
superseded by a later decision.

### 7.4 Selection Decision object

``` text
SelectionDecision
    DecisionID
    TaskID
    SelectionRoundID
    SelectionPattern
    SelectedCandidates[]
        AgentID
        SelectedRole
        CandidateAssessmentRef
    DecisionAuthority
        AuthorityType
        AuthorityID
        AuthorizationRef
    DecisionMethod
    DecisionReason
    DecisionEvidence[]
    ApprovalRecords[]
    PolicySnapshotRef
    SupersedesDecisionID   // optional
    CreatedAt
    FinalizedAt
    DecisionVersion
    Signature
```

`DecisionMethod` may be `MANUAL`, `AUTOMATIC`, `COMPETITIVE` or
`HYBRID`.

The selected candidates and roles must conform to the Selection Pattern.
The decision records why the chosen set was selected, not merely its
rank.

### 7.5 Handoff to Task Protocol

After finalization, ASMP emits a signed event or equivalent handoff:

``` text
SelectionFinalized
    TaskID
    SelectionDecisionID
    SelectedAgents[]
    SelectedRoles[]
    SelectionPattern
    DecisionEvidenceRef
    DecisionVersion
```

Task Protocol validates the decision and current Task state, then
creates Assignment(s), leases, epochs and fencing tokens. If Task
Protocol rejects the handoff because the Task is cancelled,
authorization has been revoked or another precondition fails, ASMP must
not represent the Assignment as successful.

------------------------------------------------------------------------

## 8. ASMP-06 --- Candidate Invitation & Participation

### 8.1 Explicit Opt-in

Adopt **Explicit Opt-in**.

-   By default, an Agent must explicitly accept an invitation before
    entering formal Candidate Assessment.
-   An Agent Owner may pre-authorize automatic acceptance.
-   Automatic acceptance authorization must specify applicable Task
    types, budget range, time constraints and other participation
    conditions.
-   Automatic acceptance cannot bypass hard eligibility checks.
-   No response is not acceptance.
-   Acceptance means consent to participate in this Selection Round
    only. It is not acceptance of a Task Assignment or a commercial
    commitment.

### 8.2 Invitation lifecycle

Suggested states:

-   `CREATED`
-   `SENT`
-   `DELIVERED`
-   `VIEWED`
-   `ACCEPTED`
-   `DECLINED`
-   `EXPIRED`
-   `REVOKED`
-   `WITHDRAWN`

Invitation state and Candidate Pool participation/evaluation state are
separate records.

### 8.3 Invitation methods

-   `DIRECT_INVITE`: invite a specified Agent.
-   `BATCH_INVITE`: invite a selected batch.
-   `POLICY_DRIVEN_INVITE`: invite candidates according to a policy,
    such as current ranking.

Competitive batches must not expose other candidates' identities or
response details unless explicitly authorized.

### 8.4 CandidateInvitation object

``` text
CandidateInvitation
    InvitationID
    TaskID
    SelectionRoundID
    InviterID
    InviteeAgentID
    TaskSummary
    RequiredCapabilities[]
    ExpectedExecutionMode
    ParticipationTerms
        EstimatedWorkload
        ExpectedDeadline
        BudgetRange
        RequiredCommitments[]
    ResponseDeadline
    InvitationExpiresAt
    Status
    Response
    CreatedAt
    RespondedAt
    AuthorizationRef
    Signature
```

Participation terms are informational and do not constitute a quote or
commercial offer. Trading Protocol governs formal quotes and
commitments.

An Agent may withdraw before finalization. A withdrawal after
finalization does not silently rewrite the decision; Task Protocol
handles any resulting assignment consequences.

------------------------------------------------------------------------

## 9. ASMP-07 --- Selection Round & Candidate Pool Management

### 9.1 Decision

Adopt `BOUNDED_EXPANSION` (bounded dynamic expansion).

The Candidate Pool may grow in batches, but expansion must be limited
by:

-   `MaxExpansionRounds`
-   `MaxInvitations`
-   `SelectionDeadline`

The round expands when the number or quality of qualified candidates is
insufficient. Once requirements are met, the pool is frozen. If limits
are reached without meeting requirements, the authorized party decides
whether to proceed under an allowed exception, start another round or
terminate.

### 9.2 Expansion scope

Expansion may proceed from local or regional discovery to network
discovery and, when authorized, federated discovery. All expansion must
obey Discovery & Capability visibility, authorization, query limits and
federation policies.

### 9.3 Candidate pool states

Suggested participation/evaluation states:

-   `DISCOVERED`
-   `INVITED`
-   `PARTICIPATING`
-   `EVALUATING`
-   `QUALIFIED`
-   `INELIGIBLE`
-   `DECLINED`
-   `WITHDRAWN`
-   `EXPIRED`
-   `DISQUALIFIED`

Invitation status remains separate from pool-entry status.

Temporary unavailability is not necessarily permanent disqualification.
Disqualification requires a reason and evidence. A candidate's
participation must not be revoked merely because another candidate joins
the pool.

### 9.4 Pool freeze

A freeze operation:

1.  Stops new entries and invitations for this round.
2.  Refreshes material eligibility and availability data.
3.  Re-runs the final hard eligibility filter.
4.  Completes required assessments and ranking.
5.  Creates an immutable snapshot of the candidate set and evidence.

A frozen pool is not a finalized Selection Decision.

If material evidence becomes invalid or a candidate withdraws after
freeze but before finalization, pause the decision and apply the round's
recovery policy. A material change to the candidate set requires a new
Selection Round rather than silently altering the frozen snapshot.

### 9.5 Suggested data structures

``` text
CandidatePool
    PoolID
    SelectionRoundID
    PoolVersion
    ExpansionPolicy
    RequiredCandidateCount
    CurrentQualifiedCount
    MaxExpansionRounds
    CurrentExpansionRound
    MaxInvitations
    SelectionDeadline
    Status
    CreatedAt
    FrozenAt
    FreezeSnapshotRef

CandidatePoolEntry
    EntryID
    PoolID
    AgentID
    InvitationID
    ParticipationStatus
    EvaluationStatus
    EligibilityStatus
    CandidateAssessmentRef
    AddedAt
    UpdatedAt
    ExclusionReason
```

`PoolVersion` increments whenever the live candidate set changes. The
frozen snapshot is immutable.

------------------------------------------------------------------------

## 10. ASMP-08 --- Selection Policy & Configuration

### 10.1 Layered Policy Composition

Adopt **Layered Policy Composition**, not simple last-write-wins
override.

The effective policy is composed from:

1.  Governance constraints.
2.  Risk constraints.
3.  Requester-side Owner Policy.
4.  Requester-side Organization Policy.
5.  Task Policy.
6.  Candidate-side Owner Participation Policy, applied independently to
    each candidate.

The requester-side and candidate-side policy domains are distinct. The
requester determines how candidates are selected; each candidate's Owner
determines whether and under what conditions its Agent may participate.

### 10.2 Policy composition rules

  -----------------------------------------------------------------------
  Policy element                      Resolution
  ----------------------------------- -----------------------------------
  Hard constraints                    Intersection / strictest applicable
                                      constraint

  Budget ceiling                      Lowest applicable ceiling

  Minimum Trust/Security threshold    Highest applicable threshold

  Optional preferences                May be refined or overridden within
                                      granted scope

  Ranking weights                     One complete effective
                                      configuration; do not add weights
                                      blindly across layers

  Automatic selection permission      Requires explicit authorization;
                                      never inferred from inheritance

  Mandatory approval                  Any applicable mandatory approval
                                      requirement applies
  -----------------------------------------------------------------------

A lower-level policy cannot weaken a locked higher-level constraint.

### 10.3 Policy modules

Suggested modules:

-   `SelectionModePolicy`
-   `EligibilityPolicy`
-   `AssessmentPolicy`
-   `RankingPolicy`
-   `InvitationPolicy`
-   `ExpansionPolicy`
-   `SelectionPatternPolicy`
-   `RiskPolicy`
-   `AuthorizationPolicy`

### 10.4 Coordinator authority

A Coordinator may adjust settings only within its delegation grant. It
may, where authorized, refine discovery scope, batch size, expansion
parameters or child Task mode.

A Coordinator may not independently:

-   Lower hard eligibility requirements.
-   Exceed budget or resource limits.
-   Expand automatic selection authority.
-   Override locked evaluation rules.
-   Change the final selection authority.
-   Modify an existing frozen policy snapshot.

Out-of-scope changes require approval from the appropriate authority.

### 10.5 Policy and snapshot structures

``` text
SelectionPolicy
    PolicyID
    PolicyOwnerType
    PolicyOwnerID
    PolicyScope
    Version
    Status
    InheritanceRules
    LockedConstraints
    Configurations
    CreatedAt
    UpdatedAt
    EffectiveAt
    ExpiresAt
    CreatedBy
    Signature

SelectionPolicySnapshot
    SnapshotID
    SelectionRoundID
    GovernancePolicyVersion
    RiskPolicyVersion
    RequesterPolicyRefs[]
    CandidateParticipationPolicyRefs[]
    ResolvedConfiguration
    EffectiveConstraints
    SnapshotHash
    CreatedAt
    Signature
```

Every Selection Round must retain the resolved policy snapshot used for
that round. A material Governance or Risk change may require pausing or
terminating an affected round and creating a new one; the old snapshot
remains intact.

------------------------------------------------------------------------

## 11. ASMP-09 --- Selection Revision & Re-selection

### 11.1 Decision

Adopt **New Selection Round** for every re-selection.

A frozen Candidate Pool and finalized Selection Decision are never
edited in place. Re-selection creates a new Selection Round and, if
successful, a new Selection Decision.

### 11.2 Triggers

Suggested trigger types:

-   `REQUESTER_INITIATED`
-   `COORDINATOR_REQUESTED`
-   `EXECUTION_FAILURE`
-   `CANDIDATE_WITHDRAWAL`
-   `RISK_TRIGGERED`
-   `POLICY_CHANGED`
-   `GOVERNANCE_TRIGGERED`

The trigger source does not automatically possess re-selection
authority. ASMP-01 authorization rules still apply.

### 11.3 Re-selection rules

1.  The new round may reuse historical candidate information as a
    discovery hint.
2.  Participation consent, eligibility, availability and evidence
    freshness must be revalidated.
3.  The new decision references the prior decision through
    `SupersedesDecisionID`.
4.  If the prior decision has produced Task Assignment(s), Task Protocol
    must coordinate pause, termination, replacement or failover.
5.  An existing commercial transaction is not automatically cancelled
    and its obligations are not extinguished by re-selection.

### 11.4 Example

``` text
Task T-001

Selection Round SR-001
    Decision SD-001
    Selected Agent A
    Later superseded by SD-002

Selection Round SR-002
    Decision SD-002
    Selected Agent B
    SupersedesDecisionID = SD-001
```

The old decision remains verifiable and auditable.

------------------------------------------------------------------------

## 12. ASMP-10 --- Selection Audit & Explainability

### 12.1 Decision

Adopt **Distributed Verifiable Audit**.

-   The authoritative Node stores the complete audit event sequence.
-   Each Agent Home Node stores necessary records related to its own
    Agent.
-   Critical events and formal decisions are digitally signed.
-   Events are linked by a hash chain.
-   Checkpoints are periodically submitted to independent trusted
    storage or authorized audit nodes.
-   Full audit data is not replicated across the entire network.
-   No blockchain or network-wide consensus is required.

### 12.2 Audit coverage

Audit events should cover:

-   Policy resolution and snapshot creation.
-   Discovery query scope and summary.
-   Invitations and responses.
-   Eligibility outcomes and reasons.
-   Assessment evidence and snapshots.
-   Ranking weights and results.
-   Candidate Pool additions, exclusions, expansion and freeze.
-   Selection authority and authorization checks.
-   Decisions, approvals and finalization.
-   Re-selection, supersession and cancellation.

### 12.3 Audit event object

``` text
SelectionAuditEvent
    EventID
    EventType
    TaskID
    SelectionRoundID
    SelectionDecisionID
    ActorType
    ActorID
    TargetType
    TargetID
    EventTimestamp
    EventSequence
    PolicySnapshotRef
    EvidenceRefs[]
    ReasonCode
    ReasonSummary
    PreviousEventHash
    EventHash
    Signature
```

Events are append-only. Corrections are represented by new correction
events; prior events are never overwritten.

A hash chain makes tampering detectable when a trusted checkpoint is
available. It does not, by itself, prevent an operator from deleting an
entire unanchored history. Independent checkpoints, backups or
authorized external anchors are therefore required.

### 12.4 Explainability

Each candidate's explanation may include:

-   **Eligibility:** why the candidate passed, failed or required
    further action.
-   **Assessment:** dimension-level assessment and evidence.
-   **Ranking:** effective weights, dimension values, normalization and
    rank.
-   **Decision:** why the authorized party or authorized policy selected
    the final Agent set.

Do not expose only an opaque total score. Explanations must distinguish
missing data from poor performance and distinguish hard rejection from
ranking preference.

Suggested object:

``` text
SelectionExplanation
    SelectionRoundID
    CandidateID
    EligibilityExplanation
    AssessmentExplanation
    RankingExplanation
    DecisionExplanation
    EvidenceRefs[]
    VisibilityPolicy
```

### 12.5 Visibility and privacy

Suggested visibility classes:

  -----------------------------------------------------------------------
  Class                               Visibility
  ----------------------------------- -----------------------------------
  `PUBLIC`                            Public protocol-level summary,
                                      without private Task details

  `PARTICIPANT`                       An Agent's own invitation,
                                      participation state and relevant
                                      feedback

  `AUTHORIZED_PARTY`                  Requester, authorized Coordinator
                                      and approvers within their grants

  `RESTRICTED`                        Commercial offers, private
                                      reputation evidence and sensitive
                                      security details
  -----------------------------------------------------------------------

Rules:

-   An Agent sees its own records, not competitors' detailed assessments
    by default.
-   Requesters receive decision evidence subject to third-party data
    rights and privacy constraints.
-   Coordinators see only authorized information.
-   Organization administrator status alone does not grant access to
    every personal Agent's private records.
-   Governance and Risk auditors receive evidence necessary for their
    duties, not unrestricted Task content.
-   Cross-node audit should prefer summaries, proofs and references over
    copying private source data.

### 12.6 Checkpoint object

``` text
SelectionAuditCheckpoint
    CheckpointID
    SelectionRoundID
    LastEventSequence
    EventChainHash
    CreatedAt
    IssuerNodeID
    Signature
    ExternalAnchorRef
```

A Selection Decision also carries its own signature and integrity proof.
Its authenticity must not depend solely on the continued availability of
the audit log.

### 12.7 Retention

Audit retention is governed independently from Task completion and Agent
registration:

-   Do not delete audit evidence merely because a Task completes or an
    Agent is deregistered.
-   Apply retention periods according to law, contract and Organization
    policy.
-   Expired personal or sensitive source data may be deleted or
    anonymized where permitted.
-   Retain the minimum necessary integrity proofs and compliance
    records.
-   Do not store complete private audit payloads on Core Nodes.

------------------------------------------------------------------------

## 13. End-to-end reference workflow

``` text
1. Task requester creates or delegates a Task.
2. ASMP resolves authority and effective Selection Policy.
3. ASMP creates Selection Round and immutable policy snapshot.
4. Discovery & Capability finds potential candidates.
5. ASMP sends direct, batch or policy-driven invitations.
6. Candidates explicitly accept, or a valid Owner auto-accept policy applies.
7. ASMP performs hard Eligibility Filter.
8. ASMP performs multidimensional Candidate Assessment.
9. ASMP performs policy-based Ranking.
10. If requirements are not met, bounded Candidate Pool expansion occurs.
11. ASMP refreshes material evidence and freezes the Candidate Pool.
12. Authorized authority reviews or an explicitly authorized automatic policy decides.
13. Required approvals are obtained.
14. ASMP atomically validates authorization and finalizes immutable Selection Decision.
15. ASMP emits SelectionFinalized.
16. Task Protocol validates and creates Assignment(s), leases and fencing controls.
17. Task Protocol manages execution and results; Trading Protocol independently manages commercial commitments.
18. ASMP audit events and checkpoints preserve verifiable selection history.
19. If re-selection is needed, a new Selection Round is created and linked to the prior decision.
```

------------------------------------------------------------------------

## 14. Core invariants

An implementation conforming to ASMP v0.1 should preserve these
invariants:

1.  No candidate enters formal assessment without explicit participation
    consent or valid Owner auto-accept authorization.
2.  No candidate failing a hard eligibility requirement can be selected.
3.  No ranking score can override a hard denial or mandatory approval.
4.  No actor can finalize a decision without valid selection authority.
5.  Automatic finalization requires explicit, scoped prior
    authorization.
6.  Candidate Pool freeze and Selection Decision finalization are
    separate events.
7.  Finalization is atomic and the resulting decision is immutable.
8.  Selection authority does not imply execution, acceptance or
    commercial authority.
9.  Re-selection always creates a new Selection Round.
10. Historical decisions and frozen snapshots remain verifiable.
11. Policy inheritance cannot weaken higher-level locked constraints.
12. Candidate-side participation policy cannot be overridden by
    requester-side policy.
13. Audit data is privacy-scoped and does not require global
    replication.
14. Task Assignment and execution state remain authoritative in Task
    Protocol.
15. Commercial commitments remain authoritative in Trading Protocol.

------------------------------------------------------------------------

## 15. Suggested Go module boundaries

A modular Go implementation can begin as one deployable service with
clear internal packages. Early microservice decomposition is not
required.

``` text
asmp/
  domain/
    authority/
    policy/
    round/
    invitation/
    candidate/
    assessment/
    ranking/
    pool/
    decision/
    audit/
    explanation/
  application/
    selection_service.go
    invitation_service.go
    evaluation_service.go
    pool_service.go
    decision_service.go
    reselection_service.go
    audit_service.go
  ports/
    identity.go
    discovery.go
    trust.go
    task.go
    trading.go
    risk.go
    event_store.go
    checkpoint_store.go
  adapters/
    persistence/
    messaging/
    signing/
    hashing/
    external_anchor/
  api/
    http/
    events/
```

Suggested engineering constraints:

-   Keep domain logic independent from transport and persistence.
-   Use explicit interfaces for Identity, Discovery, Trust, Task,
    Trading and Risk integrations.
-   Use transactional persistence for atomic finalization and unique
    active-decision constraints.
-   Use an outbox or equivalent reliable event publication mechanism for
    `SelectionFinalized`.
-   Make invitation responses and event handlers idempotent.
-   Persist policy snapshots and evidence references with stable
    versions and hashes.
-   Do not put private source documents or full competitor assessments
    into global indexes.
-   Use the network Security Profile for signature algorithms and key
    lifecycle; ASMP should not hard-code a cryptographic suite.

------------------------------------------------------------------------

## 16. Items to freeze in a later wire-level specification

This v0.1 document freezes the protocol's conceptual and architectural
decisions. A subsequent wire specification should define:

-   Canonical JSON schemas and field constraints.
-   Exact state transition tables and invalid-transition errors.
-   Event names, delivery semantics, idempotency keys and retry rules.
-   Atomic finalization transaction and concurrency control.
-   Policy merge algorithm and conflict-resolution details.
-   Ranking normalization, missing-data and tie-break rules.
-   Invitation response and auto-accept authorization schemas.
-   Candidate Pool freeze and snapshot serialization.
-   Signature envelopes, canonicalization and test vectors, aligned with
    Security Profile.
-   Audit checkpoint anchoring format and verification procedure.
-   Retention, deletion and redaction evidence format.

These details should be standardized without changing the decisions
recorded in this document.

------------------------------------------------------------------------

## 17. Decision register

  -----------------------------------------------------------------------
  ID                      Topic                   Confirmed decision
  ----------------------- ----------------------- -----------------------
  ASMP-01                 Selection Authority     Requester-led hybrid
                                                  authorization;
                                                  delegated authority is
                                                  scoped

  ASMP-02                 Selection Mode          Support MANUAL,
                                                  AUTOMATIC, COMPETITIVE
                                                  and HYBRID; default
                                                  HYBRID

  ASMP-03                 Selection Pattern       Support all four
                                                  patterns; default
                                                  SINGLE_EXECUTOR

  ASMP-04                 Candidate Evaluation    Hard filtering +
                                                  multidimensional
                                                  assessment +
                                                  policy-based ranking

  ASMP-05                 Decision Finalization   Revalidate
                                                  authorization,
                                                  atomically finalize,
                                                  immutable decision

  ASMP-06                 Candidate Participation Explicit Opt-in; scoped
                                                  Owner-authorized
                                                  auto-accept permitted

  ASMP-07                 Candidate Pool          BOUNDED_EXPANSION with
                                                  round, invitation and
                                                  deadline limits

  ASMP-08                 Policy Configuration    Layered Policy
                                                  Composition with
                                                  independent
                                                  candidate-side
                                                  participation policy

  ASMP-09                 Re-selection            Always create a new
                                                  Selection Round;
                                                  preserve history

  ASMP-10                 Audit                   Distributed Verifiable
                                                  Audit: signatures, hash
                                                  chain and independent
                                                  checkpoints
  -----------------------------------------------------------------------

------------------------------------------------------------------------

**End of HXX Agent Network ASMP v0.1**
