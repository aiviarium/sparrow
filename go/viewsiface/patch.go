package viewsiface

import (
	"bytes"
	"slices"

	"github.com/aiviarium/sparrow/go/schema"
)

var elementType = schema.Named(66)

// Changes is what the hub sends for a view that changed from old, the view
// it sent last, to new (sparrow.views.serving.hub_facet.view_patch): false
// where they are equal, a patch where only their bodies differ and every
// element of both has an id that is unique in its body, the ids they share
// standing in the same order, and the new view whole otherwise.
func Changes(old, new *View) (ViewUpdate, bool) {
	whole := ViewUpdate{Tag: UpdateView, View: *new}
	a, errA := Encode(old)
	b, errB := Encode(new)
	if errA != nil || errB != nil {
		return whole, true
	}
	if bytes.Equal(a, b) {
		return ViewUpdate{}, false
	}
	o, n := *old, *new
	o.Body, n.Body = nil, nil
	a, _ = Encode(&o)
	if b, _ = Encode(&n); !bytes.Equal(a, b) {
		return whole, true
	}
	oldIDs, newIDs := bodyIDs(old.Body), bodyIDs(new.Body)
	if oldIDs == nil || newIDs == nil {
		return whole, true
	}
	var shared []string
	for _, id := range newIDs {
		if slices.Contains(oldIDs, id) {
			shared = append(shared, id)
		}
	}
	if !slices.Equal(shared, slices.DeleteFunc(slices.Clone(oldIDs), func(id string) bool { return !slices.Contains(newIDs, id) })) {
		return whole, true
	}
	var p []Patch
	for _, id := range oldIDs {
		if !slices.Contains(newIDs, id) {
			p = append(p, Patch{Tag: PatchRemove, Remove: id})
		}
	}
	for i, id := range newIDs {
		if j := slices.Index(oldIDs, id); j >= 0 && !sameElement(old.Body[j], new.Body[i]) {
			p = append(p, Patch{Tag: PatchReplace, Replace: new.Body[i]})
		}
	}
	for i := 0; i < len(newIDs); {
		if slices.Contains(oldIDs, newIDs[i]) {
			i++
			continue
		}
		j := i
		for j < len(newIDs) && !slices.Contains(oldIDs, newIDs[j]) {
			j++
		}
		in := Insert{Elements: slices.Clone(new.Body[i:j])}
		if j < len(newIDs) {
			in.Before = newIDs[j]
		}
		p = append(p, Patch{Tag: PatchInsert, Insert: in})
		i = j
	}
	return ViewUpdate{Tag: UpdatePatch, Patch: p}, true
}

// bodyIDs is the ids of a body's elements, nil where one has none or two
// share one.
func bodyIDs(body []Element) []string {
	ids := make([]string, 0, len(body))
	for i := range body {
		c := body[i].Common()
		if c == nil || c.ID == "" || slices.Contains(ids, c.ID) {
			return nil
		}
		ids = append(ids, c.ID)
	}
	return ids
}

func sameElement(a, b Element) bool {
	x, errX := codec().Encode(elementType, valueOf(a))
	y, errY := codec().Encode(elementType, valueOf(b))
	return errX == nil && errY == nil && bytes.Equal(x, y)
}
