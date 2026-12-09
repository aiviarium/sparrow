package agentsetup

import (
	"strings"
	"testing"
)

func TestCheckLinksBroken(t *testing.T) {
	err := CheckLinks([]File{
		{Path: SkillsOut + "/do-thing/SKILL.md", Content: []byte("[step](references/missing.md)\n")},
	}, SkillsOut)
	if err == nil || !strings.Contains(err.Error(), "SKILL.md") || !strings.Contains(err.Error(), "references/missing.md") {
		t.Fatalf("broken link: %v", err)
	}
}

func TestCheckLinksValid(t *testing.T) {
	err := CheckLinks([]File{
		{Path: SkillsOut + "/do-thing/SKILL.md", Content: []byte("[step](references/one.md)\n")},
		{Path: SkillsOut + "/do-thing/references/one.md", Content: []byte("[back](../SKILL.md)\n")},
	}, SkillsOut)
	if err != nil {
		t.Fatal(err)
	}
}

func TestCheckLinksCursorRule(t *testing.T) {
	err := CheckLinks([]File{
		{Path: SkillsOut + "/do-thing/SKILL.md", Content: []byte("[step](references/one.md)\n")},
		{Path: SkillsOut + "/do-thing/references/one.md", Content: []byte("body\n")},
		{Path: ".cursor/rules/heron-do-thing.mdc", Content: []byte("[step](.agents/skills/do-thing/references/gone.md)\n")},
	}, SkillsOut)
	if err == nil || !strings.Contains(err.Error(), "heron-do-thing.mdc") {
		t.Fatalf("cursor rule link: %v", err)
	}
}
