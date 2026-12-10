package agents_test

import (
	"testing"

	"github.com/aiviarium/sparrow/heron/internal/tools/agents"
)

// setupOnly is a tree with no spec: projects, their tasks and a command.
var setupOnly = projectCase{
	name: "setup_only",
	files: map[string]string{"index.heron": `import("std/impl@1", "std/process@1")

| Ledger tools for a small shop.

/// Builds every program.
build: task<command> do {
  run("go", args = ["build", "./..."])
}

project(".") {
  /// Runs the unit tests.
  unit_tests: task<check> do {
    run("go", args = ["test", "./..."])
  }
}

web: project("./web") {
  /// Lints the web client.
  lint_web: task<check> do {
    run("pnpm", args = ["lint"])
  }
}
`},
	runs: []projectRun{{name: "standard", input: agents.Input{Level: "standard", Entry: "index.heron"}}},
}

func TestProjectionSetupOnly(t *testing.T) {
	goldenProjection(t, setupOnly)
	tr, res, _ := tree(t, setupOnly.files)
	out, err := agents.Project(agents.Input{Tree: tr, Checker: res.Checker})
	if err != nil {
		t.Fatal(err)
	}
	if len(out.Files) != 1 || out.Files[0].Path != agents.RootRulesPath {
		t.Errorf("a tree without a spec writes the root rules alone: %v", out.Files)
	}
}

// specFirst is a spec with features of several priorities, and projects
// that implement them: one alone, two together, a narrowed subtree, an
// external one and one whose folder holds a hand-written file.
var specFirst = projectCase{
	name: "spec_first",
	files: map[string]string{"index.heron": `import("std/doc@2", "std/agents@2", "std/impl@1", "std/process@1", "std/site@2", "std/spec@3")

| Payments and refunds for a small shop.

payments: feature {
  | Customers pay for an order.

  charge: term {{ Taking an order's money from the customer's card. It happens once per order. }}

  paid_once: goal<high> {{ An order is paid exactly once. }}

  fast_checkout: quality(measure = "Checkout finishes in under two seconds.") {{ Checkout is fast. }}

  charge_once: rule<critical> {
    when {{ a customer pays an order }}
    must {{ [charge](#payments.charge) the order at most once }}
    rationale {{ A double charge costs the customer money. }}
    example {{ two clicks on Pay charge once }}
  }

  receipt_sent: rule<high> {
    must {{ send a receipt after a payment }}
  }

  retry_failed: rule {
    must {{ retry a failed charge once }}
  }

  quiet_logs: rule<low> {
    must_not {{ log a card number }}
  }

  guidance {{ Prefer the gateway's idempotency key to your own bookkeeping. }}
}

refunds: feature {
  | Customers get money back for a captured payment.

  late_rejected: rule<high> {
    if {{ a refund arrives more than 30 days after capture }}
    must {{ reject the request }}
  }

  partial_allowed: rule {
    must {{ allow a partial refund }}
  }
}

shared: feature {
  | Both services keep one clock.

  utc_only: rule<high> {
    must {{ store every time as UTC }}
  }
}

checkout: feature {
  | The page where a customer pays.

  one_page: rule<high> {
    must {{ show the whole checkout on one page }}
  }

  receipts: feature {
    | The receipt a customer sees.

    readable: rule {
      must {{ show the total in the customer's currency }}
    }
  }
}

audit: feature<high> {
  | Every money movement is recorded.

  recorded: rule<critical> {
    must {{ record each movement with its time }}
  }
}

ledger_note: rule<critical> {
  must {{ keep the ledger append-only }}
}

project(".") {
  /// Runs every check of the shop.
  all_checks: task<command> do {
    run("make", args = ["check"])
  }
}

payments_svc: project("./services/payments") {
  implements = [payments, shared]

  /// Proves the receipt is sent.
  receipt_checked: task<check>(payments.receipt_sent) do {
    run("go", args = ["test", "./services/payments/..."])
  }

  /// Proves the payments' callers still work.
  callers_pass: task<check>(payments) do {
    run("go", args = ["vet", "./services/payments/..."])
  }
}

refunds_svc: project("./services/refunds") {
  implements = [shared, refunds]

  /// Proves a late refund is rejected.
  late_checked: task<check>(refunds.late_rejected) do {
    run("go", args = ["test", "./services/refunds/..."])
  }
}

web: project("./web") {
  implements = [checkout]
  paths = { checkout.receipts = "src/receipts/**" }
}

ops: project("./ops") {
  implements = [audit]
}

ledger: project<external>("./vendor/ledger") {
  implements = [payments]
}

charge_money: skill(payments, level = Guidance.strict) {
  | Change how an order is charged.

  changing_charge: trigger {{ changing how an order is charged }}

  steps: procedure {{
    1. Read the payment flow.
    2. Change the charge.
  }}

  tests_pass: verify(payments_svc.callers_pass) {{ the payments' callers pass }}
}
`},
	runs: []projectRun{
		{name: "minimal", input: agents.Input{Level: "minimal", Entry: "index.heron",
			Taken: func(p string) bool { return p == "ops/AGENTS.md" }},
			leave: []string{".agents/context/"}},
		{name: "standard", input: agents.Input{Entry: "index.heron", Packs: []string{"payments", "audit"},
			Taken: func(p string) bool { return p == "ops/AGENTS.md" }}},
		{name: "max", input: agents.Input{Level: "max", Entry: "index.heron",
			Taken: func(p string) bool { return p == "ops/AGENTS.md" }},
			leave: []string{".agents/context/"}},
	},
}

