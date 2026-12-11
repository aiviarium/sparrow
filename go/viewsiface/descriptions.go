package viewsiface

import (
	"errors"
	"math"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"github.com/aiviarium/sparrow/go/cbor"
	"github.com/aiviarium/sparrow/go/names"
	"github.com/aiviarium/sparrow/go/schema"
)

// The description annotations of a definition (sparrow.views.descriptions),
// read as the description_annotations format gives their shapes. A
// description that doesn't have its shape counts as absent
// (sparrow.views.descriptions.malformed_descriptions).
const (
	AnnotationTitle       = "sparrow.title"
	AnnotationDoc         = "sparrow.doc"
	AnnotationIcon        = "sparrow.icon"
	AnnotationExamples    = "sparrow.examples"
	AnnotationConstraints = "sparrow.constraints"
	AnnotationRole        = "sparrow.role"
	AnnotationTone        = "sparrow.tone"
	AnnotationUnit        = "sparrow.unit"
	AnnotationMediaType   = "sparrow.media_type"
	AnnotationEffect      = "sparrow.effect"
	AnnotationRef         = "sparrow.ref"
	AnnotationCategory    = "sparrow.category"
)

// NameInWords splits a name into words (sparrow.views.descriptions.name_in_words):
// at `_`, `-` and `.`, before an upper-case letter after a lower-case letter or
// a digit, and before an upper-case letter that a lower-case one follows and
// an upper-case one precedes. The words are in lower case, the first letter of
// the first upper-cased, and joined by spaces.
func NameInWords(name string) string {
	rs := []rune(name)
	var words []string
	var cur []rune
	end := func() {
		if len(cur) > 0 {
			words = append(words, strings.ToLower(string(cur)))
			cur = nil
		}
	}
	for i, r := range rs {
		if r == '_' || r == '-' || r == '.' {
			end()
			continue
		}
		if unicode.IsUpper(r) && len(cur) > 0 {
			prev := cur[len(cur)-1]
			if unicode.IsLower(prev) || unicode.IsDigit(prev) ||
				(unicode.IsUpper(prev) && i+1 < len(rs) && unicode.IsLower(rs[i+1])) {
				end()
			}
		}
		cur = append(cur, r)
	}
	end()
	out := strings.Join(words, " ")
	if out == "" {
		return ""
	}
	first := []rune(out)
	first[0] = unicode.ToUpper(first[0])
	return string(first)
}

// Title is the title of a definition (sparrow.views.descriptions.title): its
// sparrow.title, or else its name in words. For an enum value, name is the
// sigil's name without the enum's name and the dot; a facet's listed name is
// shown as it is, so it needs no Title.
func Title(ann schema.Annotations, name string) string {
	if t := textOf(ann, AnnotationTitle); t != "" {
		return t
	}
	return NameInWords(name)
}

// Doc is the CommonMark description of a definition, or "".
func Doc(ann schema.Annotations) string { return textOf(ann, AnnotationDoc) }

// IconName is the name of a Lucide icon, or "".
func IconName(ann schema.Annotations) string { return textOf(ann, AnnotationIcon) }

// Category is the category a facet is grouped in, or "".
func Category(ann schema.Annotations) string { return textOf(ann, AnnotationCategory) }

// Unit is the UCUM unit of a number, or "".
func Unit(ann schema.Annotations) string { return textOf(ann, AnnotationUnit) }

// MediaType is the media type of a text or bytes, or "".
func MediaType(ann schema.Annotations) string { return textOf(ann, AnnotationMediaType) }

// ToneName is the name of the tone of an enum value or a variant, one of
// neutral, info, positive, caution and critical, or "" where there is none
// (sparrow.views.descriptions.tones: without one it's neutral).
func ToneName(ann schema.Annotations) string {
	if t := textOf(ann, AnnotationTone); slices.Contains(ToneNames, t) {
		return t
	}
	return ""
}

// ToneNames are the tones.
var ToneNames = []string{"neutral", "info", "positive", "caution", "critical"}

func textOf(ann schema.Annotations, key string) string {
	d := cbor.NewDecoder(ann[key])
	s, err := d.Text()
	if err != nil || !d.Done() {
		return ""
	}
	return s
}

// Example is a call of a method, as sparrow.examples lists it. Values are the
// text of the JSON form.
type Example struct {
	Name   string `json:"name,omitempty"`
	Input  string `json:"input,omitempty"`
	Output string `json:"output,omitempty"`
	Error  string `json:"error,omitempty"`
}

// Examples reads sparrow.examples of a method; nil when it is absent or
// malformed.
func Examples(ann schema.Annotations) []Example {
	raw, ok := ann[AnnotationExamples]
	if !ok {
		return nil
	}
	d := cbor.NewDecoder(raw)
	n, err := d.ArrayHead()
	if err != nil {
		return nil
	}
	out := make([]Example, 0, n)
	for i := 0; i < n; i++ {
		var e Example
		if err := readMap(d, func(key string) error {
			dst := map[string]*string{"name": &e.Name, "input": &e.Input, "output": &e.Output, "error": &e.Error}[key]
			if dst == nil {
				return d.Skip()
			}
			var err error
			*dst, err = d.Text()
			return err
		}); err != nil {
			return nil
		}
		out = append(out, e)
	}
	if !d.Done() {
		return nil
	}
	return out
}

// Constraints say what the values of a field or an alias must be. Min and Max
// are decimal text; a pointer is nil where the constraint is left out.
type Constraints struct {
	Min       *string `json:"min,omitempty"`
	Max       *string `json:"max,omitempty"`
	MinLength *uint64 `json:"minLength,omitempty"`
	MaxLength *uint64 `json:"maxLength,omitempty"`
	Pattern   *string `json:"pattern,omitempty"`
	MinItems  *uint64 `json:"minItems,omitempty"`
	MaxItems  *uint64 `json:"maxItems,omitempty"`
	Format    *string `json:"format,omitempty"` // email, uri, date, time, password, multiline, host or hex
}

