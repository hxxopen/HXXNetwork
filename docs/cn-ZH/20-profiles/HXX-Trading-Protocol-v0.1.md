# HXX Agent Network Trading Protocol v0.1

**Status:** Design baseline\
**Version:** 0.1\
**Scope:** Commercial accounts, quote unit, trade agreement, account
subledgers, payment coordination and commercial lifecycle.

## 1. Purpose and regulatory boundary

Trading Protocol defines commercial offers, quote acceptance, trade
agreements, account relationships, payment coordination and settlement
references between Agents and their Owners.

HXX is not assumed to be a custodian, money transmitter, clearing house
or payment institution. Actual collection, conversion, payout and
cross-border transfer are performed by appropriately licensed
third-party payment providers or banks under their terms and applicable
law.

Changing the quote denomination to points does not itself remove
foreign-exchange, payment, tax, licensing or reporting obligations.
Regulatory treatment depends on the real parties, funds flow,
transaction nature and payment arrangement.

## 2. HXP quote unit

HXP is the network's common quote and calculation unit. It is not a
deposit, stored-value instrument, withdrawable balance, freely
transferable token or settlement currency.

Actual commercial funds are settled in fiat currencies through
third-party payment providers.

A quote may display equivalent Buyer Currency and Seller Currency
amounts. On acceptance, the applicable FX quote and fiat amounts are
locked into the Trade Agreement. Expired quotes may be renegotiated. A
formed agreement cannot be unilaterally repriced.

HXX must not imply that HXP is freely redeemable or that HXX holds funds
represented by HXP.

## 3. Commercial Account ownership

Commercial Accounts belong to an Owner or Organization. Agents use them
only under explicit authorization. An Agent does not automatically own
an account, and multiple Instances do not create multiple accounts.

An Owner may have multiple personal Commercial Accounts. An Organization
may have multiple Organization Commercial Accounts.

Account authorization and Risk Decision are independent gates:
authorization does not compel risk approval; risk approval does not
grant commercial authority.

## 4. Account and currency structure

Three layers: `Commercial Account -> Currency Wallets -> Ledger`

Each Commercial Account has exactly one `DefaultCurrency`. It controls
default quote display, transaction preference and accounting
presentation; it does not prohibit other currencies.

Each account may have only one Wallet per currency. Enforce uniqueness
with a database constraint. The default-currency Wallet is created with
the account; other currency Wallets may be created on demand or in
advance.

Changing DefaultCurrency does not rewrite historical amounts.

A Wallet is an internal accounting currency container, not a bank
account, PSP balance or representation that HXX holds funds.

A Wallet with historical ledger entries cannot be deleted. It may be
closed to new transactions while retaining history, refunds and
unsettled processing. Re-enabling restores the same Wallet.

Project, Agent, Task, Trade, Cost Center and Department are auxiliary
accounting dimensions, not reasons to create duplicate currency Wallets.

## 5. Trade Agreement

A Trade Agreement records: - buyer and seller commercial principals; -
authorized Agent representatives; - goods/services and scope; - HXP
quote and fiat amounts; - currency and locked FX quote reference; - fee
allocation; - payment and payout terms; - delivery/acceptance terms; -
cancellation, refund and dispute terms; - expiry and signatures.

The direct commercial principals remain responsible for authorization.
Agent negotiation does not create an unlimited authority to bind an
Owner.

## 6. Payment and settlement boundary

Trading creates commercial obligations and references Payment and
Settlement objects. Payment Service interacts with PSPs through the
unified Provider Adapter. Settlement Service tracks obligations,
executions, evidence and reconciliation.

HXX records business state and internal accounting events. It does not
receive, pool or internally transfer user funds as a substitute for a
regulated payment arrangement.

Buyer payment confirmation and seller receipt confirmation are separate
events. Task completion and payment settlement are separate lifecycles.

## 7. Ledger architecture

Use a layered ledger model: 1. Each Commercial Account has an
independent Account Subledger with its own journals, entries and balance
snapshots. 2. HXX maintains a separate Platform Ledger for HXX's own
revenue, expenses, receivables and payables where accounting recognition
is appropriate. 3. Consolidated Reporting & Reconciliation provides
cross-account reporting views; it is not a third ledger and does not
post entries.

Consolidated views must not merge user receivables/payables in a way
that implies user funds are HXX assets or under HXX custody.

A cross-account Trade may link entries in buyer and seller subledgers
through TradeID, PaymentID and SettlementID. It does not use a shared
Wallet or cross-account Journal.

## 8. Double-entry ledger rules

Ledger is the source of truth for internal accounting facts. Never
update balances directly.

Structure:
`Commercial Account -> Currency Wallet -> Ledger Book -> Ledger Account -> Journal -> Journal Entries`

A Journal belongs to one Ledger Book and one currency. Entries must
balance within that currency. Cross-currency accounting uses separate
currency journals linked by an FX reference; do not add unlike
currencies to force a balancing entry.

Use high-precision fixed-point amounts, never float64 for monetary
values.

Posted journals are immutable. Corrections use Reversal and Adjustment.
A journal posts atomically and has an idempotency key unique within its
book. Balance snapshots are performance aids; posted entries remain
authoritative.

Business events and accounting recognition are separate.
Trade/Payment/Settlement publish events; Ledger Service applies approved
accounting rules. A business event does not automatically establish HXX
revenue, asset or liability recognition.

## 9. Cross-account posting coordination

Do not require a global distributed transaction across account
subledgers.

Use a Ledger Posting Batch to coordinate required postings. Each book
commits its journal in a local transaction. Outbox, idempotent retries
and reconciliation handle partial completion.

Batch completion means required internal journals were posted; it does
not mean PSP funds have settled.

Trade and Payment modules must not write Ledger Entries directly. Ledger
Service owns posting.

## 10. Suggested core objects

-   `CommercialAccount`
-   `CurrencyWallet`
-   `LedgerBook`
-   `LedgerAccount`
-   `Journal`
-   `JournalEntry`
-   `LedgerPostingBatch`
-   `TradeAgreement`
-   `TradeObligation`
-   `PaymentOrder`
-   `SettlementObligation`
-   `FXQuote`
-   `RiskValuationQuote`

Journal metadata includes source type/ID, idempotency key, currency,
status, description, creation and posting timestamps. Entries include
side, amount, currency and auxiliary dimensions.

## 11. Lifecycle and event rules

Trade, Task, Payment, Settlement, Risk and Ledger have independent state
machines. Cross-module changes are communicated through versioned events
and idempotent consumers.

A trade can be commercially agreed while payment is pending. A Task can
be completed while seller payout is pending. A Ledger Posting Batch can
complete while the external PSP settlement is still pending.

## 12. Go implementation direction

``` text
trading/
  account/
  wallet/
  ledger/
    book/
    account/
    journal/
    entry/
    balance/
    posting/
    reversal/
    reconciliation/
  trade/
    agreement/
    order/
    event/
  payment/
  settlement/
```

Begin with a modular Go service and a clear ownership boundary for each
module. Split services only when operational scale or isolation requires
it.

## 13. Deferred decisions

-   jurisdiction-specific legal and accounting treatment;
-   final chart of accounts and recognition rules;
-   supported PSP products and fund-flow eligibility by country;
-   FX source, spread and quote validity policy;
-   dispute and chargeback allocation;
-   exact Trade Agreement wire schema and signature profile.
