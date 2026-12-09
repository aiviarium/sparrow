package agentsetup

import (
	"strings"
	"testing"
)

func TestSetEntryKeepsOrderAndOtherKeys(t *testing.T) {
	old := []byte("{\n  \"zeta\": 1,\n  \"mcpServers\": {\n    \"other\": {\n      \"command\": \"x\"\n    }\n  },\n  \"alpha\": true\n}\n")
	entry := ObjectValue("command", StringValue("heron"), "args", ArrayValue([]string{"mcp"}))
	got, err := SetEntry(old, []string{"mcpServers", "heron"}, entry)
	if err != nil {
		t.Fatal(err)
	}
	text := string(got)
	for _, want := range []string{"\"zeta\": 1", "\"alpha\": true", "\"other\"", "\"heron\"", "\"command\": \"heron\""} {
		if !strings.Contains(text, want) {
			t.Errorf("missing %q in:\n%s", want, text)
		}
	}
	if strings.Index(text, "\"zeta\"") > strings.Index(text, "\"mcpServers\"") || strings.Index(text, "\"mcpServers\"") > strings.Index(text, "\"alpha\"") {
		t.Errorf("key order changed:\n%s", text)
	}
	if !strings.Contains(text, "\n    \"heron\": {") || !strings.Contains(text, "\n      \"command\": \"heron\"") {
		t.Errorf("indentation isn't two spaces per level:\n%s", text)
	}
}

func TestSetEntryReplacesOnlyHeron(t *testing.T) {
	old := []byte(`{"mcpServers":{"heron":{"command":"old","args":["x"]},"other":{"command":"keep"}}}`)
	entry := ObjectValue("command", StringValue("heron"), "args", ArrayValue([]string{"mcp"}))
	got, err := SetEntry(old, []string{"mcpServers", "heron"}, entry)
	if err != nil {
		t.Fatal(err)
	}
	text := string(got)
	if strings.Contains(text, "old") || !strings.Contains(text, "\"other\"") || !strings.Contains(text, "\"keep\"") {
		t.Errorf("unexpected rewrite:\n%s", text)
	}
}

func TestSetEntryOpencodeNested(t *testing.T) {
	entry := ObjectValue("type", StringValue("local"), "command", ArrayValue([]string{"heron", "mcp"}))
	got, err := SetEntry(nil, []string{"mcp", "servers", "heron"}, entry)
	if err != nil {
		t.Fatal(err)
	}
	text := string(got)
	for _, want := range []string{"\"mcp\"", "\"servers\"", "\"heron\"", "\"type\": \"local\""} {
		if !strings.Contains(text, want) {
			t.Errorf("missing %q in:\n%s", want, text)
		}
	}
}

func TestSetEntryInvalidJSON(t *testing.T) {
	_, err := SetEntry([]byte("{\n  \"a\": }"), []string{"mcpServers", "heron"}, ObjectValue("command", StringValue("heron")))
	if err == nil || !strings.Contains(err.Error(), "byte") {
		t.Fatalf("invalid JSON error %v", err)
	}
}
