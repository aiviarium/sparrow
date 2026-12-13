package viewsiface

import (
	"reflect"
	"strings"
)

// Core reports whether an element's variant is a core element, which every
// renderer supports (sparrow.views.model.enhancements.core_element).
func Core(tag uint64) bool {
	switch tag {
	case ElementText, ElementShow, ElementInput, ElementAction, ElementForm, ElementLink, ElementStack:
		return true
	}
	return false
}

// Capability reports whether name is the name of a variant of Element
// (sparrow.views.model.enhancements.capability): each variant's field of
// Element is its name, capitalized.
func Capability(name string) bool {
	if name == "" || strings.ToLower(name) != name {
		return false
	}
	_, ok := reflect.TypeFor[Element]().FieldByName(strings.ToUpper(name[:1]) + name[1:])
	return ok && name != "tag"
}

// Portable reports whether a stack's body is a portable baseline: not empty,
// and of core elements however deep, a nested stack's body included and its
// enhancements not (sparrow.views.model.enhancements.portable_baseline).
func Portable(s *Stack) bool { return len(s.Body) > 0 && core(s.Body) }

func core(es []Element) bool {
	ok := true
	walk(es, func(x any) bool {
		switch x := x.(type) {
		case *Element:
			ok = ok && Core(x.Tag)
		case *Stack:
			ok = ok && len(x.Body) > 0 && core(x.Body)
			return false
		}
		return ok
	})
	return ok
}

// known reports whether every element es holds, however deep, is of a variant
// this version knows.
func known(es []Element) bool {
	ok := true
	walk(es, func(x any) bool {
		if e, is := x.(*Element); is && e.Variant() == nil {
			ok = false
		}
		return ok
	})
	return ok
}
