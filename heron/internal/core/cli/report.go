package cli

import (
	"encoding/xml"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// A run's report, with --report DIR: each task's log in DIR/logs, the JUnit
// files its tools write into DIR/junit (HERON_REPORT_DIR tells them where),
// what they keep for a failure in DIR/artifacts, and a summary in
// DIR/summary.md, on standard error and, under GitHub Actions, in the job's
// step summary, with an error annotation for each failed task and test.
type reporter struct {
	dir    string
	gha    bool
	say    func(string)
	jobs   []*job
	cpus   int
	start  time.Time
	failed []string
}

func newReporter(dir string, cpus int, say func(string)) (*reporter, error) {
	for _, d := range []string{"logs", "junit", "artifacts"} {
		if err := os.MkdirAll(filepath.Join(dir, d), 0o755); err != nil {
			return nil, err
		}
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}
	return &reporter{dir: abs, gha: os.Getenv("GITHUB_ACTIONS") == "true", say: say, cpus: cpus, start: time.Now()}, nil
}

func logName(path string) string {
	return strings.NewReplacer("/", "_", ":", "_").Replace(path) + ".log"
}

// task notes a task that ended: its log is written, and a failure's log is
// shown, in a group under GitHub Actions.
func (r *reporter) task(j *job) {
	_ = os.WriteFile(filepath.Join(r.dir, "logs", logName(j.path)), j.log, 0o644)
	r.jobs = append(r.jobs, j)
	if j.err == nil {
		return
	}
	r.failed = append(r.failed, j.path)
	if r.gha {
		r.say(fmt.Sprintf("::group::%s failed: its log", j.path))
	} else {
		r.say(fmt.Sprintf("---- %s failed: its log", j.path))
	}
	r.say(strings.TrimRight(string(j.log), "\n"))
	if r.gha {
		r.say("::endgroup::")
		r.say(fmt.Sprintf("::error title=heron run::%s failed: %s", j.path, oneLine(j.err.Error())))
	}
}

func oneLine(s string) string {
	s = strings.TrimSpace(s)
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		s = s[:i]
	}
	return s
}

// junitCase is a testcase of a JUnit file, as Go's, Bun's and Playwright's
// reporters write them.
type junitCase struct {
	Name      string `xml:"name,attr"`
	Classname string `xml:"classname,attr"`
	File      string `xml:"file,attr"`
	Line      int    `xml:"line,attr"`
	Time      string `xml:"time,attr"`
	Failure   *struct {
		Message string `xml:"message,attr"`
		Text    string `xml:",chardata"`
	} `xml:"failure"`
	Error *struct {
		Message string `xml:"message,attr"`
	} `xml:"error"`
	Skipped *struct{} `xml:"skipped"`
}

type junitTotals struct {
	tests, failed, skipped int
	failures               []junitCase
}

func (r *reporter) junit() junitTotals {
	var t junitTotals
	_ = filepath.WalkDir(filepath.Join(r.dir, "junit"), func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(p, ".xml") {
			return nil
		}
		f, err := os.Open(p)
		if err != nil {
			return nil
		}
		defer f.Close()
		dec := xml.NewDecoder(f)
		for {
			tok, err := dec.Token()
			if err != nil {
				return nil
			}
			se, ok := tok.(xml.StartElement)
			if !ok || se.Name.Local != "testcase" {
				continue
			}
			var c junitCase
			if dec.DecodeElement(&c, &se) != nil {
				continue
			}
			t.tests++
			switch {
			case c.Failure != nil || c.Error != nil:
				t.failed++
				t.failures = append(t.failures, c)
			case c.Skipped != nil:
				t.skipped++
			}
		}
	})
	return t
}

// finish writes the summary.
func (r *reporter) finish() {
	wall := time.Since(r.start)
	var cpu time.Duration
	for _, j := range r.jobs {
		cpu += j.cpu
	}
	busy := 0.0
	if wall > 0 && r.cpus > 0 {
		busy = 100 * cpu.Seconds() / (float64(r.cpus) * wall.Seconds())
	}
	jt := r.junit()
	var b strings.Builder
	fmt.Fprintf(&b, "%d tasks in %.0fs on %d CPUs; %.0f CPU seconds, %.0f%% of the CPUs busy", len(r.jobs), wall.Seconds(), r.cpus, cpu.Seconds(), busy)
	if jt.tests > 0 {
		fmt.Fprintf(&b, "; %d tests, %d failed, %d skipped", jt.tests, jt.failed, jt.skipped)
	}
	if len(r.failed) > 0 {
		fmt.Fprintf(&b, "; failed: %s", strings.Join(r.failed, " "))
	}
	b.WriteString("\n\n| task | result | s | CPU s | CPUs | start s |\n| --- | --- | --- | --- | --- | --- |\n")
	js := append([]*job(nil), r.jobs...)
	sort.Slice(js, func(a, c int) bool { return js[a].end.Sub(js[a].begin) > js[c].end.Sub(js[c].begin) })
	for i, j := range js {
		if i == 20 {
			fmt.Fprintf(&b, "| … %d more | | | | | |\n", len(js)-20)
			break
		}
		res := "passed"
		if j.err != nil {
			res = "FAILED"
		}
		fmt.Fprintf(&b, "| %s | %s | %.1f | %.1f | %d | %.0f |\n", j.path, res, j.end.Sub(j.begin).Seconds(), j.cpu.Seconds(), j.cpus, j.begin.Sub(r.start).Seconds())
	}
	if len(jt.failures) > 0 {
		b.WriteString("\n| failed test | where |\n| --- | --- |\n")
		for _, c := range jt.failures {
			where := c.File
			if c.Line > 0 {
				where = fmt.Sprintf("%s:%d", c.File, c.Line)
			}
			fmt.Fprintf(&b, "| %s %s | %s |\n", c.Classname, c.Name, where)
			if r.gha {
				msg := ""
				if c.Failure != nil {
					msg = c.Failure.Message
				}
				var params []string
				if c.File != "" {
					params = append(params, "file="+c.File)
					if c.Line > 0 {
						params = append(params, fmt.Sprintf("line=%d", c.Line))
					}
				}
				params = append(params, "title="+c.Name)
				r.say(fmt.Sprintf("::error %s::%s", strings.Join(params, ","), oneLine(msg)))
			}
		}
	}
	text := b.String()
	_ = os.WriteFile(filepath.Join(r.dir, "summary.md"), []byte(text), 0o644)
	r.say("")
	r.say(strings.TrimRight(text, "\n"))
	if p := os.Getenv("GITHUB_STEP_SUMMARY"); p != "" {
		if f, err := os.OpenFile(p, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644); err == nil {
			f.WriteString(text)
			f.Close()
		}
	}
}
