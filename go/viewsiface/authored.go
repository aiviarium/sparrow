package viewsiface

import (
	"regexp"

	"github.com/aiviarium/sparrow/go/assets"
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

// View assets (sparrow.views.serving.view_assets): a facet's static views as
// assets of the kind AssetKind, whose bytes are one encoded View.
const (
	// AssetKind is the kind of a view asset.
	AssetKind = "sparrow.view"
	// AssetMediaType is the media type of its entry.
	AssetMediaType = "application/cbor"
	// MaxAsset is the most a view asset may take.
	MaxAsset = 1 << 20
)

// AssetEntry is the manifest entry of a view asset: name is the view's name,
// left out of the entry for the main view, and b its encoding.
func AssetEntry(name string, b []byte) assets.Entry {
	return assets.Entry{Hash: assets.Hash(b), Kind: AssetKind, MediaType: AssetMediaType, Size: uint64(len(b)), Name: name}
}

// AssetViews returns the view assets of a valid manifest by view name: the
// first usable entry of each name, where an entry is usable when it has the
// media type and size and the name of a view asset
// (sparrow.views.serving.view_assets.unusable_entry and one_namespace).
func AssetViews(m *assets.Manifest) map[string]assets.Entry {
	out := map[string]assets.Entry{}
	for _, e := range m.Assets {
		if e.Kind != AssetKind || e.MediaType != AssetMediaType || e.Size > MaxAsset || !ValidName(e.Name) {
			continue
		}
		if _, ok := out[e.Name]; !ok {
			out[e.Name] = e
		}
	}
	return out
}

// The kinds of code a facet brings (sparrow.views.code), with the media type
// of each.
const (
	WebKind        = "sparrow.web"
	WebMediaType   = "text/html"
	ModuleKind     = "sparrow.module"
	ModuleMedia    = "text/javascript"
	codeHostsField = "hosts"
)

// Code is a code asset of a manifest: its entry, and for a module the hosts
// its meta names.
type Code struct {
	assets.Entry
	Hosts []string
}

// CodeAssets returns the code assets of a valid manifest in its order: each
// sparrow.web entry of the media type and a view name, the first of each
// name, and each sparrow.module entry of its media type, both at most
// assets.MaxAsset.
func CodeAssets(m *assets.Manifest) []Code {
	var out []Code
	named := map[string]bool{}
	for _, e := range m.Assets {
		if e.Size > assets.MaxAsset {
			continue
		}
		switch {
		case e.Kind == WebKind && e.MediaType == WebMediaType && ValidName(e.Name) && e.Name != "" && !named[e.Name]:
			named[e.Name] = true
			out = append(out, Code{Entry: e})
		case e.Kind == ModuleKind && e.MediaType == ModuleMedia:
			out = append(out, Code{Entry: e, Hosts: metaTexts(e.Meta, codeHostsField)})
		}
	}
	return out
}

// metaTexts is the texts of a list in an entry's meta under key, none where
// it isn't a list of texts.
func metaTexts(meta []byte, key string) []string {
	if meta == nil {
		return nil
	}
	d := cbor.NewDecoder(meta)
	n, err := d.MapHead()
	if err != nil {
		return nil
	}
	for range n {
		k, err := d.Text()
		if err != nil {
			return nil
		}
		if k != key {
			if d.Skip() != nil {
				return nil
			}
			continue
		}
		c, err := d.ArrayHead()
		if err != nil {
			return nil
		}
		out := make([]string, 0, c)
		for range c {
			s, err := d.Text()
			if err != nil {
				return nil
			}
			out = append(out, s)
		}
		return out
	}
	return nil
}
