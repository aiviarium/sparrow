package query

import (
	"strings"

	"github.com/aiviarium/sparrow/heron/internal/core/project"
	"github.com/aiviarium/sparrow/heron/internal/core/resolve"
	"github.com/aiviarium/sparrow/heron/internal/tools/docs"
)

// container reports whether a node reads as a context pack: a feature, a
// part or a section.
func (e *Engine) container(n *resolve.Node) bool {
	switch project.KindPath(e.res.Checker, n) {
	case "spec.feature", "spec.part", "doc.section":
		return true
	}
	return project.KindPath(e.res.Checker, n) == "" && n.Shape == resolve.ShapeScoped
}

// markdown is a node as the agent export writes it: the context pack of a
// feature, part or section, and the export's lines for any other node.
func (e *Engine) markdown(n *resolve.Node) (string, error) {
	id := e.stableID(n)
	files, err := docs.Agents(e.res.Tree, e.res.Checker, docs.AgentOptions{Packs: []string{id}})
	if err != nil {
		return "", err
	}
	want := "packs/" + id + ".md"
	for _, f := range files {
		if f.Path != want {
			continue
		}
		if e.container(n) {
			return string(f.Content), nil
		}
		// A context pack of one node begins with its title and the
		// export's navigation; the node's own lines follow.
		body := string(f.Content)
		for i := 0; i < 2; i++ {
			if at := strings.Index(body, "\n\n"); at >= 0 {
				body = body[at+2:]
			}
		}
		return body, nil
	}
	// The node isn't in the agent export's own nodes; read its prose.
	return e.proseText(n), nil
}

// checklist is a rule's exact list to compare an implementation against:
// its strength, each condition and each example, one line each.
func (e *Engine) checklist(n *resolve.Node) []string {
	var out []string
	add := func(kind string, text string) {
		text = strings.Join(strings.Fields(text), " ")
		if text != "" {
			out = append(out, kind+": "+text)
		}
	}
	for _, c := range n.Children {
		k := project.KindPath(e.res.Checker, c)
		switch k {
		case "spec.must", "spec.should", "spec.may", "spec.must_not", "spec.should_not":
			add(strings.TrimPrefix(k, "spec."), nodeProse(c))
		case "spec.when", "spec.while", "spec.if", "spec.then", "spec.instead":
			add(strings.TrimPrefix(k, "spec."), nodeProse(c))
		case "spec.example":
			add("example", nodeProse(c))
		}
	}
	return out
}
