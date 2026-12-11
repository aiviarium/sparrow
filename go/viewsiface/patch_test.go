package viewsiface

import (
	"reflect"
	"slices"
	"testing"
)

// apply is a renderer's reading of a patch of a body
// (sparrow.views.state.patches), enough to check Changes.
func apply(body []Element, p []Patch) []Element {
	at := func(id string) int {
		return slices.IndexFunc(body, func(e Element) bool { return e.Common().ID == id })
	}
	for _, x := range p {
		switch x.Tag {
		case PatchRemove:
			body = slices.Delete(body, at(x.Remove), at(x.Remove)+1)
		case PatchReplace:
			body[at(x.Replace.Common().ID)] = x.Replace
		case PatchInsert:
			i := len(body)
			if x.Insert.Before != "" {
				i = at(x.Insert.Before)
			}
			body = slices.Insert(body, i, x.Insert.Elements...)
		}
	}
	return body
}

func TestChanges(t *testing.T) {
	txt := func(id, s string) Element { return El(Text{Common: Common{ID: id}, Text: s}) }
	old := &View{Title: "T", Body: []Element{txt("a", "1"), txt("b", "2"), txt("c", "3")}}
	if _, changed := Changes(old, old); changed {
		t.Fatal("an equal view is a change")
	}
	for _, c := range []struct {
		name  string
		new   *View
		patch []Patch
	}{
		{"one changed, one gone, two new", &View{Title: "T", Body: []Element{txt("x", "0"), txt("a", "1"), txt("c", "9"), txt("y", "4"), txt("z", "5")}},
			[]Patch{{Tag: PatchRemove, Remove: "b"}, {Tag: PatchReplace, Replace: txt("c", "9")},
				{Tag: PatchInsert, Insert: Insert{Before: "a", Elements: []Element{txt("x", "0")}}},
				{Tag: PatchInsert, Insert: Insert{Elements: []Element{txt("y", "4"), txt("z", "5")}}}}},
		{"a new title", &View{Title: "U", Body: old.Body}, nil},
		{"an element without an id", &View{Title: "T", Body: []Element{txt("a", "1"), txt("", "2")}}, nil},
		{"two of one id", &View{Title: "T", Body: []Element{txt("a", "1"), txt("a", "2")}}, nil},
		{"reordered", &View{Title: "T", Body: []Element{txt("b", "2"), txt("a", "1"), txt("c", "3")}}, nil},
	} {
		u, changed := Changes(old, c.new)
		switch {
		case !changed:
			t.Errorf("%s: no change", c.name)
		case c.patch == nil && (u.Tag != UpdateView || !reflect.DeepEqual(u.View, *c.new)):
			t.Errorf("%s: %+v, want the view whole", c.name, u.Tag)
		case c.patch != nil && (u.Tag != UpdatePatch || !reflect.DeepEqual(u.Patch, c.patch)):
			t.Errorf("%s: patch %+v", c.name, u.Patch)
		case c.patch != nil && !reflect.DeepEqual(apply(slices.Clone(old.Body), u.Patch), c.new.Body):
			t.Errorf("%s: the patch doesn't give the new body", c.name)
		}
	}
}
