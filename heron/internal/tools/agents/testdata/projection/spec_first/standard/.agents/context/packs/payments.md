# Context pack: Payments (`payments`)

One part of Payments svc's agent export, in full: [the index](../INDEX.md) maps the rest.

Customers pay for an order.

## Intent

### goal payments.paid_once

An order is paid exactly once.

### quality payments.fast_checkout

Checkout is fast.

- measure: Checkout finishes in under two seconds.

Checkout is fast.

## Specification

### term payments.charge

**charge**: Taking an order's money from the customer's card. It happens once per order.

### rule payments.charge_once

must: When a customer pays an order, the system must [charge](#payments.charge) the order at most once.

- example: two clicks on Pay charge once
- rationale: A double charge costs the customer money.

### rule payments.receipt_sent

must: The system must send a receipt after a payment.

### rule payments.retry_failed

must: The system must retry a failed charge once.

### rule payments.quiet_logs

must_not: The system must not log a card number.

## Notes

### guidance in payments

Prefer the gateway's idempotency key to your own bookkeeping.
