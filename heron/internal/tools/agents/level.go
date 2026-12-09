package agents

import (
	"fmt"
	"strings"

	"github.com/aiviarium/sparrow/heron/internal/core/project"
	"github.com/aiviarium/sparrow/heron/internal/core/resolve"
	"github.com/aiviarium/sparrow/heron/internal/core/types"
)

// Level is a guidance level, from the least to the most.
type Level int

const (
	Minimal Level = iota
	Standard
	Strict
	Max
)

var levelNames = []string{"minimal", "standard", "strict", "max"}

// String is the level's name, as the command line and the spec write it.
func (l Level) String() string {
	if l < Minimal || l > Max {
		return "unknown"
	}
	return levelNames[l]
}

// ParseLevel reads a level by its enum member name.
func ParseLevel(name string) (Level, error) {
	for i, n := range levelNames {
		if name == n {
			return Level(i), nil
		}
	}
	return Standard, fmt.Errorf("unknown level %q; levels: %s", name, strings.Join(levelNames, ", "))
}

// TreeLevel is the tree's `skills.level`, or standard.
func TreeLevel(t *resolve.Tree) Level {
	n := t.Root.Child("skills")
	if n == nil {
		return Standard
	}
	if l, ok := fieldLevel(n.Child("level")); ok {
		return l
	}
	return Standard
}

// TreeOut is the tree's `skills.out`, or `.agents/skills`.
func TreeOut(t *resolve.Tree) string {
	n := t.Root.Child("skills")
	if n != nil {
		if out := n.Child("out"); out != nil && out.Value != nil {
			if s, ok := resolve.StringValue(out.Value.Syntax()); ok && strings.TrimSpace(s) != "" {
				return strings.TrimSpace(s)
			}
		}
	}
	return ".agents/skills"
}

// SkillLevel is a skill's own `level` argument, and whether it sets one.
func SkillLevel(c *types.Checker, skill *resolve.Node) (Level, bool) {
	e := project.KindArg(c, skill, "level")
	if e == nil {
		return Standard, false
	}
	text := strings.TrimSpace(e.Syntax().Text())
	if i := strings.LastIndexByte(text, '.'); i >= 0 {
		text = text[i+1:]
	}
	if l, err := ParseLevel(text); err == nil {
		return l, true
	}
	return Standard, false
}

// EffectiveLevel is the level a skill is written at: the flag, else the
// skill's own level, else the tree's, else standard.
func EffectiveLevel(t *resolve.Tree, c *types.Checker, skill *resolve.Node, flag string) (Level, error) {
	if flag != "" {
		return ParseLevel(flag)
	}
	if l, ok := SkillLevel(c, skill); ok {
		return l, nil
	}
	return TreeLevel(t), nil
}

func fieldLevel(n *resolve.Node) (Level, bool) {
	if n == nil || n.Value == nil {
		return Standard, false
	}
	text := strings.TrimSpace(n.Value.Syntax().Text())
	if i := strings.LastIndexByte(text, '.'); i >= 0 {
		text = text[i+1:]
	}
	if l, err := ParseLevel(text); err == nil {
		return l, true
	}
	return Standard, false
}
