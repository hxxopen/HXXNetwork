# HXX Agent Network Risk Control and Exposure Management v0.1

**Status:** Design baseline\
**Version:** 0.1\
**Scope:** Commercial risk, risk limits, policy evaluation, exposure
reservations and risk decisions.

## 1. Purpose and boundaries

Risk Control evaluates whether a commercial account or transaction may
create additional risk. It does not replace Owner authorization, Task
delegation, PSP compliance checks or legal review.

Commercial Risk and Technical/Security Risk are distinct. Technical risk
may isolate a Node or Instance without being mechanically converted into
a monetary exposure amount.

Risk exposure represents unsettled commercial obligations. It is not
money held by HXX and is not a Wallet balance.

## 2. Risk levels and actions

Suggested levels: - `R0 NORMAL` - `R1 LOW` - `R2 ELEVATED` - `R3 HIGH` -
`R4 CRITICAL`

Suggested policy: \| Level \| New transaction policy \| \|---\|---\| \|
R0 \| Normal processing \| \| R1 \| Monitor; optionally tighten limits
\| \| R2 \| Restrict new risk-increasing transactions; allow only
policy-approved cases \| \| R3 \| Suspend ordinary new trades; allow
safe completion, refunds and dispute handling \| \| R4 \| Suspend all
new trades; allow only controlled protective actions and recovery \|

Risk level and limit utilization are independent. A high utilization
does not by itself prove fraud; a low utilization does not eliminate
fraud risk.

## 3. Risk Policy Engine

v0.1 uses deterministic rules, risk scoring, risk levels and transaction
admission. Do not introduce a black-box ML decision as the primary
control.

Suggested factor groups and initial weights (policy parameters, not
immutable protocol constants): - Identity 15%; - Account 10%; -
Transaction 15%; - Settlement 25%; - Dispute 25%; - Network 10%.

Score range 0-100, higher means riskier. Suggested mapping: - R0:
0-19; - R1: 20-39; - R2: 40-59; - R3: 60-79; - R4: 80-100.

`SCORING_RULE` contributes to score. `HARD_RULE` directly triggers
restrictions and cannot be offset by low scores.

Hard-rule examples include PSP-confirmed fraud, revoked identity
verification, revoked Agent authorization and compromised Node keys. A
compromised Node should first be isolated; assess whether related
commercial accounts are affected rather than automatically freezing
unrelated accounts.

Each assessment stores input snapshot, policy version, factor scores,
triggered rules, hard-rule results and validity period.

## 4. Risk decisions

Decision values: - `ALLOW`; - `ALLOW_WITH_CONDITIONS`; -
`REQUIRE_APPROVAL`; - `REJECT`; - `SUSPEND`.

Buyer and seller are evaluated separately. A transaction is admitted
only if both sides pass the required authorization and risk gates, the
FX quote remains valid, the PSP route is eligible and required exposure
reservations are secured.

Risk evaluation computes a decision; it does not itself execute
payments, post ledger entries or mutate Trade state.

## 5. Risk limits

Every Commercial Account must have an unsettled-risk limit
configuration.

Limit management mode: system assigns an initial limit; Owner may apply
to increase or decrease it; system may automatically approve within
policy or route for manual review; platform may adjust limits under
policy with versioning and audit.

Initial allocation considers principal verification, account age,
transaction history, settlement performance, refunds/disputes, PSP
capabilities and associated risk.

Suggested hierarchy: - Owner-level constraints; - Organization-level
constraints; - Commercial Account-level limits; - future Agent,
transaction and payment-channel constraints.

v0.1 should implement Owner/Organization/Account controls sufficient to
prevent simple account splitting. Do not automatically merge legally
distinct entities solely because they share a login identity.

Suggested limit fields: subject type/ID, risk currency, limit amount,
current and available exposure, risk level, status, source, policy
version, version and effective dates.

Effective limit may be computed from policy base, subject cap, PSP cap
and approved adjustment. Exact multipliers and thresholds remain
configurable policy, not protocol constants.

A limit decrease does not erase existing exposure. If current exposure
exceeds the new limit, mark the account LIMITED, prohibit new
risk-increasing transactions and continue safe settlement, refunds and
disputes.

## 6. Limit application and approval

Application outcomes: `APPROVED`, `REJECTED`, `PENDING_REVIEW`,
`NEEDS_INFORMATION`, `WITHDRAWN`, `EXPIRED`.

Suggested initial approval boundaries: - small R0/R1 increases may be
automatic; - R2 increases normally require review or rejection; - R3/R4
ordinary increases are rejected; - decreases may be automatic if they do
not create unsafe accounting or operational conditions.

