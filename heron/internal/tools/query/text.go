package query

import (
	"fmt"
	"strings"
)

// Text is the compact rendering of a search result.
func (o SearchOut) Text() string {
	if len(o.Hits) == 0 {
		return "no hits"
	}
	var b strings.Builder
	for _, h := range o.Hits {
		fmt.Fprintf(&b, "%s  %s  %s  %s:%d:%d\n", h.ID, h.Kind, h.Title, h.File, h.Line, h.Pos)
	}
	if o.NextCursor != "" {
		b.WriteString("next_cursor: " + o.NextCursor + "\n")
	}
	return strings.TrimRight(b.String(), "\n")
}

// Text is the compact rendering of a node: its Markdown, then its
// references and checklist.
func (o ReadOut) Text() string {
	var b strings.Builder
	b.WriteString(o.Markdown)
	if len(o.Refs) > 0 {
		b.WriteString("\nrefs: " + joinRefs(o.Refs) + "\n")
	}
	if len(o.ReferencedBy) > 0 {
		b.WriteString("referenced_by: " + joinRefs(o.ReferencedBy) + "\n")
	}
	if len(o.Checklist) > 0 {
		b.WriteString("checklist:\n")
		for _, line := range o.Checklist {
			b.WriteString("- " + line + "\n")
		}
	}
	return strings.TrimRight(b.String(), "\n")
}

// Text is the compact rendering of a check.
func (o CheckOut) Text() string {
	if len(o.Diagnostics) == 0 {
		return "no diagnostics"
	}
	var b strings.Builder
	for _, d := range o.Diagnostics {
		fmt.Fprintf(&b, "%s:%d:%d: %s: %s [%s]\n", d.File, d.Line, d.Col, d.Severity, d.Message, d.Code)
	}
	if o.NextCursor != "" {
		b.WriteString("next_cursor: " + o.NextCursor + "\n")
	}
	return strings.TrimRight(b.String(), "\n")
}

// Text is the compact rendering of a term.
func (o TermOut) Text() string {
	head := o.Term
	if len(o.Aliases) > 0 {
		head += " (also: " + strings.Join(o.Aliases, ", ") + ")"
	}
	return head + ": " + o.Definition
}

// Text is the compact rendering of an impact.
func (o ImpactOut) Text() string {
	var b strings.Builder
	groups := []struct {
		name string
		refs []Ref
	}{
		{"referenced_by", o.ReferencedBy},
		{"covered_by", o.CoveredBy},
		{"implemented_by", o.ImplementedBy},
		{"surfaces", o.Surfaces},
	}
	for _, g := range groups {
		b.WriteString(g.name + ":")
		if len(g.refs) == 0 {
			b.WriteString(" none\n")
			continue
		}
		b.WriteString("\n")
		for _, r := range g.refs {
			fmt.Fprintf(&b, "- %s  %s  %s\n", r.ID, r.Kind, r.Title)
		}
	}
	return strings.TrimRight(b.String(), "\n")
}

func joinRefs(refs []Ref) string {
	var out []string
	for _, r := range refs {
		out = append(out, r.ID)
	}
	return strings.Join(out, ", ")
}

// Text is the compact rendering of a workflow answer: one line per step, or
// each workflow's name and description.
func (o WorkflowOut) Text() string {
	var b strings.Builder
	if o.Plan != nil {
		for _, s := range o.Plan.Steps {
			b.WriteString(s.ID + " (" + s.Kind)
			if s.Role != "" {
				b.WriteString(", " + s.Role)
			}
			b.WriteString("): " + s.Text + "\n")
		}
		return strings.TrimRight(b.String(), "\n")
	}
	for _, w := range o.Workflows {
		b.WriteString(w.Name + ": " + w.Description + "\n")
	}
	return strings.TrimRight(b.String(), "\n")
}
