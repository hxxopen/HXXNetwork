# HXX Settlement Management Protocol v0.1

**Status:** Design baseline\
**Version:** 0.1\
**Scope:** Settlement obligations, executions, batches, receipts,
variances and reconciliation.

## 1. Purpose and boundary

Settlement Service manages the lifecycle of commercial payment and
receipt obligations, tracks PSP execution references, evaluates
settlement evidence and reconciles HXX records with external provider
and bank records.

HXX does not itself transfer, custody, pool or clear user funds. Actual
collection, conversion and payout are executed by eligible third-party
PSPs or banks. Settlement Service records and coordinates business
state; it is not a money movement rail.

## 2. Three separate concepts

1.  **Payment Success:** PSP confirms the buyer's payment.
2.  **PSP Settlement:** PSP processes settlement under its settlement
    cycle and produces settlement records.
3.  **Beneficiary Receipt:** seller or designated beneficiary account
    receives the funds according to the required evidence standard.

These events may occur at different times and must not be collapsed into
one status.

## 3. Three core objects

### 3.1 Settlement Obligation

Represents one party's commercial payment or receipt obligation. Buyer
and seller obligations are independent and linked by TradeID.

Example for a 1,000 USD trade: - Buyer Payment Obligation: 1,000 USD. -
Seller Receipt Obligation: 1,000 USD.

The two obligations do not imply that HXX holds 2,000 USD.

### 3.2 Settlement Execution

Records an individual payment, payout or other provider execution
against an obligation.

A single obligation may have multiple partial executions. Each execution
references TradeID, ObligationID, PaymentID/PayoutID, provider, merchant
account, provider transaction ID, currency, gross/fee/net amounts,
status, external reference and idempotency key.

A PSP payout may aggregate multiple Trades. Therefore, execution and
batch relationships must support many-to-many allocation through
explicit batch items and settlement allocations.

### 3.3 Settlement Reconciliation

Compares HXX business records with PSP transactions, PSP settlement
reports and, where available and authorized, bank or beneficiary receipt
evidence.

## 4. Obligation state models

Buyer payment obligation suggested lifecycle:

`PENDING -> PAYMENT_INITIATED -> PAYMENT_PROCESSING -> PAYMENT_CONFIRMED -> SETTLEMENT_PENDING -> SETTLED`

Exception states include `FAILED`, `CANCELLED`, `EXPIRED`, `DISPUTED`
and `REQUIRES_REVIEW`.

Seller receipt obligation suggested lifecycle:

`PENDING -> PAYOUT_ELIGIBLE -> PAYOUT_INITIATED -> PAYOUT_PROCESSING -> PAYOUT_CONFIRMED -> RECEIPT_CONFIRMED -> SETTLED`

Exception states include `PAYOUT_FAILED`, `PAYOUT_RETURNED`,
`PAYOUT_CANCELLED`, `DISPUTED` and `REQUIRES_REVIEW`.

`PAYOUT_CONFIRMED` means the PSP reports the payout operation completed.
`RECEIPT_CONFIRMED` means the configured evidence standard for
beneficiary receipt has been met.

Trade settlement status is an aggregate of its obligations. A PSP
callback must not directly mark the whole Trade settled.

## 5. Settlement evidence levels

Adopt a configurable, tiered evidence model:

-   **L1 --- PSP Confirmation:** PSP explicitly reports payout
    `COMPLETED`/`PAID`, and the provider product and contractual
    semantics are sufficient to evidence completion of the seller
    payment obligation.
-   **L2 --- Bank/Beneficiary Confirmation:** authorized bank API, bank
    statement, account feed or other reliable beneficiary-account
    evidence confirms receipt.

Each PSP and payment channel defines its minimum required evidence
level. Higher-risk transactions may require L2. A reliable PSP
final-payment confirmation may be sufficient for ordinary channels where
policy permits.

A PSP success state is not universally equivalent to final bank credit.
If a payout is later returned, reversed or recalled, create an
exception/adjustment event and reopen or create the appropriate
obligation under policy. Never overwrite historical settlement evidence.

## 6. Partial execution and amount conservation

Support installment payment and payout.

For each obligation: `OriginalAmount = SettledAmount + RemainingAmount`

Each partial execution is allocated to the exact obligation it
satisfies. Do not use an unrelated aggregate PSP receipt to reduce a
specific obligation.

Currencies are reconciled separately. Amounts use fixed-point decimal
representation.

## 7. Settlement batches

A Settlement Batch represents a provider settlement cycle or report
grouping. Suggested fields: - BatchID; - ProviderID and
MerchantAccountID; - currency; - period start/end; - gross amount; -
fees; - adjustments; - net amount; - expected and actual settlement
timestamps; - status; - provider batch reference.

