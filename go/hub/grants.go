package hub

import (
	"strings"
	"time"

	"github.com/aiviarium/sparrow/go/admin"
	"github.com/aiviarium/sparrow/go/adminiface"
	"github.com/aiviarium/sparrow/go/assets"
	"github.com/aiviarium/sparrow/go/cbor"
	"github.com/aiviarium/sparrow/go/interfacesiface"
	"github.com/aiviarium/sparrow/go/names"
	"github.com/aiviarium/sparrow/go/nodesiface"
	"github.com/aiviarium/sparrow/go/schema"
	"github.com/aiviarium/sparrow/go/viewsiface"
)

// Actor is one acting principal (sparrow.hub.authorization) with the groups its
// credential carries.
type Actor struct {
	Principal string
	Groups    []string
	// LoginSession identifies the login session the credential belongs to
	// (the Web Profile's sid); AuthRefresh must present the same one (sparrow.session.control).
	LoginSession string
	// Expires is when the session's authentication ends (the Web
	// Profile's sexp, sparrow.session.control); zero for credentials that do not expire.
	Expires time.Time
	// ViaPeer is set when the call arrived over a peer link, for both the
	// peer's own principal and the principal it names. It is kept in the
	// call context and copied to the calls a node makes with it, so that
	// no call crosses a second peer link (sparrow.hub.federation).
	ViaPeer bool
}

// hubFacetPrefix starts the names of the hub's own administration facets,
// which it never exports to a peer (sparrow.hub.federation).
const hubFacetPrefix = "sparrow.hub."

// FacetRef describes a facet the hub lists, for grant decisions.
type FacetRef struct {
	ID   uint64 // hub facet ID
	Name string // the name the hub lists it under ("<peer>/<name>" when imported)
	Node string // the owning node, "" for the hub's own facets
	// Imported is set for a facet of a peer hub (sparrow.hub.federation).
	Imported bool
	Def      *schema.Facet
}

// grantIndex holds the grants of the hub's documents. It is immutable: the
// hub builds a new one whenever a document is applied.
type grantIndex struct{ grants []admin.Grant }

func newGrantIndex(gs []admin.Grant) *grantIndex {
	return &grantIndex{grants: append([]admin.Grant(nil), gs...)}
}

func principalMatches(p string, a Actor) bool {
	if p == "*" || p == a.Principal {
		return true
	}
	for _, g := range a.Groups {
		if g == p {
			return true
		}
	}
	return false
}

// level is the highest level among the grants that apply to a on f.
func (x *grantIndex) level(a Actor, f FacetRef) admin.Level {
	best := admin.LevelNone
	for _, g := range x.grants {
		if g.Level <= best || !names.TargetMatches(g.Target, f.Name) || !principalMatches(g.Principal, a) {
			continue
		}
		best = g.Level
	}
	return best
}

// forActor keeps only the grants whose principal is "*", a's principal or
// one of a's groups.
func (x *grantIndex) forActor(a Actor) *grantIndex {
	gs := make([]admin.Grant, 0, 4)
	for _, g := range x.grants {
		if principalMatches(g.Principal, a) {
			gs = append(gs, g)
		}
	}
	return &grantIndex{grants: gs}
}

// MethodLevel returns a method's sparrow.level hint, or "".
func MethodLevel(m *schema.Method) string {
	if m == nil {
		return ""
	}
	raw, ok := m.Annotations[adminiface.LevelAnnotation]
	if !ok {
		return ""
	}
	s, err := cbor.NewDecoder(raw).Text()
	if err != nil {
		return ""
	}
	return s
}

// decider makes the two decisions of sparrow.hub.authorization by the grants of the
// documents and the fixed grants, and by nothing else.
//
// The standard fixed grants are use for everyone on
// sparrow.interfaces, sparrow.nodes, sparrow.views and sparrow.web.assets
// (which answers by what the caller sees), and manage
// for the bootstrap administrators on sparrow.hub.admin and on every slice
// facet. The hub states more for its own facet sparrow.hub.enroll (rule
// own_fixed_grants), when it publishes one: every key principal sees it and
// may call request, the bootstrap administrators have manage, and a
// principal with manage on a slice facet sees it and may call mintToken
// (for that slice, which the method checks).
type decider struct {
	idx       *grantIndex
	bootstrap map[string]bool
	enroll    bool
	// slices are the IDs of the live slices.
	slices []string
}

// controlsSlice reports whether a has manage on the facet of a live slice.
func (d *decider) controlsSlice(a Actor) bool {
	for _, id := range d.slices {
		if d.idx.level(a, FacetRef{Name: adminiface.SliceFacetPrefix + id}) >= admin.LevelManage {
			return true
		}
	}
	return false
}

// fixedLevel is the level the fixed grants give a on f.
func (d *decider) fixedLevel(a Actor, f FacetRef) admin.Level {
	if f.Node != "" || f.Imported {
		return admin.LevelNone
	}
	switch {
	case f.Name == interfacesiface.FacetName, f.Name == nodesiface.FacetName, f.Name == viewsiface.FacetName, f.Name == assets.FacetName:
		return admin.LevelUse
	case f.Name == adminiface.Name || strings.HasPrefix(f.Name, adminiface.SliceFacetPrefix):
		if d.bootstrap[a.Principal] {
			return admin.LevelManage
		}
	case f.Name == EnrollFacetName && d.enroll:
		switch {
		case d.bootstrap[a.Principal]:
			return admin.LevelManage
		case strings.HasPrefix(a.Principal, "key:"), d.controlsSlice(a):
			return admin.LevelView
		}
	}
	return admin.LevelNone
}

// Level is the effective level of a on f.
func (d *decider) Level(a Actor, f FacetRef) admin.Level {
	return max(d.idx.level(a, f), d.fixedLevel(a, f))
}

// For returns a decider that decides as d does for a, from only the grants
// that apply to a.
func (d *decider) For(a Actor) *decider {
	return &decider{idx: d.idx.forActor(a), bootstrap: d.bootstrap, enroll: d.enroll, slices: d.slices}
}

// Visible needs view.
func (d *decider) Visible(a Actor, f FacetRef) bool { return d.Level(a, f) >= admin.LevelView }

// Allowed is only asked for visible facets: it needs manage, or use for a
// method without the annotation "sparrow.level": "manage". A key principal
// may also call request on sparrow.hub.enroll, and a slice's controller
// mintToken.
func (d *decider) Allowed(a Actor, f FacetRef, m *schema.Method) bool {
	need := admin.LevelUse
	if MethodLevel(m) == "manage" {
		need = admin.LevelManage
	}
	lvl := d.Level(a, f)
	if lvl < admin.LevelView {
		return false
	}
	if lvl >= need {
		return true
	}
	if !d.enroll || f.Node != "" || f.Imported || f.Name != EnrollFacetName || m == nil {
		return false
	}
	return (m.Name == "request" && strings.HasPrefix(a.Principal, "key:")) || (m.Name == "mintToken" && d.controlsSlice(a))
}

// DecideByGrants applies the grants alone, with the fixed grants
// (hub.authorization.fixed_grants), to a local facet of a node: the effective
// level, whether the facet is visible and whether the method is allowed. The
// conformance vectors use it.
func DecideByGrants(grants []admin.Grant, a Actor, facet string, m *schema.Method) (lv admin.Level, visible, allowed bool) {
	d := &decider{idx: newGrantIndex(grants)}
	f := FacetRef{Name: facet, Node: facet}
	return d.Level(a, f), d.Visible(a, f), d.Visible(a, f) && d.Allowed(a, f, m)
}
