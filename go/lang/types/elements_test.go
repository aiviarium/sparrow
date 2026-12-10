package types

import "testing"

// A kind whose body is code has no element form.
func TestElementCode(t *testing.T) {
	_, ds := checkDir(t, map[string]string{"index.heron": `import("std/doc@2")

s: section {
  | <task id="t">x</task>
}
`})
	for _, d := range ds {
		if d.Code == "element-code" {
			return
		}
	}
	t.Errorf("no element-code diagnostic: %v", ds)
}
