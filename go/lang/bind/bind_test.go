package bind_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/aiviarium/sparrow/go/lang/bind"
	"github.com/aiviarium/sparrow/go/lang/check"
	"github.com/aiviarium/sparrow/go/lang/resolve"
	"github.com/aiviarium/sparrow/go/lang/types"
)

// A facet's named view is one of its statements, beside a view written as
// a map, with the arguments of its kind slot.
func TestNamedViewStmt(t *testing.T) {
	p := filepath.Join(t.TempDir(), "index.spar")
	src := `import("std/sparrow@3", "std/views@1")

notes: service {
  @effect(read)
  list(): call(List(String))
}

notes_facet: sparrow.facet("example.notes") {
  service(notes) {
    list = method<idempotent>()
  }
  view("", {title = "Notes", body = []})
  detail: view(input = String) {
    | Detail.
  }
}
`
	if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	id, _ := resolve.Canonical(p)
	tr := resolve.New(resolve.NewLoader()).Resolve(id)
	c, ds := types.Check(tr)
	if ds.HasErrors() || tr.Diags.HasErrors() {
		t.Fatalf("doesn't check: %v %v", tr.Diags, ds)
	}
	var got []string
	for _, f := range bind.All(tr, c).Facets {
		for _, s := range f.StmtsOf("view") {
			got = append(got, s.Node.Name+":"+s.Args.String(-1, "input"))
		}
	}
	if strings.Join(got, " ") != ":"+" detail:String" {
		t.Errorf("view statements %q", got)
	}
}

func TestParcelsBindings(t *testing.T) {
	id, _ := resolve.Canonical(filepath.Join("..", "..", "..", "heron", "examples", "parcels", "index.spar"))
	res := check.NewSession().Check(id)
	if res.Diags.HasErrors() {
		t.Fatalf("parcels doesn't check: %v", res.Diags)
	}
	set := bind.All(res.Tree, res.Checker)
	var b strings.Builder
	for _, x := range set.Bindings {
		fmt.Fprintf(&b, "%s %s %s only=%v servers=%v\n", x.Name(), x.Transport, x.Kind, x.Only, x.Servers())
		for _, e := range x.Entries {
			var places []string
			for p, pl := range e.Place {
				places = append(places, p+"="+pl.Kind+"("+pl.Args.String(0, "")+")")
			}
			fmt.Fprintf(&b, "  %s %s %s %v implicit=%v %v\n", e.Name, e.Kind, e.Args.String(0, ""), e.Flags, e.Implicit, places)
		}
		for _, s := range x.Stmts {
			target := ""
			if s.Target != nil {
				target = s.Target.Name
			}
			fmt.Fprintf(&b, "  . %s %s %s\n", s.Kind, target, s.Rest.String(0, ""))
		}
	}
	for _, f := range set.Facets {
		fmt.Fprintf(&b, "facet %s %s\n", f.Node.Name, f.Args.String(0, "name"))
		for _, s := range f.Stmts {
			target := ""
			if s.Target != nil {
				target = s.Target.Name
			}
			fmt.Fprintf(&b, "  . %s %s %s\n", s.Kind, target, s.Rest.String(0, ""))
		}
	}
	got := b.String()
	for _, want := range []string{
		"parcels_http http http.binding only=true servers=[https://parcels.example.com]",
		"get_parcel get /parcels/:id [] implicit=false [tenant=header(Tenant)]",
		"parcels_grpc proto proto.service only=false",
		"upload_scans   [] implicit=true",
		". field id 1",
		". reserved Parcel 4",
		". code InvalidAddress INVALID_ARGUMENT",
		"parcels_sparrow sparrow sparrow.service",
		"get_parcel method  [idempotent]",
		"watch_parcel method  [shared]",
		". sigil InvalidAddress ",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in\n%s", want, got)
		}
	}
}
