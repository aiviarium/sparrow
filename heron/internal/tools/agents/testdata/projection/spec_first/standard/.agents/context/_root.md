# Payments svc

Agent export of Payments svc: start at [INDEX.md](INDEX.md).

Payments and refunds for a small shop.

## Sections

### section payments: Payments

In [payments.md](payments.md): Customers pay for an order.

### section refunds: Refunds

In [refunds.md](refunds.md): Customers get money back for a captured payment.

### section shared: Shared

In [shared.md](shared.md): Both services keep one clock.

### section checkout: Checkout

In [checkout.md](checkout.md): The page where a customer pays.

### section audit: Audit

In [audit.md](audit.md): Every money movement is recorded.

## Specification

### rule ledger_note

must: The system must keep the ledger append-only.

## Notes

### project in 

- path: .

### project payments_svc

- path: ./services/payments
- implements: `[payments, shared]`

### project refunds_svc

- path: ./services/refunds
- implements: `[shared, refunds]`

### project web

- path: ./web
- implements: `[checkout]`
- paths: `{ checkout.receipts = "src/receipts/**" }`

### project ops

- path: ./ops
- implements: `[audit]`

### project ledger

- path: ./vendor/ledger
- implements: `[payments]`

### skill charge_money

Change how an order is charged.

- refs: [payments](payments.md#payments)
- level: `Guidance.strict`
- trigger `changing_charge`: changing how an order is charged
- procedure `steps`: 1. Read the payment flow. 2. Change the charge.
- verify `tests_pass`: the payments' callers pass