// ConstraintsOf reads sparrow.constraints of a field or an alias; nil when it
// is absent or malformed.
func ConstraintsOf(ann schema.Annotations) *Constraints {
	raw, ok := ann[AnnotationConstraints]
	if !ok {
		return nil
	}
	d := cbor.NewDecoder(raw)
	var c Constraints
	err := readMap(d, func(key string) (err error) {
		switch key {
		case "min":
			c.Min, err = bound(d)
		case "max":
			c.Max, err = bound(d)
		case "minLength":
			c.MinLength, err = count(d)
		case "maxLength":
			c.MaxLength, err = count(d)
		case "minItems":
			c.MinItems, err = count(d)
		case "maxItems":
			c.MaxItems, err = count(d)
		case "pattern":
			c.Pattern, err = word(d)
		case "format":
			c.Format, err = word(d)
			if err == nil && !Formats[*c.Format] {
				err = errMalformed
			}
		default:
			err = d.Skip()
		}
		return err
	})
	if err != nil || !d.Done() {
		return nil
	}
	return &c
}

var errMalformed = errors.New("viewsiface: malformed description")

// Formats are the formats a constraint may give a string
// (sparrow.views.descriptions.constraints).
var Formats = map[string]bool{"email": true, "uri": true, "date": true, "time": true, "password": true, "multiline": true, "host": true, "hex": true}

// BytesFormats are the formats that say how a person reads and types bytes
// (sparrow.views.descriptions.constraints.constraint_formats).
var BytesFormats = map[string]bool{"password": true, "multiline": true, "hex": true}

// Ref is the thing of another facet a key names, as `sparrow.ref` gives it
// (sparrow.views.descriptions.references): the facet that keeps it, by its
// name as the view's own facet is named, the name of its view of one and,
// for one of several, how its keys start.
type Ref struct {
	Facet  string `json:"facet"`
	View   string `json:"view"`
	Prefix string `json:"prefix,omitempty"`
}

// FieldRefs is the sparrow.ref of a field or a variant, or else of the alias
// it is of, through optionals and aliases
// (sparrow.views.descriptions.references.reference).
func FieldRefs(types map[uint64]*schema.TypeDef, f *schema.Field) []Ref {
	if r := RefsOf(f.Annotations); r != nil {
		return r
	}
	t := f.Type
	for i := 0; i < 64; i++ {
		if t.Kind == schema.RefOptional {
			t = *t.Elem
			continue
		}
		td := types[t.ID]
		if t.Kind != schema.RefNamed || td == nil || td.Kind != schema.KindAlias {
			return nil
		}
		if r := RefsOf(td.Annotations); r != nil {
			return r
		}
		t = td.Target
	}
	return nil
}

// RefsOf reads sparrow.ref of a field, a variant or an alias: one Ref, or a
// list of them in which every one but the last has a prefix; nil where it is
// absent or malformed, or names a facet or a view outside their grammars
// (sparrow.views.descriptions.references.ref_types).
func RefsOf(ann schema.Annotations) []Ref {
	raw, ok := ann[AnnotationRef]
	if !ok {
		return nil
	}
	d := cbor.NewDecoder(raw)
	n, list := 1, false
	if m, err := d.PeekMajor(); err == nil && m == cbor.MajorArray {
		list = true
		if n, err = d.ArrayHead(); err != nil || n == 0 {
			return nil
		}
	}
	out := make([]Ref, 0, n)
	for i := 0; i < n; i++ {
		r, ok := readRef(d)
		if !ok || list && i < n-1 && r.Prefix == "" {
			return nil
		}
		out = append(out, r)
	}
	if !d.Done() {
		return nil
	}
	return out
}

func readRef(d *cbor.Decoder) (Ref, bool) {
	var r Ref
	n := 0
	err := readMap(d, func(key string) (err error) {
		switch key {
		case "facet":
			r.Facet, err = d.Text()
			n++
		case "view":
			r.View, err = d.Text()
			n++
		case "prefix":
			r.Prefix, err = d.Text()
		default:
			err = d.Skip()
		}
		return err
	})
	return r, err == nil && n == 2 && names.IsNodeID(r.Facet) && ValidName(r.View)
}

func count(d *cbor.Decoder) (*uint64, error) {
	n, err := d.Uint()
	return &n, err
}

func word(d *cbor.Decoder) (*string, error) {
	s, err := d.Text()
	return &s, err
}

// bound reads a number as decimal text: an integer, or the text of a finite number.
func bound(d *cbor.Decoder) (*string, error) {
	if m, err := d.PeekMajor(); err != nil {
		return nil, err
	} else if m != cbor.MajorText {
		i, err := d.Int()
		s := strconv.FormatInt(i, 10)
		return &s, err
	}
	s, err := word(d)
	if err == nil {
		if f, perr := strconv.ParseFloat(*s, 64); perr != nil || math.IsNaN(f) || math.IsInf(f, 0) {
			err = errMalformed
		}
	}
	return s, err
}

// readMap reads a map with text keys, calling entry to read the value of each.
func readMap(d *cbor.Decoder, entry func(key string) error) error {
	n, err := d.MapHead()
	if err != nil {
		return err
	}
	for i := 0; i < n; i++ {
		key, err := d.Text()
		if err != nil {
			return err
		}
		if err := entry(key); err != nil {
			return err
		}
	}
	return nil
}