All changes are versioned and audited. RiskLimitService is the sole
authority for limit mutations.

## 7. Exposure model

Separate: - **Trade Obligation:** the commercial payment/receipt
obligation. - **Exposure Reservation:** the reservation against a risk
limit. - **Exposure Allocation:** a divisible unit of reserved
exposure. - **Risk Exposure:** the current outstanding risk amount.

Exposure buckets are mutually exclusive: - `RESERVED`; -
`PENDING_SETTLEMENT`; - `PENDING_REFUND`.

`RELEASED` is a terminal allocation state, not an active bucket.

Buyer and seller exposures are calculated separately. For a 1,000 USD
trade, each side may have 1,000 USD of its own outstanding obligation;
this is not 2,000 USD held by HXX.

Buyer payment confirmation releases only the corresponding buyer payment
obligation. It does not automatically release the seller's receipt
obligation. Seller receipt confirmation releases the corresponding
seller obligation.

## 8. Partial payment and settlement

A single obligation may have multiple allocations and partial releases.
Every Payment Allocation must link to the exact obligation and execution
it satisfies. Do not offset a specific obligation merely because a PSP
reports an unrelated aggregate receipt.

Amount conservation: `OriginalAmount = ActiveAmount + ReleasedAmount`

Bucket transitions move an allocation between active categories; they
must not duplicate exposure.

Refunds create separate Refund Obligations and may create seller
`PENDING_REFUND` exposure. Do not release refund exposure until the PSP
refund has reached the required confirmed state.

Disputes and chargebacks create or update obligations according to their
nature without double-counting pending settlement and pending refund.

Cancellation releases exposure only with valid obligation-termination
evidence. An Agent's unilateral cancellation request is not sufficient.

## 9. Currency and valuation

Store the original obligation currency and risk valuation currency
separately.

Trade FX Quote locks the agreed transaction amount. Risk Valuation Quote
converts the outstanding obligation into the risk currency and may
include a conservative buffer. It must not alter the Trade Agreement
amount.

If valuation data is unavailable or unreliable, use a configured
conservative valuation or pause new risk-increasing transactions.

## 10. Reservation atomicity and concurrency

Exposure reservation must be secured atomically with Trade Agreement
activation, or through a recoverable reservation-confirmation protocol.
Do not activate the agreement first and asynchronously attempt to
reserve limits later.

Use database transactions with row locks or optimistic version checks.
Do not trust cached balances for admission.

For buyer and seller accounts in different books or Nodes, use a Trade
Risk Reservation Coordinator, Outbox, idempotency and compensation. A
timeout is not proof that reservation failed; query the target result
before retrying.

Suggested hard-limit behavior: - below limit: allow if risk policy
permits; - exactly at limit: allow this transaction if policy permits,
then block further risk-increasing transactions; - above limit: reject
the reservation; - R3/R4: do not bypass restrictions merely because
unused limit remains.

## 11. Exposure release and safe operations

Exposure may be released when the corresponding obligation is confirmed
complete or legally terminated under the agreement and policy.

Limit restrictions must not block safe completion of existing trades,
confirmed refunds, dispute handling or protective actions. Otherwise the
system can deadlock by preventing the very actions needed to reduce
exposure.

Risk Limit and Risk Level remain independent dimensions.

## 12. Data and services

Suggested tables: - `risk_limits`; - `risk_limit_versions`; -
`risk_limit_allocations`; - `risk_limit_applications`; -
`risk_limit_approvals`; - `risk_limit_policies`; -
`risk_adjustment_events`; - `risk_policy_sets`; -
`risk_policy_versions`; - `risk_rules`; - `risk_factor_snapshots`; -
`risk_score_records`; - `risk_assessments`; - `risk_decisions`; -
`risk_review_cases`; - `risk_events`; - `trade_obligations`; -
`exposure_reservations`; - `exposure_allocations`; - `exposure_events`.

Suggested Go modules:

``` text
risk/
  policy/
  assessment/
  decision/
  limit/
    allocation/
    application/
    approval/
    adjustment/
    version/
  exposure/
    obligation/
    reservation/
    allocation/
    valuation/
    reconciliation/
```

## 13. Reconciliation

Reconcile Trade Obligations against Allocations; Payment against
exposure bucket; Refund against refund exposure; Reservation against
Risk Limit; Events against snapshots.

On unexplained discrepancy, pause uncertain new risk rather than
automatically clearing reservations. Correct through auditable
adjustment events.

## 14. Deferred decisions

Exact factor weights, thresholds, risk currency, valuation sources,
buffers, limit amounts, cooldowns, approval matrices and
jurisdiction-specific controls are policy configuration requiring
operational and legal validation.
