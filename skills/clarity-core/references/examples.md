# Clarity Examples

Use this file when you need concrete examples of valid Clarity documents.

## Small Pure-Like Example

```clarity
module Math

function safeDivide(a: Int, b: Int) -> Int
  intent:
    Divide a by b when b is not zero.

  requires:
    b != 0

  effects:
    none

  failure:
    DivisionByZero when b == 0

  flow:
    if b == 0:
      fail DivisionByZero
    divide operands
    return quotient

  implementation:
    if b == 0:
      fail DivisionByZero

    return a / b
```

## Business Logic Example

```clarity
module Billing.InvoiceIssue

import Billing.Types.*
import Billing.Repositories.Orders
import Billing.Repositories.Invoices
import Billing.Services.Pricing
external AuditLog, audit logging capability provided by the platform

type IssueInvoiceInput = struct {
  orderId: OrderId
}

function issueInvoice(input: IssueInvoiceInput) -> Invoice
  intent:
    Create one invoice for one completed order.

  assumes:
    input.orderId != null

  requires:
    Orders.exists(input.orderId)
    Orders.status(input.orderId) == Completed
    !Invoices.existsFor(input.orderId)

  effects:
    write Invoices
    append AuditLog

  failure:
    OrderNotFound when !Orders.exists(input.orderId)
    InvalidOrderState when Orders.status(input.orderId) != Completed
    DuplicateInvoice when Invoices.existsFor(input.orderId)

  flow:
    if order does not exist:
      fail OrderNotFound
    if order is not completed:
      fail InvalidOrderState
    if invoice already exists:
      fail DuplicateInvoice
    load order
    calculate total
    create invoice
    persist invoice
    append audit log
    return invoice

  implementation:
    let order = Orders.find(input.orderId)
    if order == null:
      fail OrderNotFound

    if order.status != Completed:
      fail InvalidOrderState

    if Invoices.existsFor(input.orderId):
      fail DuplicateInvoice

    let total = Pricing.calculate(order.items, order.discounts)
    let invoice = Invoice.create(input.orderId, total)

    Invoices.save(invoice)
    AuditLog.append("invoice.created", input.orderId)

    return invoice
```

## App Structure Example

For app-shaped examples, include entrypoints and visible architecture boundaries.

- CLI: `main`, command dispatch, app/domain/infra
- Frontend: ui/app/infra
- Backend: api/app/domain/infra

See the repository examples under:

- `examples/todo-cli`
- `examples/todo-frontend`
- `examples/todo-backend`
