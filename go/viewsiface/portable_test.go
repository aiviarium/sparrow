package viewsiface

import (
	"testing"

	"github.com/aiviarium/sparrow/go/schema"
)

// A tab and a pane are filtered whole, their actions as their body
// (sparrow.views.serving.authored_served.allowed_elements).
func TestServedTabActions(t *testing.T) {
	text := El(Text{Text: "t"})
	del := El(Action{Command: Command{Call: &Call{Method: 3}}})
	v := &View{Body: []Element{El(Tabs{Tabs: []Section{{Title: "a", Actions: []Element{del}, Body: []Element{text}}}})}}
	got := Served(machines(), v, useOnly).Body[0].Tabs.Tabs
	if len(got) != 1 || len(got[0].Actions) != 0 || len(got[0].Body) != 1 {
		t.Fatalf("served %+v", got)
	}
	v.Body[0].Tabs.Tabs[0].Actions = []Element{del}
	if got := Served(machines(), v, func(*schema.Method) bool { return true }).Body[0].Tabs.Tabs; len(got[0].Actions) != 1 {
		t.Fatalf("served to a manager %+v", got)
	}
}

// A baseline's nested stack draws something in core too: its body is not
// empty, whatever enhancements it has (sparrow.views.model.enhancements.portable_baseline).
func TestPortableNestedEmpty(t *testing.T) {
	text := El(Text{Text: "t"})
	for _, body := range [][]Element{
		{text, El(Stack{Body: []Element{}})},
		{El(Stack{Body: []Element{El(Stack{})}})},
	} {
		if Portable(&Stack{Body: body}) {
			t.Errorf("Portable(%+v)", body)
		}
	}
}
