// Command viewjson writes the views a facet authors in their JSON form, by
// name, as a renderer reads them: from the facet document `heron generate
// sparrow` writes. scripts/pages runs it for the examples it serves.
//
//	go run ./viewjson FACET.sparrow > views.json
package main

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/aiviarium/sparrow/go/schema"
	"github.com/aiviarium/sparrow/go/value"
	"github.com/aiviarium/sparrow/go/viewsiface"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "viewjson:", err)
		os.Exit(1)
	}
}

func run() error {
	if len(os.Args) != 2 {
		return fmt.Errorf("usage: viewjson FACET.sparrow")
	}
	doc, err := os.ReadFile(os.Args[1])
	if err != nil {
		return err
	}
	f, err := schema.DecodeFacet(doc)
	if err != nil {
		return err
	}
	views := viewsiface.Facet(schema.FirstFreeFacetID)
	codec, err := value.New(views)
	if err != nil {
		return err
	}
	out := map[string]any{}
	for name, raw := range viewsiface.Authored(f.Annotations) {
		v, err := codec.Decode(schema.Named(viewsiface.TypeView), raw)
		if err != nil {
			return fmt.Errorf("view %q: %w", name, err)
		}
		out[name] = value.ToJSON(views, schema.Named(viewsiface.TypeView), v)
	}
	if len(out) == 0 {
		return fmt.Errorf("%s authors no views", os.Args[1])
	}
	b, err := json.MarshalIndent(out, "", "  ")
	if err != nil {
		return err
	}
	_, err = os.Stdout.Write(append(b, '\n'))
	return err
}
