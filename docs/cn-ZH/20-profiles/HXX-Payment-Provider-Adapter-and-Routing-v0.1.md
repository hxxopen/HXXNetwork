# HXX Payment Provider Adapter and Routing Design v0.1

**Status:** Design baseline\
**Version:** 0.1\
**Scope:** Unified PSP adapter, connectors, payment routing, webhooks,
state normalization and reconciliation integration.

## 1. Architecture

Adopt a unified Provider Adapter layer with individual Gateway
Connectors:

`Trading/Commerce -> Payment Service -> Provider Adapter -> Gateway Connectors -> External PSPs / Bank Rails`

Main components: - Payment Service: payment orders, lifecycle, commands
and idempotency. - Provider Adapter: common interface, capability
normalization, status mapping and error normalization. - Gateway
Connector: provider-specific API implementation. - Webhook Receiver:
receives external asynchronous events. - State Normalizer: maps raw PSP
states to HXX states. - Settlement Service: manages obligations,
execution references and evidence. - Reconciliation Service: compares
HXX and PSP records. - Risk Service: limits, exposure and channel
eligibility. - Ledger Service: posts internal accounting entries from
approved business events.

Adapter does not approve Trades, evaluate exposure limits or post Ledger
entries.

## 2. Provider interfaces

Use capability-oriented interfaces rather than requiring every PSP to
implement every feature.

Illustrative Go interfaces:

``` go
type PaymentProvider interface {
    ProviderInfo() ProviderInfo
    Capabilities(ctx context.Context, req CapabilityRequest) (ProviderCapabilities, error)
    CreatePayment(ctx context.Context, req CreatePaymentRequest) (PaymentResult, error)
    QueryPayment(ctx context.Context, req QueryPaymentRequest) (PaymentResult, error)
    CancelPayment(ctx context.Context, req CancelPaymentRequest) (OperationResult, error)
    RefundPayment(ctx context.Context, req RefundPaymentRequest) (RefundResult, error)
    QueryRefund(ctx context.Context, req QueryRefundRequest) (RefundResult, error)
    VerifyWebhook(ctx context.Context, req WebhookVerificationRequest) (VerifiedWebhook, error)
}

type PayoutProvider interface {
    CreatePayout(ctx context.Context, req CreatePayoutRequest) (PayoutResult, error)
    QueryPayout(ctx context.Context, req QueryPayoutRequest) (PayoutResult, error)
    CancelPayout(ctx context.Context, req CancelPayoutRequest) (OperationResult, error)
}
```

Disputes, authorization/capture and other features may use separate
optional interfaces.

## 3. Capability model

Capabilities may include: - collection; - payout; - refund and partial
refund; - authorization and capture; - partial capture; - multiple
currencies; - cross-border support; - webhook; - payment query; -
dispute support.

Also record supported countries, currencies and payment methods.

Eligibility is the intersection of Provider Capability, Merchant Account
Capability and Payment Channel Capability. Provider marketing claims
alone are insufficient.

## 4. Payment routing

Routing is a separate module. Eligibility filters consider region,
currency, payment method, business type, provider capability, merchant
account, limits, channel status and risk policy.

Suggested phases: 1. Eligibility Filter. 2. Risk and Policy Filter. 3.
Routing Score.

v0.1 supports `PRIORITY` and `MANUAL`. Lowest-cost, highest-success-rate
and weighted routing may be added later.

Once a Payment Order is created, bind it to a Provider and Merchant
Account. Do not silently switch providers after an ambiguous submission.

A network timeout is not payment failure. Query the original provider
using the original idempotency key. Do not blindly submit to another
PSP, which may create a duplicate charge.

Payment Order and Payment Attempt are separate. A new Attempt may be
created only after the previous attempt is known not to have created a
payment, or after an explicit safe recovery decision.

## 5. Routing policy

Suggested policy fields: - business type; - region; - currency; -
payment method; - provider priority; - routing mode; -
cost/success-rate/latency weights; - failover policy; - version and
effective dates.

Routing decisions should be auditable and reproducible.

## 6. Payment state model

Maintain both HXX normalized status and raw provider status.

Possible HXX lifecycle:
`CREATED -> ROUTING -> SUBMITTING -> PENDING / REQUIRES_ACTION / AUTHORIZED / FAILED / CANCELLED -> CAPTURED -> SETTLEMENT_PENDING -> SETTLED`

Not all PSPs support all stages. Connector mapping must respect provider
capability and legal product semantics.

Payment, Payout, Refund and Dispute are separate objects. A Trade may
link multiple payments, payouts, refunds and disputes for installments
or partial operations.

Persist raw status, provider transaction ID, last query/webhook
timestamps and mapping-rule version.

## 7. Webhook pipeline

Recommended flow: 1. Receive webhook. 2. Identify provider and merchant
account. 3. Verify signature and timestamp using the connector. 4.
Persist the raw event with restricted access. 5. Deduplicate by Provider
Event ID. 6. Normalize status. 7. Validate object association and legal
state transition. 8. Publish an idempotent business event. 9. Query the
provider for important ambiguous transitions when necessary.

Handle duplicate and out-of-order webhooks. Final states must not
regress merely because an older event arrives later.

Security controls: - signature verification; - timestamp and replay
protection; - provider-account and transaction association checks; -
idempotency; - audit; - sensitive-data minimization.

## 8. Merchant Account boundaries

HXX Commercial Account is an internal commercial principal/account. PSP
Merchant Account is an actual merchant account at the payment provider.
They are not the same object.

Link them through an authorized Payment Provider Binding. One Commercial
Account may be associated with multiple PSP Merchant Accounts if the
principal, PSP review and product eligibility allow it.

Distinguish: - Buyer Collection Merchant Account; - Seller Payout
Account; - HXX Platform Merchant Account.

Do not route all user funds through an HXX-owned merchant account and
then internally transfer them as a substitute for a compliant
marketplace payment arrangement.

Prefer PSP-supported direct settlement, regulated marketplace products
or other compliant third-party arrangements. Actual funds flow depends
on provider license, merchant eligibility, country and transaction type.

## 9. Sensitive data

Do not store full card numbers, CVV, online banking passwords or
unnecessary payment credentials. Prefer PSP-hosted checkout, hosted
fields and tokenization.

Store API credentials in a Secret Store, isolate credentials per
Merchant Account, support rotation and prevent secret leakage in logs.

## 10. Suggested data model

-   `payment_providers`;
-   `payment_provider_accounts`;
-   `payment_provider_capabilities`;
-   `payment_connectors`;
-   `payment_routing_policies`;
-   `payment_orders`;
-   `payment_attempts`;
-   `payment_transactions`;
-   `payment_refunds`;
-   `payment_payouts`;
-   `payment_disputes`;
-   `payment_webhook_events`;
-   `payment_events`;
-   `payment_reconciliations`;
-   `payment_provider_health`;
-   `payment_provider_bindings`.

## 11. Go implementation layout

``` text
trading/payment/
  domain/
  service/
  order/
  attempt/
  transaction/
  refund/
  payout/
  dispute/
  provider/
    adapter/
    connector/
    routing/
  webhook/
    receiver/
    verifier/
    normalizer/
    processor/
  state/
    mapper/
    transition/
  credential/
    store/
    rotation/
  reconciliation/
    provider/
    matching/
    discrepancy/
```

Start as a modular Go service. Webhook receivers, connector executors
and reconciliation workers may be separated later for scale or
isolation.

## 12. Deferred decisions

Provider-specific capabilities, merchant eligibility, country/currency
coverage, connector error taxonomy, webhook retention, routing weights,
failover rules and PSP contract interpretation must be configured and
validated per provider.
