# Payments svc: agent export

The specification of Payments svc for agents, as plain Markdown files written from its Sparrow tree. Read this file first, then open the one file whose summary matches the task.

## What it is

Payments and refunds for a small shop.

## How to read these files

- Each file holds one area of the tree: a feature, a section, a folder, a command or an api, named by its id, as `language.apis.grpc.md`. A file over the size budget of 6000 tokens is split into parts, `<id>.2.md` and on, each linking the next.
- A file opens with its title, its id and its context. Then come its parts, in this order: Sections (the context of each section it holds, or a link to the section's own file), Intent (goals, actors, qualities: why), Specification (rules, terms, use cases, scenarios: what the product guarantees), Contract (errors, commands, ops, types, grammars and examples: the exact surface), Notes (guidance and open questions), and Terms used here (the words it links that other files define). Within a part, nodes are in the order the tree writes them.
- Every node has a heading of its kind and its full id, as `### rule language.apis.grpc.numbering.unique_numbers`. An id is the node's path in the tree, dots between its scopes; it's stable, so search for it to find the node.
- A requirement opens with its strength: must, must_not, should, should_not or may, as RFC 2119 means them. Its conditions read in the order where, while, when, if; `then` says what follows, and `instead` what to do in its place. Its last line links who it binds (by), the goals it serves (serves), the assumptions it relies on (relies on), who asked for it (asked by) and the features it joins beyond its own (joins).
- A link leads to a file and to the id of the node, as `[x](file.md#id)`. A name followed by an id in code isn't in these files.
- Lists marked (derived), such as related and illustrated by, are worked out from references written on other nodes, never written on this one.
- Sizes are approximate tokens: a file's bytes over four.

## Areas

The top areas of the tree. Each area's file ends with the map of the files below it, so any file is two or three links from here.

- [Payments svc](_root.md): Payments and refunds for a small shop. (~364 tokens)
- [Payments](payments.md): Customers pay for an order. (~260 tokens)
- [Refunds](refunds.md): Customers get money back for a captured payment. (~91 tokens)
- [Shared](shared.md): Both services keep one clock. (~52 tokens)
- [Checkout](checkout.md): The page where a customer pays. (~114 tokens)
- [Audit](audit.md): Every money movement is recorded. (~55 tokens)

## Features

The tree by feature: each capability, nested as they nest, with the number of its requirements, those it holds and those that reference it.

- [Payments](payments.md#payments): 4 requirements
- [Refunds](refunds.md#refunds): 2 requirements
- [Shared](shared.md#shared): 1 requirements
- [Checkout](checkout.md#checkout): 1 requirements
  - [Receipts](checkout.receipts.md#checkout.receipts): 1 requirements
- [Audit](audit.md#audit): 1 requirements