A batch contains multiple items, each traceable to Trade, Obligation,
Execution and provider reference. A provider batch may aggregate
multiple Trades; a Trade may have executions in multiple batches.

Do not interpret a batch net amount as funds held by HXX.

## 8. Fees, FX and variances

Keep separate: - Trade Amount: amount agreed by buyer and seller; - PSP
Gross Amount; - PSP Fee; - PSP Net Amount; - Trade FX Rate: locked at
agreement acceptance; - PSP FX Rate: actually applied by provider; -
Risk Valuation FX Rate: used only for risk exposure valuation.

PSP fees do not silently change the Trade Agreement amount. Fee
allocation must be explicit in the agreement: buyer, seller, shared or
HXX platform expense where HXX genuinely bears it.

PSP FX differences do not rewrite the locked Trade FX quote. Record a
Settlement Variance with amount, currency, cause, evidence, responsible
party and resolution.

v0.1 must not automatically absorb FX losses or fee differences. Apply
only the agreement or explicit platform expense policy.

## 9. Failure, timeout and retry

A timeout is not proof that a payment or payout failed.

For an ambiguous execution: 1. retain the original execution; 2. mark it
`UNKNOWN` or `PENDING_CONFIRMATION`; 3. query the original PSP using the
original idempotency key/reference; 4. update the original execution if
provider confirms success; 5. retry only after confirming the original
operation did not execute; 6. route unresolved cases to review.

Do not immediately switch PSPs after an ambiguous payout submission.
This can cause duplicate transfers.

Handle delayed settlement, provider rejection, returned payout,
amount/currency mismatch, duplicate webhook and out-of-order events as
explicit exception cases.

## 10. Reconciliation layers

1.  **Internal business reconciliation:** Trade, Obligation, Execution,
    Payment and Payout consistency.
2.  **PSP reconciliation:** HXX execution records against provider
    transactions, settlement reports, fees, refunds and adjustments.
3.  **Bank/beneficiary reconciliation:** PSP settlement records against
    final beneficiary receipt evidence where authorized and available.

Sources may include PSP APIs, webhooks, periodic settlement reports,
bank APIs/statements and authorized beneficiary account feeds.

Discrepancy categories: - `MISSING_IN_PSP`; - `MISSING_IN_HXX`; -
`AMOUNT_MISMATCH`; - `CURRENCY_MISMATCH`; - `FEE_MISMATCH`; -
`SETTLEMENT_DELAYED`; - `PAYOUT_NOT_RECEIVED`; -
`DUPLICATE_TRANSACTION`; - `UNKNOWN_EXTERNAL_TRANSACTION`.

Reconciliation differences do not directly mutate posted Ledger
Journals. Use approved Adjustment or Reversal flows.

## 11. Integration with Risk, Ledger, Trade and Dispute

Settlement publishes versioned business events: - obligation payment
confirmed; - PSP settlement confirmed; - beneficiary receipt
confirmed; - obligation settled; - payout returned; - settlement
variance detected; - reconciliation discrepancy opened/resolved.

Risk releases only the corresponding exposure allocation when the
obligation has met the required completion or termination condition.
Buyer payment confirmation does not automatically release seller receipt
exposure.

Ledger consumes approved accounting events and applies accounting
recognition rules. Settlement does not write Ledger Entries.

Trade updates aggregate settlement progress. Dispute handles disputes,
refunds and chargebacks; Settlement tracks their resulting obligations
and executions.

Use Outbox/Inbox, idempotent consumers and reconciliation. Do not
require cross-module global transactions.

## 12. Suggested data model

-   `settlement_obligations`;
-   `settlement_executions`;
-   `settlement_allocations`;
-   `settlement_batches`;
-   `settlement_batch_items`;
-   `settlement_variances`;
-   `settlement_receipts`;
-   `settlement_events`;
-   `settlement_reconciliations`;
-   `settlement_reconciliation_items`;
-   `settlement_discrepancies`;
-   `settlement_adjustments`.

## 13. Go implementation layout

``` text
trading/settlement/
  obligation/
  execution/
  allocation/
  batch/
  receipt/
  variance/
  reconciliation/
    provider/
    bank/
    matching/
    discrepancy/
  adjustment/
  event/
  service/
```

Start within the modular Go Trading service. Separate reconciliation
workers or provider-specific importers only when scale or operational
isolation requires it.

## 14. Deferred decisions

Provider-specific finality semantics, evidence retention, L1/L2 mapping,
bank connectivity, report formats, payout return windows, fee allocation
defaults and jurisdiction-specific requirements must be validated per
provider and market.
