package rpc_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/aiviarium/sparrow/go/viewsiface"
)

// holds(x) is x != null in the test of an <if> as in any other element, and
// that test is still a Bool (sparrow.views.reactive.typed_bindings).
func TestHoldsInIf(t *testing.T) {
	m := buildOK(t, detailedWith(`detailed: view(name = "detailed") {{
    <state id="picked" type="String?" />
    <if test={holds(picked)}>Picked.<else>Nothing picked.</else></if>
  }}`))
	b := authored(t, m, "detailed").Body
	if len(b) != 2 || b[0].Tag != viewsiface.ElementText || b[1].Tag != viewsiface.ElementText {
		t.Fatalf("body: %s", dump(reflect.ValueOf(b)))
	}
	held := viewsiface.Condition{Tag: viewsiface.ConditionHolds, Holds: state("picked")}
	same(t, "if", b[0].Text.When, &held)
	same(t, "else", b[1].Text.When, &viewsiface.Condition{Tag: viewsiface.ConditionNot, Not: &held})

	for _, c := range [][2]string{
		{`<if test={"yes"}>x</if>`, "expected Bool, got a string"},
		{`<if test={holds(nothing)}>x</if>`, "nothing"},
	} {
		_, res := build(t, map[string]string{"index.spar": detailedWith(`detailed: view(name = "detailed") {{
    <state id="picked" type="String?" />
    ` + c[0] + `
  }}`)})
		if got := diags(res); !strings.Contains(got, c[1]) {
			t.Errorf("%s:\ngot  %q\nwant %q", c[0], got, c[1])
		}
	}
}
