# Context pack: Returns (`returns`)

One part of Shop's agent export, in full: [the index](../INDEX.md) maps the rest.

How a shopper sends an order back.

## Specification

### rule returns.return_window

may: The system may return an order within 30 days of its delivery.

### rule returns.refund_paid

must: The system must refund a returned order in full.
