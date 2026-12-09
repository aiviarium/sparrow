# Refunds (`refunds`)

Agent export of Payments svc: start at [INDEX.md](INDEX.md).

Customers get money back for a captured payment.

## Specification

### rule refunds.late_rejected

must: If a refund arrives more than 30 days after capture, the system must reject the request.

### rule refunds.partial_allowed

must: The system must allow a partial refund.
