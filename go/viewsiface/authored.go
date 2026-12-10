package viewsiface

import (
	"regexp"

	"github.com/aiviarium/sparrow/go/cbor"
	"github.com/aiviarium/sparrow/go/schema"
)

// maxAuthored is the most the annotation may take in its encoding
// (sparrow.views.serving.annotation.authored_annotation).
const maxAuthored = 64 << 10

// viewName is the grammar of a view name: empty for the main view, otherwise
// as a facet name (sparrow.views.model.view_name).
var viewName = regexp.MustCompile(`^([a-z0-9-]+(\.[a-z0-9-]+)*)?$`)

// ValidName reports whether s is a view name (sparrow.views.model.view_name).
func ValidName(s string) bool { return viewName.MatchString(s) }

// Authored reads the authored views of a facet's annotations
// (sparrow.views.serving.authored_views): each view's encoding by its name.
// It is nil where the facet authors none: the annotation is absent, is text
// that names a views provider, or is malformed, which counts as absent
// (sparrow.views.serving.annotation.malformed_annotation).
func Authored(ann schema.Annotations) map[string]cbor.Raw {
	raw := ann[Annotation]
	if len(raw) > maxAuthored {
		return nil
	}
	d := cbor.NewDecoder(raw)
	out := map[string]cbor.Raw{}
	err := readMap(d, func(name string) error {
		r, err := d.Raw()
		if err != nil {
			return err
		}
		if _, err = Decode(r); err != nil || !viewName.MatchString(name) {
			return errMalformed
		}
		out[name] = append(cbor.Raw(nil), r...)
		return nil
	})
	if err != nil || !d.Done() {
		return nil
	}
	return out
}

// AuthoredAnnotation encodes views by name as the value of the annotation
// "sparrow.views" of a facet.
func AuthoredAnnotation(views map[string]*View) (cbor.Raw, error) {
	names := make([]string, 0, len(views))
	for n := range views {
		names = append(names, n)
	}
	cbor.SortTextKeys(names)
	b := cbor.AppendMapHead(nil, len(names))
	for _, n := range names {
		r, err := Encode(views[n])
		if err != nil {
			return nil, err
		}
		b = append(cbor.AppendText(b, n), r...)
	}
	return b, nil
}
