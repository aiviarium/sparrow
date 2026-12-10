package bridge

import (
	"strings"
	"unicode"

	"github.com/aiviarium/sparrow/go/cbor"
	"github.com/aiviarium/sparrow/go/schema"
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
	if len(words) > 0 {
		first := []rune(words[0])
		first[0] = unicode.ToUpper(first[0])
		words[0] = string(first)
	}
	return strings.Join(words, " ")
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

func decode(a schema.Annotations, key string) any {
	raw, ok := a[key]
	if !ok {
		return nil
	}
	v, _ := cbor.Decode(raw, cbor.Options{})
	return v
}
