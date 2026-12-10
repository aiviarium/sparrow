package bridge

import (
	"strings"
	"unicode"

	"github.com/aiviarium/sparrow/go/cbor"
	"github.com/aiviarium/sparrow/go/schema"
	"github.com/aiviarium/sparrow/go/value"
)

// Descriptions of sparrow.views.descriptions, as the documents a bridge
// writes carry them. A description that doesn't have its shape is absent.

// Text reads a description annotation that is text: sparrow.title,
// sparrow.doc.
func Text(a schema.Annotations, key string) string {
	s, _ := decode(a, key).(string)
	return s
}

// Title is what a renderer shows for a definition: its `sparrow.title`, or
// else its name in words (sparrow.views.descriptions.title).
func Title(a schema.Annotations, name string) string {
	if s := Text(a, "sparrow.title"); s != "" {
		return s
	}
	return NameInWords(name)
}

// NameInWords splits a name at `_`, `-` and `.`, before an upper-case letter
// that follows a lower-case letter or a digit, and before one that is
// followed by a lower-case letter and follows an upper-case one: "getParcel"
// is "Get parcel" and "HTTPServer" "Http server"
// (sparrow.views.descriptions.name_in_words).
func NameInWords(name string) string {
	words := nameWords(name)
	if len(words) > 0 {
		first := []rune(words[0])
		first[0] = unicode.ToUpper(first[0])
		words[0] = string(first)
	}
	return strings.Join(words, " ")
}

// nameWords splits a name into its lower-case words, as NameInWords does.
func nameWords(name string) []string {
	var words []string
	var word []rune
	flush := func() {
		if len(word) > 0 {
			words = append(words, strings.ToLower(string(word)))
			word = word[:0]
		}
	}
	rs := []rune(name)
	for i, r := range rs {
		switch {
		case r == '_' || r == '-' || r == '.':
			flush()
			continue
		case unicode.IsUpper(r) && len(word) > 0:
			prev := word[len(word)-1]
			if unicode.IsLower(prev) || unicode.IsDigit(prev) ||
				unicode.IsUpper(prev) && i+1 < len(rs) && unicode.IsLower(rs[i+1]) {
				flush()
			}
		}
		word = append(word, r)
	}
	flush()
	return words
}

// Example is a call of a method as `sparrow.examples` lists it. Input and
// Output are JSON-form text with Sparrow's names, empty where left out.
type Example struct{ Name, Input, Output, Error string }

// Examples reads a method's `sparrow.examples`; an entry that isn't a map of
// texts is left out.
func Examples(a schema.Annotations) []Example {
	l, _ := decode(a, "sparrow.examples").([]any)
	var out []Example
	for _, e := range l {
		m, ok := e.(cbor.Map)
		if !ok {
			continue
		}
		var ex Example
		for k, dst := range map[string]*string{"name": &ex.Name, "input": &ex.Input, "output": &ex.Output, "error": &ex.Error} {
			if v, has := m.Get(k); has && v != nil {
				if *dst, ok = v.(string); !ok {
					break
				}
			}
		}
		if ok {
			out = append(out, ex)
		}
	}
	return out
}

// SchemaKey is a type's name among the schemas of an OpenAPI or OpenRPC
// document: `<facet>.<Type>`, the facet's `/` written `_`.
func SchemaKey(facet, typ string) string { return strings.ReplaceAll(facet, "/", "_") + "." + typ }

// Info returns the title and the version of a document that describes a
// schema's facets.
func Info(sc *schema.Schema) (title, version string) {
	if title, version = sc.Name, sc.Version; title == "" {
		title = "Sparrow hub"
	}
	if version == "" {
		version = "1"
	}
	return title, version
}

// ExampleValue reads the text of an example, in Sparrow's names, as a value
// of type t of facet f, and writes it with the names of `to`; a stream's
// example is the list of its items. It is false for no text or text that
// doesn't read.
func ExampleValue(f *schema.Facet, to *value.JSON, t schema.TypeRef, stream bool, text string) (any, bool) {
	if text == "" {
		return nil, false
	}
	if stream {
		t = schema.TypeRef{Kind: schema.RefList, Elem: &t}
	}
	j, err := DecodeJSON([]byte(text))
	if err != nil {
		return nil, false
	}
	v, err := value.NewJSON(f, "").Read(t, j)
	if err != nil {
		return nil, false
	}
	return to.Write(t, v), true
}

func decode(a schema.Annotations, key string) any {
	raw, ok := a[key]
	if !ok {
		return nil
	}
	v, _ := cbor.Decode(raw, cbor.Options{})
	return v
}
