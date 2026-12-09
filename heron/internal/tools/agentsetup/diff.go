package agentsetup

import (
	"fmt"
	"strings"
)

// UnifiedDiff renders a unified diff from old to new, with three lines of
// context and headers `--- a/path` and `+++ b/path`.
func UnifiedDiff(path string, old, new []byte) []byte {
	a := splitDiffLines(old)
	b := splitDiffLines(new)
	ops := diffOps(a, b)
	var out strings.Builder
	fmt.Fprintf(&out, "--- a/%s\n+++ b/%s\n", path, path)
	for _, h := range hunks(ops) {
		oldStart := ops[h.from].oldBefore + 1
		newStart := ops[h.from].newBefore + 1
		oldCount, newCount := 0, 0
		for _, op := range ops[h.from:h.to] {
			if op.kind != '+' {
				oldCount++
			}
			if op.kind != '-' {
				newCount++
			}
		}
		if oldCount == 0 {
			oldStart--
		}
		if newCount == 0 {
			newStart--
		}
		fmt.Fprintf(&out, "@@ -%d,%d +%d,%d @@\n", oldStart, oldCount, newStart, newCount)
		for _, op := range ops[h.from:h.to] {
			switch op.kind {
			case ' ':
				out.WriteString(" ")
			case '-':
				out.WriteString("-")
			case '+':
				out.WriteString("+")
			}
			out.WriteString(op.text)
			out.WriteByte('\n')
		}
	}
	return []byte(out.String())
}

type diffOp struct {
	kind      byte // ' ', '-', '+'
	text      string
	oldBefore int
	newBefore int
}

type hunk struct{ from, to int }

// splitDiffLines splits content into lines without their newline. A final
// newline doesn't make an empty last line.
func splitDiffLines(content []byte) []string {
	if len(content) == 0 {
		return nil
	}
	s := string(content)
	s = strings.TrimSuffix(s, "\n")
	return strings.Split(s, "\n")
}

// diffOps is the longest-common-subsequence script from a to b.
func diffOps(a, b []string) []diffOp {
	n, m := len(a), len(b)
	lcs := make([][]int, n+1)
	for i := range lcs {
		lcs[i] = make([]int, m+1)
	}
	for i := n - 1; i >= 0; i-- {
		for j := m - 1; j >= 0; j-- {
			if a[i] == b[j] {
				lcs[i][j] = lcs[i+1][j+1] + 1
			} else if lcs[i+1][j] >= lcs[i][j+1] {
				lcs[i][j] = lcs[i+1][j]
			} else {
				lcs[i][j] = lcs[i][j+1]
			}
		}
	}
	var ops []diffOp
	i, j := 0, 0
	var oldNo, newNo int
	for i < n || j < m {
		switch {
		case i < n && j < m && a[i] == b[j]:
			ops = append(ops, diffOp{kind: ' ', text: a[i], oldBefore: oldNo, newBefore: newNo})
			i++
			j++
			oldNo++
			newNo++
		case j < m && (i == n || lcs[i][j+1] >= lcs[i+1][j]):
			ops = append(ops, diffOp{kind: '+', text: b[j], oldBefore: oldNo, newBefore: newNo})
			j++
			newNo++
		default:
			ops = append(ops, diffOp{kind: '-', text: a[i], oldBefore: oldNo, newBefore: newNo})
			i++
			oldNo++
		}
	}
	return ops
}

// hunks groups changed ops with three lines of context around them.
func hunks(ops []diffOp) []hunk {
	const context = 3
	var groups [][2]int
	for i, op := range ops {
		if op.kind == ' ' {
			continue
		}
		if len(groups) == 0 || i-groups[len(groups)-1][1] > context*2+1 {
			groups = append(groups, [2]int{i, i})
		} else {
			groups[len(groups)-1][1] = i
		}
	}
	out := make([]hunk, 0, len(groups))
	for _, g := range groups {
		from := g[0] - context
		if from < 0 {
			from = 0
		}
		to := g[1] + 1 + context
		if to > len(ops) {
			to = len(ops)
		}
		out = append(out, hunk{from: from, to: to})
	}
	return out
}
