package bind_test

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/aiviarium/sparrow/go/lang/bind"
	"github.com/aiviarium/sparrow/go/lang/check"
	_ "github.com/aiviarium/sparrow/go/lang/internal/stdtest"
	"github.com/aiviarium/sparrow/go/lang/resolve"
)

func TestParcelsBindings(t *testing.T) {
	id, _ := resolve.Canonical(filepath.Join("..", "..", "..", "heron", "examples", "parcels", "index.heron"))
	res := check.NewSession().Check(id)
	if res.Diags.HasErrors() {
		t.Fatalf("parcels doesn't check: %v", res.Diags)
	}
	set := bind.All(res.Tree, res.Checker)
	var b strings.Builder
	for _, x := range set.Bindings {
		fmt.Fprintf(&b, "%s %s %s all=%v servers=%v\n", x.Name(), x.Transport, x.Kind, x.AllCalls, x.Servers())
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
		"parcels_http http http.binding all=false servers=[https://parcels.example.com]",
		"get_parcel get /parcels/:id [] implicit=false [tenant=header(Tenant)]",
		"parcels_grpc proto proto.service all=true",
		"upload_scans   [] implicit=true",
		". field id 1",
		". reserved Parcel 4",
		". code InvalidAddress INVALID_ARGUMENT",
		"parcels_sparrow sparrow sparrow.service",
		"get_parcel method  [idempotent]",
		"watch_parcel method  [shared]",
		". gateway  /sparrow/call",
		". sigil InvalidAddress ",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in\n%s", want, got)
		}
	}
}
