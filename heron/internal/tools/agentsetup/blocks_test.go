package agentsetup

import (
	"strings"
	"testing"
)

func TestReplaceBlockMarkdown(t *testing.T) {
	old := []byte("# Title\n\nBefore.\n\n<!-- heron:begin -->\nold body\n<!-- heron:end -->\n\nAfter.\n")
	got, err := ReplaceBlock(old, block("new body\n", false), false, false)
	if err != nil {
		t.Fatal(err)
	}
	want := "# Title\n\nBefore.\n\n<!-- heron:begin -->\nnew body\n<!-- heron:end -->\n\nAfter.\n"
	if string(got) != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestReplaceBlockKeepsTheRest(t *testing.T) {
	old := []byte("before\r\n<!-- heron:begin -->\r\nold\r\n<!-- heron:end -->\r\nafter\r\n")
	got, err := ReplaceBlock(old, block("new\n", false), false, false)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(got), "before\r\n") || !strings.HasSuffix(string(got), "after\r\n") {
		t.Errorf("content outside the block changed: %q", got)
	}
	if !strings.Contains(string(got), "new") || strings.Contains(string(got), "old") {
		t.Errorf("block wasn't replaced: %q", got)
	}
}

func TestReplaceBlockAppends(t *testing.T) {
	old := []byte("Some text.")
	got, err := ReplaceBlock(old, block("body\n", false), false, false)
	if err != nil {
		t.Fatal(err)
	}
	want := "Some text.\n\n<!-- heron:begin -->\nbody\n<!-- heron:end -->\n"
	if string(got) != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestReplaceBlockClaudeFirst(t *testing.T) {
	old := []byte("Some text.\n")
	got, err := ReplaceBlock(old, block("@AGENTS.md\n", false), false, true)
	if err != nil {
		t.Fatal(err)
	}
	want := "<!-- heron:begin -->\n@AGENTS.md\n<!-- heron:end -->\n\nSome text.\n"
	if string(got) != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestReplaceBlockTOML(t *testing.T) {
	old := []byte("model = \"x\"\n\n# heron:begin\nold\n# heron:end\n")
	got, err := ReplaceBlock(old, block("[mcp_servers.heron]\ncommand = \"heron\"\n", true), true, false)
	if err != nil {
		t.Fatal(err)
	}
	want := "model = \"x\"\n\n# heron:begin\n[mcp_servers.heron]\ncommand = \"heron\"\n# heron:end\n"
	if string(got) != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestReplaceBlockTOMLAppends(t *testing.T) {
	old := []byte("model = \"x\"\n")
	got, err := ReplaceBlock(old, block("[mcp_servers.heron]\ncommand = \"heron\"\n", true), true, false)
	if err != nil {
		t.Fatal(err)
	}
	want := "model = \"x\"\n\n# heron:begin\n[mcp_servers.heron]\ncommand = \"heron\"\n# heron:end\n"
	if string(got) != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestReplaceBlockMissingEnd(t *testing.T) {
	old := []byte("<!-- heron:begin -->\nbody\n")
	if _, err := ReplaceBlock(old, block("new\n", false), false, false); err == nil {
		t.Fatal("a begin without an end was accepted")
	}
}

func TestBlockBody(t *testing.T) {
	content := []byte("x\n<!-- heron:begin -->\nline\n<!-- heron:end -->\ny\n")
	body, ok := BlockBody(content, false)
	if !ok || string(body) != "line\n" {
		t.Errorf("body %q, ok %v", body, ok)
	}
}
