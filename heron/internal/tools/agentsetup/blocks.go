package agentsetup

import (
	"bytes"
	"fmt"
	"strings"
)

// The marker lines of a managed block.
const (
	mdBegin   = "<!-- heron:begin -->"
	mdEnd     = "<!-- heron:end -->"
	tomlBegin = "# heron:begin"
	tomlEnd   = "# heron:end"
)

// markers returns the begin and end markers of a block.
func markers(toml bool) (string, string) {
	if toml {
		return tomlBegin, tomlEnd
	}
	return mdBegin, mdEnd
}

// block wraps body in the markers and ends it with a newline.
func block(body string, toml bool) []byte {
	begin, end := markers(toml)
	if body != "" && !strings.HasSuffix(body, "\n") {
		body += "\n"
	}
	return []byte(begin + "\n" + body + end + "\n")
}

// BlockBody returns the content between a file's block markers, without
// the markers, and whether the file has a block.
func BlockBody(content []byte, toml bool) ([]byte, bool) {
	begin, end := markers(toml)
	_, _, from, to, ok := findBlock(content, begin, end)
	if !ok {
		return nil, false
	}
	return content[from:to], true
}

// ReplaceBlock replaces content's managed block with block. A missing file
// gets the block alone. A file without a block gets it appended after one
// blank line, or put first when first is set. Everything outside the block
// is kept byte for byte.
func ReplaceBlock(content, block []byte, toml, first bool) ([]byte, error) {
	begin, end := markers(toml)
	from, to, _, _, ok := findBlock(content, begin, end)
	if ok {
		out := make([]byte, 0, len(content)-(to-from)+len(block))
		out = append(out, content[:from]...)
		out = append(out, block...)
		out = append(out, content[to:]...)
		return out, nil
	}
	if hasMarker(content, begin) || hasMarker(content, end) {
		return nil, fmt.Errorf("a marker is present without its matching block")
	}
	if len(content) == 0 {
		return block, nil
	}
	if first {
		out := make([]byte, 0, len(block)+1+len(content))
		out = append(out, block...)
		out = append(out, '\n')
		out = append(out, content...)
		return out, nil
	}
	out := make([]byte, 0, len(content)+1+len(block))
	out = append(out, content...)
	if !bytes.HasSuffix(out, []byte("\n")) {
		out = append(out, '\n')
	}
	out = append(out, '\n')
	out = append(out, block...)
	return out, nil
}

// RemoveBlock returns content without its managed block, keeping every
// other byte. Content without a block is returned unchanged.
func RemoveBlock(content []byte, toml bool) []byte {
	begin, end := markers(toml)
	from, to, _, _, ok := findBlock(content, begin, end)
	if !ok {
		return content
	}
	out := make([]byte, 0, len(content)-(to-from))
	out = append(out, content[:from]...)
	out = append(out, content[to:]...)
	return out
}

// findBlock returns the byte range of the whole block including its marker
// lines, the range of its body, and whether both markers are present in
// order.
func findBlock(content []byte, begin, end string) (start, stop, bodyFrom, bodyTo int, ok bool) {
	lines := splitLines(content)
	beginStart, body := -1, -1
	for _, l := range lines {
		text := strings.TrimSpace(l.text)
		if beginStart < 0 {
			if text == begin {
				beginStart = l.start
				body = l.end
			}
			continue
		}
		if text == end {
			return beginStart, l.end, body, l.start, true
		}
	}
	return 0, 0, 0, 0, false
}

// hasMarker reports whether a line is the marker.
func hasMarker(content []byte, marker string) bool {
	for _, l := range splitLines(content) {
		if strings.TrimSpace(l.text) == marker {
			return true
		}
	}
	return false
}

type textLine struct {
	start, end int
	text       string
}

// splitLines returns each line with its byte range, the range including the
// newline.
func splitLines(content []byte) []textLine {
	var out []textLine
	for start := 0; start < len(content); {
		i := bytes.IndexByte(content[start:], '\n')
		end := len(content)
		if i >= 0 {
			end = start + i + 1
		}
		text := strings.TrimRight(string(content[start:end]), "\r\n")
		out = append(out, textLine{start: start, end: end, text: text})
		start = end
	}
	return out
}