func TestProjectionSpecFirst(t *testing.T) { goldenProjection(t, specFirst) }

// splitTree keeps its spec in a sealed package beside the project tree, as
// a tree that imports its spec does.
var splitTree = projectCase{
	name: "split_tree",
	files: map[string]string{
		"spec/index.heron": `import("std/doc@2", "std/spec@3")

@display("Shop")
shop: package(version = "1.2.0", sealed = true) {
  | The shop sells to shoppers and takes their payment.

  checkout: feature<high> {
    | How a shopper pays for an order.

    total_shown: rule<high> {
      must {{ show the order's total before payment }}
    }
  }

  returns: feature {
    | How a shopper sends an order back.

    return_window: rule {
      may {{ return an order within 30 days of its delivery }}
    }

    refund_paid: rule<critical> {
      must {{ refund a returned order in full }}
    }
  }
}
`,
		"index.heron": `import("std/impl@1", "std/process@1", "./spec/")

| The shop app.

returns_app: project("./app") {
  implements = [shop.returns]

  /// Proves a returned order is refunded.
  refund_checked: task<check>(shop.returns.refund_paid) do {
    run("go", args = ["test", "./app/..."])
  }
}
`},
	runs: []projectRun{
		{name: "minimal", input: agents.Input{Level: "minimal", Entry: "index.heron"}, leave: []string{".agents/context/"}},
		{name: "standard", input: agents.Input{Level: "standard", Entry: "index.heron"}},
		{name: "max", input: agents.Input{Level: "max", Entry: "index.heron"}, leave: []string{".agents/context/"}},
	},
}

func TestProjectionSplitTree(t *testing.T) { goldenProjection(t, splitTree) }

// rootProject is a tree whose root project implements its spec: a rule one
// project implements is in the root rules when that project is the root.
var rootProject = projectCase{
	name: "root_project",
	files: map[string]string{"index.heron": `import("std/doc@2", "std/impl@1", "std/spec@3")

| A single program.

shop: feature {
  | The shop's area.

  open: rule<high> {
    must {{ keep the shop open }}
  }

  closed: rule {
    must {{ close at night }}
  }
}

project(".") {
  implements = [shop]
}
`},
	runs: []projectRun{{name: "standard", input: agents.Input{Entry: "index.heron"}}},
}

func TestProjectionRootProject(t *testing.T) { goldenProjection(t, rootProject) }
