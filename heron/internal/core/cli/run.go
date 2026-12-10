package cli

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/aiviarium/sparrow/heron/internal/core/ast"
	"github.com/aiviarium/sparrow/heron/internal/core/check"
	"github.com/aiviarium/sparrow/heron/internal/core/diag"
	"github.com/aiviarium/sparrow/heron/internal/core/eval"
	"github.com/aiviarium/sparrow/heron/internal/core/eval/host"
	"github.com/aiviarium/sparrow/heron/internal/core/packages"
	"github.com/aiviarium/sparrow/heron/internal/core/permit"
	"github.com/aiviarium/sparrow/heron/internal/core/project"
	"github.com/aiviarium/sparrow/heron/internal/core/records"
	"github.com/aiviarium/sparrow/heron/internal/core/registry"
	"github.com/aiviarium/sparrow/heron/internal/core/resolve"
	"github.com/aiviarium/sparrow/heron/internal/core/types"
)

func runCommand(r *registry.Registry) registry.Command {
	return registry.Command{
		Name:    "run",
		Summary: "Runs a task by its path, with its params as options",
		Usage:   "[--json] [--yes] [--undo-on-failure] [--jobs n] [--allow grant] [--entry file] [--stage name] [--pipeline] [--affected ref] [--tier name] [--report dir] [--profile name] [task] [--param value…]",
		Run:     func(env *registry.Env, args []string) int { return runTask(env, args, r) },
	}
}

// Exit statuses of heron run.
const (
	exitFailed = 1 // the task or a task it needs failed
	exitUsage  = 2 // bad arguments, a missing parameter, or no such task
)

type runOpts struct {
	json, yes, undo, pipeline bool
	entry, task, stage        string
	profile                   string
	params                    []string
	allow                     []string
	jobs                      int // 0: every CPU
	affected, tier            string
	report                    string
}

func (o *runOpts) setJobs(s string) error {
	n, err := strconv.Atoi(s)
	if err != nil || n < 1 {
		return fmt.Errorf("--jobs takes a whole number of CPUs from 1, not %q", s)
	}
	o.jobs = n
	return nil
}

func parseRunArgs(args []string) (runOpts, error) {
	var o runOpts
	for i := 0; i < len(args); i++ {
		a := args[i]
		if o.task != "" {
			o.params = append(o.params, args[i:]...)
			break
		}
		switch {
		case a == "--json":
			o.json = true
		case a == "--yes":
			o.yes = true
		case a == "--undo-on-failure":
			o.undo = true
		case a == "--pipeline":
			o.pipeline = true
		case a == "--stage" && i+1 < len(args):
			i++
			o.stage = args[i]
		case strings.HasPrefix(a, "--stage="):
			o.stage = strings.TrimPrefix(a, "--stage=")
		case a == "--affected" && i+1 < len(args):
			i++
			o.affected = args[i]
		case strings.HasPrefix(a, "--affected="):
			o.affected = strings.TrimPrefix(a, "--affected=")
		case a == "--report" && i+1 < len(args):
			i++
			o.report = args[i]
		case strings.HasPrefix(a, "--report="):
			o.report = strings.TrimPrefix(a, "--report=")
		case a == "--tier" && i+1 < len(args):
			i++
			o.tier = args[i]
		case strings.HasPrefix(a, "--tier="):
			o.tier = strings.TrimPrefix(a, "--tier=")
		case a == "--profile" && i+1 < len(args):
			i++
			o.profile = args[i]
		case strings.HasPrefix(a, "--profile="):
			o.profile = strings.TrimPrefix(a, "--profile=")
		case a == "--allow" && i+1 < len(args):
			i++
			o.allow = append(o.allow, args[i])
		case strings.HasPrefix(a, "--allow="):
			o.allow = append(o.allow, strings.TrimPrefix(a, "--allow="))
		case a == "--jobs" && i+1 < len(args):
			i++
			if err := o.setJobs(args[i]); err != nil {
				return o, err
			}
		case strings.HasPrefix(a, "--jobs="):
			if err := o.setJobs(strings.TrimPrefix(a, "--jobs=")); err != nil {
				return o, err
			}
		case a == "--entry" && i+1 < len(args):
			i++
			o.entry = args[i]
		case strings.HasPrefix(a, "--entry="):
			o.entry = strings.TrimPrefix(a, "--entry=")
		case strings.HasPrefix(a, "-"):
			return o, fmt.Errorf("unknown option %s", a)
		default:
			o.task = a
		}
	}
	switch {
	case o.stage != "" && o.pipeline:
		return o, fmt.Errorf("--stage and --pipeline can't be given together")
	case o.stage != "" && o.task != "":
		return o, fmt.Errorf("--stage runs no task; give one or the other")
	case o.pipeline && o.task != "":
		return o, fmt.Errorf("--pipeline runs no task; give one or the other")
	case o.affected != "" && (o.task != "" || o.stage != "" || o.pipeline):
		return o, fmt.Errorf("--affected runs the tasks heron plan selects; give no task, --stage or --pipeline with it")
	case o.tier != "" && o.affected == "":
		return o, fmt.Errorf("--tier goes with --affected")
	case o.stage == "" && !o.pipeline && o.affected == "" && o.task == "":
		return o, fmt.Errorf("name the task to run, as in heron run seed_local")
	}
	return o, nil
}

func runTask(env *registry.Env, args []string, r *registry.Registry) int {
	fail := func(code int, format string, a ...any) int {
		fmt.Fprintf(env.Stderr, "heron run: "+format+"\n", a...)
		return code
	}
	o, err := parseRunArgs(args)
	if err != nil {
		return fail(exitUsage, "%v", err)
	}
	var entryArgs []string
	if o.entry != "" {
		entryArgs = []string{o.entry}
	}
	ids, err := entries(env, entryArgs)
	if err != nil {
		return fail(exitUsage, "%v", err)
	}
	if o.task == "setup" {
		// The packages the tree imports from git are installed before it's
		// checked: a tree that imports one doesn't check without it.
		if err := installGitPackages(env, ids[0], o.params); err != nil {
			return fail(exitFailed, "%v", err)
		}
	}
	s := check.NewSession()
	s.Resolver.Profile = o.profile
	res := s.Check(ids[0])
	if res.Diags.HasErrors() {
		var errs diag.List
		for _, d := range res.Diags {
			if d.Severity == diag.Error {
				errs = append(errs, d)
			}
		}
		printDiags(env.Stderr, env, s, errs)
		return fail(exitFailed, "the tree doesn't check")
	}
	in := bufio.NewReader(env.Stdin)
	tty := isTTY(env.Stdin)
	staged := o.stage != "" || o.pipeline
	var task *resolve.Node
	var vars map[string]eval.Value
	var order []*resolve.Node
	if o.affected != "" {
		base := o.affected
		if base == "all" {
			base = ""
		}
		sel, err := planTasks(res, filepath.Dir(string(ids[0])), base, "HEAD", o.tier, env.Stderr)
		if err != nil {
			return fail(exitFailed, "%v", err)
		}
		seen := map[*resolve.Node]bool{}
		for _, p := range sel {
			o2, err := needsOrder(res.Checker, p.node)
			if err != nil {
				return fail(exitUsage, "%v", err)
			}
			for _, n := range o2 {
				if !seen[n] {
					seen[n] = true
					order = append(order, n)
				}
			}
		}
	} else if !staged {
		task = findTask(res, o.task)
		if task == nil || !isTask(res.Checker, task) {
			return fail(exitUsage, "no task %s", o.task)
		}
		vars, err = taskArgs(res.Checker, task, o.params, in, env.Stderr, tty)
		if err != nil {
			return fail(exitUsage, "%v", err)
		}
		order, err = needsOrder(res.Checker, task)
		if err != nil {
			return fail(exitUsage, "%v", err)
		}
	}
	if !staged {
		for _, t := range order {
			if !types.HasKindFlag(t, "confirm") || o.yes {
				continue
			}
			if !tty {
				return fail(exitUsage, "%s asks before it runs; pass --yes to run it without a terminal", t.Path())
			}
			fmt.Fprintf(env.Stderr, "Run %s? [y/N] ", t.Path())
			line, _ := in.ReadString('\n')
			if a := strings.ToLower(strings.TrimSpace(line)); a != "y" && a != "yes" {
				return fail(exitFailed, "%s was not confirmed", t.Path())
			}
		}
	}
	name := o.stage
	if o.pipeline {
		name = "pipeline"
	}
	if o.affected != "" {
		name = "affected " + o.affected
	}
	if task != nil {
		name = task.Path()
	}
	var logMu sync.Mutex
	logLine := func(l string) {
		logMu.Lock()
		defer logMu.Unlock()
		fmt.Fprintln(env.Stderr, l)
	}
	m := eval.New(res.Tree, res.Checker, r, host.Caps(logLine))
	m.Dir = env.Dir
	var currentMu sync.Mutex
	current := name
	policy, err := permit.ForProject(filepath.Dir(string(ids[0])), o.allow)
	if err != nil {
		return fail(exitUsage, "%v", err)
	}
	if tty {
		root := filepath.Dir(string(ids[0]))
		policy.Ask = func(g permit.Grant) bool {
			currentMu.Lock()
			who := current
			currentMu.Unlock()
			fmt.Fprintf(env.Stderr, "Allow %s to %s %s? [y/N/always] ", who, g.Access, g.Target)
			line, _ := in.ReadString('\n')
			switch strings.ToLower(strings.TrimSpace(line)) {
			case "y", "yes":
				return true
			case "a", "always":
				if err := permit.Remember(permit.File(), root, g); err != nil {
					fmt.Fprintf(env.Stderr, "heron run: the grant wasn't kept: %v\n", err)
				}
				return true
			}
			return false
		}
	}
	m.Permit = policy
	defer m.Close()
	onTask := func(p string) {
		currentMu.Lock()
		current = p
		currentMu.Unlock()
	}
	rec := records.NewRunRecorder(name, string(ids[0]), vars, nil)
	m.OnEvent = rec.OnEvent
	ctx := context.Background()
	var result eval.Value
	var runErr error
	code := 0
	timeout, audit := ciConfig(res)
	if staged {
		if timeout > 0 {
			var cancel context.CancelFunc
			ctx, cancel = context.WithTimeout(ctx, timeout)
			defer cancel()
		}
		stages, err := stagesOf(res)
		if err != nil {
			return fail(exitUsage, "%v", err)
		}
		var chosen []stage
		if o.stage != "" {
			for _, st := range stages {
				if st.name == o.stage {
					chosen = append(chosen, st)
				}
			}
			if len(chosen) == 0 {
				return fail(exitUsage, "no stage %s in ci.stages", o.stage)
			}
		} else {
			chosen = stages
		}
		code, result, runErr = runStages(ctx, m, res.Checker, chosen, rec, env.Stderr, onTask)
	} else if jobs := o.jobs; o.report == "" && (jobs == 1 || (jobs == 0 && runtime.NumCPU() == 1)) {
		code, result, runErr = runOrder(ctx, m, res.Checker, order, task, vars, o.undo, rec, env.Stderr, onTask)
	} else {
		if jobs == 0 {
			jobs = runtime.NumCPU()
		}
		shared := &lockedPermit{p: policy}
		s := &scheduler{
			jobs: jobs, checker: res.Checker, rec: rec, say: logLine, onTask: onTask,
			history: taskHistory(records.Open(filepath.Dir(string(ids[0])), audit, r)),
			machine: func(p *taskProcs) *eval.Machine {
				caps := host.Caps(func(l string) {
					logLine(l)
					p.logLine(l)
				})
				caps.Processes = p
				caps.Subtasks = p
				wm := eval.New(res.Tree, res.Checker, r, caps)
				wm.Dir = env.Dir
				wm.Permit = shared
				// What a task sets on a node, a later task reads, on whichever worker.
				wm.State = m.State
				return wm
			},
		}
		if o.report != "" {
			dir := o.report
			if !filepath.IsAbs(dir) {
				dir = filepath.Join(env.Dir, dir)
			}
			rep, err := newReporter(dir, jobs, logLine)
			if err != nil {
				return fail(exitUsage, "--report: %v", err)
			}
			s.report = rep
		}
		var done []*resolve.Node
		code, result, runErr, done = s.run(ctx, order, task, vars)
		s.close()
		if s.report != nil {
			s.report.finish()
		}
		if runErr != nil && o.undo {
			m.Permit = shared
			undoAll(ctx, m, res.Checker, done, rec, env.Stderr, onTask)
		}
	}
	store := records.Open(filepath.Dir(string(ids[0])), audit, r)
	if _, err := store.Write(records.RunKind, rec.Data(result, runErr, code)); err != nil {
		fmt.Fprintf(env.Stderr, "heron run: the run wasn't recorded: %v\n", err)
	} else if audit.Keep > 0 {
		if _, err := store.Prune(); err != nil {
			fmt.Fprintf(env.Stderr, "heron run: old records weren't pruned: %v\n", err)
		}
	}
	if code != 0 || (result == nil && !o.json) {
		return code
	}
	writeResult(env.Stdout, result, o.json)
	return 0
}

// stage is one stage of ci.stages: its tasks in order and its gate.
type stage struct {
	name  string
	tasks []*resolve.Node
	gate  *resolve.Node
}

// stagesOf reads the entry tree's ci.stages as the stages `heron run`
// takes by name or as a pipeline.
func stagesOf(res *check.Result) ([]stage, error) {
	n := res.Tree.Find("ci.stages")
	if n == nil || n.Value == nil {
		return nil, nil
	}
	arr, ok := n.Value.(ast.ArrayExpr)
	if !ok {
		return nil, fmt.Errorf("ci.stages is not a list of stages")
	}
	var out []stage
	for _, e := range arr.Exprs() {
		st := stage{}
		if name := stageField(e, "name"); name != nil {
			st.name, _ = resolve.StringValue(name.Syntax())
		}
		if st.name == "" {
			return nil, fmt.Errorf("a ci.stages entry names no stage")
		}
		if tasks := stageField(e, "tasks"); tasks != nil {
			arr, ok := tasks.(ast.ArrayExpr)
			if !ok {
				return nil, fmt.Errorf("stage %s has tasks that aren't a list", st.name)
			}
			for _, x := range arr.Exprs() {
				t := refNode(res, x, n.ValueSite)
				if t == nil {
					return nil, fmt.Errorf("stage %s names %s, which resolves to no task", st.name, strings.TrimSpace(x.Syntax().Text()))
				}
				st.tasks = append(st.tasks, t)
			}
		}
		if gate := stageField(e, "gate"); gate != nil {
			st.gate = refNode(res, gate, n.ValueSite)
			if st.gate == nil {
				return nil, fmt.Errorf("stage %s names %s as its gate, which resolves to no task", st.name, strings.TrimSpace(gate.Syntax().Text()))
			}
		}
		out = append(out, st)
	}
	return out, nil
}

// stageField reads one field of a Stage value: a named argument of
// `Stage(…)` or a key of a record value.
func stageField(e ast.Expr, name string) ast.Expr {
	switch e := e.(type) {
	case ast.CallExpr:
		for _, a := range e.Args().Args() {
			if a, ok := a.(ast.NamedArg); ok && a.Ident() != nil && a.Ident().Text == name {
				return a.Expr()
			}
		}
	case ast.MapExpr:
		for _, ent := range e.MapEntries() {
			if resolve.PathText(ent.Path().N) == name {
				return ent.Expr()
			}
		}
	default:
	}
	return nil
}

// refNode returns the node a reference expression names: the one the
// checker recorded, or else the path looked up where the value stands.
func refNode(res *check.Result, e ast.Expr, site resolve.Site) *resolve.Node {
	if n := res.Checker.Refs[e.Syntax()]; n != nil {
		return n
	}
	pe, ok := e.(ast.PathExpr)
	if !ok || site.Scope == nil {
		return nil
	}
	segs := resolve.PathSegs(pe.Path().N)
	if len(segs) == 0 {
		return nil
	}
	n := site.Scope.Lookup(segs[0], site.File, -1).Node
	for _, seg := range segs[1:] {
		if n == nil {
			return nil
		}
		n = n.Child(seg)
	}
	return n
}

// ciConfig reads the entry tree's ci.timeout and ci.audit.
func ciConfig(res *check.Result) (timeout time.Duration, cfg records.Config) {
	if n := res.Tree.Find("ci.timeout"); n != nil && n.Value != nil {
		if s, ok := resolve.StringValue(n.Value.Syntax()); ok {
			if d, ok := parseDuration(s); ok {
				timeout = d
			}
		}
	}
	cfg = records.Config{}
	audit := res.Tree.Find("ci.audit")
	if audit != nil {
		if p := fieldValue(audit, "path"); p != nil {
			if s, ok := resolve.StringValue(p.Syntax()); ok {
				cfg.Path = s
			}
		}
		if k := fieldValue(audit, "keep"); k != nil {
			if s, ok := resolve.StringValue(k.Syntax()); ok {
				if d, ok := parseDuration(s); ok {
					cfg.Keep = d
				}
			}
		}
		cfg.Paths = fieldMap(audit, "paths")
	}
	return timeout, cfg
}

// fieldValue reads a field of a typed node: a child's value, or a named
// argument where the node's value is a constructor call.
func fieldValue(n *resolve.Node, name string) ast.Expr {
	if n == nil {
		return nil
	}
	if call, ok := n.Value.(ast.CallExpr); ok {
		if e := stageField(call, name); e != nil {
			return e
		}
	}
	if ch := n.Child(name); ch != nil && ch.Value != nil {
		return ch.Value
	}
	return nil
}

// fieldMap reads a Map(String, String) field set as a map value or by
// amending one key at a time.
func fieldMap(n *resolve.Node, name string) map[string]string {
	out := map[string]string{}
	if e := fieldValue(n, name); e != nil {
		if m, ok := e.(ast.MapExpr); ok {
			for _, ent := range m.MapEntries() {
				if s, ok := resolve.StringValue(ent.Expr().Syntax()); ok {
					out[resolve.PathText(ent.Path().N)] = s
				}
			}
		}
	}
	if ch := n.Child(name); ch != nil {
		for _, key := range ch.Children {
			if key.Name == "" || key.Value == nil {
				continue
			}
			if s, ok := resolve.StringValue(key.Value.Syntax()); ok {
				out[key.Name] = s
			}
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// parseDuration reads a Duration's string form: the same units as
// std/types' Duration, with d and w as well as Go's units.
func parseDuration(s string) (time.Duration, bool) {
	if n := len(s); n > 1 {
		switch s[n-1] {
		case 'd', 'w':
			v, err := strconv.Atoi(s[:n-1])
			if err != nil {
				return 0, false
			}
			unit := 24 * time.Hour
			if s[n-1] == 'w' {
				unit = 7 * 24 * time.Hour
			}
			return time.Duration(v) * unit, true
		}
	}
	d, err := time.ParseDuration(s)
	if err != nil {
		return 0, false
	}
	return d, true
}

// runStages runs the stages in order, each task once, its gate last, and
// undoes a failed stage's finished tasks.
func runStages(ctx context.Context, m *eval.Machine, c *types.Checker, stages []stage,
	rec *records.RunRecorder, w io.Writer, onTask func(string)) (int, eval.Value, error) {
	ran := map[*resolve.Node]bool{}
	var result eval.Value
	for _, st := range stages {
		var done []*resolve.Node
		gate := "none"
		failed := false
		var failErr error
		for _, task := range st.tasks {
			order, err := needsOrder(c, task)
			if err != nil {
				fmt.Fprintf(w, "heron run: %v\n", err)
				return exitUsage, nil, err
			}
			for _, t := range order {
				if ran[t] {
					continue
				}
				ran[t] = true
				args := eval.Args{}
				role := "needed"
				if t == task {
					role = "task"
				}
				onTask(t.Path())
				rec.StartTask(t.Path(), role)
				v, err := m.Call(ctx, t, args)
				rec.FinishTask(v, err)
				if err != nil {
					fmt.Fprintf(w, "heron run: %s failed: %v\n", t.Path(), err)
					failed, failErr = true, err
					break
				}
				done = append(done, t)
				result = v
			}
			if failed {
				break
			}
		}
		if !failed && st.gate != nil {
			gate = "passed"
			order, err := needsOrder(c, st.gate)
			if err != nil {
				fmt.Fprintf(w, "heron run: %v\n", err)
				return exitUsage, nil, err
			}
			for _, t := range order {
				if ran[t] {
					continue
				}
				ran[t] = true
				args := eval.Args{}
				role := "needed"
				if t == st.gate {
					role = "task"
				}
				onTask(t.Path())
				rec.StartTask(t.Path(), role)
				v, err := m.Call(ctx, t, args)
				rec.FinishTask(v, err)
				if err != nil {
					fmt.Fprintf(w, "heron run: %s failed: %v\n", t.Path(), err)
					failed, failErr = true, err
					gate = "failed"
					break
				}
				done = append(done, t)
				result = v
			}
		}
		if failed {
			undone := undoAll(ctx, m, c, done, rec, w, onTask)
			rec.AddStage(st.name, "failed", gate, undone)
			if failErr == nil {
				failErr = fmt.Errorf("stage %s failed", st.name)
			}
			return exitFailed, nil, failErr
		}
		rec.AddStage(st.name, "passed", gate, nil)
	}
	return 0, result, nil
}

// runOrder runs the tasks in order, the asked one last, and undoes the
// finished ones on a failure when asked to.
func runOrder(ctx context.Context, m *eval.Machine, c *types.Checker, order []*resolve.Node, task *resolve.Node,
	vars map[string]eval.Value, undo bool, rec *records.RunRecorder, w io.Writer, onTask func(string)) (int, eval.Value, error) {
	var done []*resolve.Node
	var result eval.Value
	for _, t := range order {
		args := eval.Args{}
		role := "needed"
		if t == task {
			args.Named = vars
			role = "task"
		}
		onTask(t.Path())
		rec.StartTask(t.Path(), role)
		v, err := m.Call(ctx, t, args)
		rec.FinishTask(v, err)
		if err != nil {
			fmt.Fprintf(w, "heron run: %s failed: %v\n", t.Path(), err)
			if undo {
				undoAll(ctx, m, c, done, rec, w, onTask)
			}
			return exitFailed, nil, fmt.Errorf("%s failed: %w", t.Path(), err)
		}
		done = append(done, t)
		result = v
	}
	return 0, result, nil
}

// findTask finds a task by its path from the root, or else inside the
// tree's root project, std/impl's project at ".", so `heron run setup`
// runs that project's setup task.
func findTask(res *check.Result, p string) *resolve.Node {
	if n := res.Tree.Find(p); n != nil {
		return n
	}
	for _, r := range res.Tree.Root.Children {
		k := res.Checker.KindOf(r)
		if k == nil || !types.IsStd(k, "impl", "impl.project") {
			continue
		}
		e := project.KindArg(res.Checker, r, "path")
		if e == nil {
			continue
		}
		if path, ok := resolve.StringValue(e.Syntax()); !ok || path != "." {
			continue
		}
		n := r
		for _, seg := range strings.Split(p, ".") {
			if n = n.Child(seg); n == nil {
				break
			}
		}
		if n != nil {
			return n
		}
	}
	return nil
}

func isTask(c *types.Checker, n *resolve.Node) bool {
	k := c.KindOf(n)
	return k != nil && types.IsStd(k, "core", "core.task")
}

// writeResult prints a task's return value as data: a string as it is,
// anything else as JSON.
func writeResult(w io.Writer, v eval.Value, asJSON bool) {
	if s, ok := v.(string); ok && !asJSON {
		fmt.Fprintln(w, s)
		return
	}
	b, err := json.MarshalIndent(eval.Plain(v), "", "  ")
	if err != nil {
		fmt.Fprintln(w, eval.Str(v))
		return
	}
	fmt.Fprintln(w, string(b))
}

// undoAll runs the @undo task of every task that finished, newest first,
// and returns the paths of the tasks it undid.
func undoAll(ctx context.Context, m *eval.Machine, c *types.Checker, done []*resolve.Node, rec *records.RunRecorder, w io.Writer, onTask func(string)) []string {
	var undone []string
	for i := len(done) - 1; i >= 0; i-- {
		refs := annotationRefs(done[i], "undo")
		if len(refs) > 0 {
			undone = append(undone, done[i].Path())
		}
		for _, u := range refs {
			fmt.Fprintf(w, "heron run: undoing %s with %s\n", done[i].Path(), u.Path())
			onTask(u.Path())
			rec.StartTask(u.Path(), "undo")
			v, err := m.Call(ctx, u, eval.Args{})
			rec.FinishTask(v, err)
			if err != nil {
				fmt.Fprintf(w, "heron run: %s failed: %v\n", u.Path(), err)
			}
		}
	}
	return undone
}

// annotationRefs returns the nodes an annotation's arguments name, as in
// @needs(a, b) or @undo(rollback).
func annotationRefs(n *resolve.Node, name string) []*resolve.Node {
	var out []*resolve.Node
	for _, s := range n.Annotations {
		a := ast.Annotation{N: s.N}
		if resolve.PathText(a.Path().N) != name {
			continue
		}
		for _, arg := range a.Args().Args() {
			var e ast.Expr
			switch x := arg.(type) {
			case ast.PositionalArg:
				e = x.Expr()
			case ast.NamedArg:
				e = x.Expr()
			}
			var exprs []ast.Expr
			if arr, ok := e.(ast.ArrayExpr); ok {
				exprs = arr.Exprs()
			} else {
				exprs = []ast.Expr{e}
			}
			for _, x := range exprs {
				pe, ok := x.(ast.PathExpr)
				if !ok {
					continue
				}
				segs := resolve.PathSegs(pe.Path().N)
				t := s.Scope.Lookup(segs[0], s.File, -1).Node
				for _, seg := range segs[1:] {
					if t != nil {
						t = t.Child(seg)
					}
				}
				if t != nil {
					out = append(out, t)
				}
			}
		}
	}
	return out
}

// needsOrder lists the tasks to run: what @needs names, transitively and
// each once, before the tasks that need it, and the task itself last.
func needsOrder(c *types.Checker, task *resolve.Node) ([]*resolve.Node, error) {
	var out []*resolve.Node
	state := map[*resolve.Node]int{} // 1 visiting, 2 done
	var visit func(n *resolve.Node, chain []string) error
	visit = func(n *resolve.Node, chain []string) error {
		chain = append(chain, n.Path())
		switch state[n] {
		case 1:
			return fmt.Errorf("@needs forms a cycle: %s", strings.Join(chain, " → "))
		case 2:
			return nil
		}
		state[n] = 1
		for _, d := range annotationRefs(n, "needs") {
			if !isTask(c, d) {
				return fmt.Errorf("%s needs %s, which is no task", n.Path(), d.Path())
			}
			if err := visit(d, chain); err != nil {
				return err
			}
		}
		state[n] = 2
		out = append(out, n)
		return nil
	}
	return out, visit(task, nil)
}

// taskArgs reads a task's parameters from `--name value` options, parsed
// by their types; missing required ones are asked for on a terminal.
func taskArgs(c *types.Checker, task *resolve.Node, opts []string, in *bufio.Reader, prompt io.Writer, tty bool) (map[string]eval.Value, error) {
	params := c.Params(task)
	byName := map[string]types.Param{}
	for _, p := range params {
		byName[p.Name] = p
	}
	raw := map[string][]string{}
	for i := 0; i < len(opts); i++ {
		a := opts[i]
		if !strings.HasPrefix(a, "--") {
			return nil, fmt.Errorf("unexpected argument %s; parameters are given as --name value", a)
		}
		name, val, hasVal := strings.Cut(strings.TrimPrefix(a, "--"), "=")
		name = strings.ReplaceAll(name, "-", "_")
		p, ok := byName[name]
		if !ok {
			return nil, fmt.Errorf("%s takes no parameter --%s", task.Path(), name)
		}
		if !hasVal {
			if typeName(p) == "Bool" && (i+1 >= len(opts) || strings.HasPrefix(opts[i+1], "--")) {
				val = "true"
			} else if i+1 < len(opts) {
				i++
				val = opts[i]
			} else {
				return nil, fmt.Errorf("--%s needs a value", name)
			}
		}
		raw[name] = append(raw[name], val)
	}
	out := map[string]eval.Value{}
	for _, p := range params {
		vals, given := raw[p.Name]
		if !given {
			if p.Optional {
				continue
			}
			if !tty {
				return nil, fmt.Errorf("%s needs --%s (%s)", task.Path(), p.Name, typeName(p))
			}
			for {
				fmt.Fprintf(prompt, "%s (%s): ", p.Name, typeName(p))
				line, err := in.ReadString('\n')
				line = strings.TrimSpace(line)
				if line == "" && err != nil {
					return nil, fmt.Errorf("%s needs --%s (%s)", task.Path(), p.Name, typeName(p))
				}
				v, perr := parseParam(c, task, p, []string{line})
				if perr == nil {
					out[p.Name] = v
					break
				}
				fmt.Fprintln(prompt, perr)
			}
			continue
		}
		v, err := parseParam(c, task, p, vals)
		if err != nil {
			return nil, err
		}
		out[p.Name] = v
	}
	return out, nil
}

// paramType is a parameter's type as written: its name, its first
// argument's name, and whether it is optional.
func paramType(p types.Param) (name, arg string) {
	if p.N == nil {
		return "", ""
	}
	t := ast.Param{N: p.N}.Type()
	if o, ok := t.(ast.OptionalType); ok {
		t = o.Type()
	}
	nt, ok := t.(ast.NamedType)
	if !ok {
		return "", ""
	}
	name = resolve.PathText(nt.Path().N)
	for _, a := range nt.Args().Args() {
		if pa, ok := a.(ast.PositionalArg); ok {
			if pe, ok := pa.Expr().(ast.PathExpr); ok {
				arg = resolve.PathText(pe.Path().N)
			}
			break
		}
	}
	return name, arg
}

func typeName(p types.Param) string {
	n, a := paramType(p)
	if n == "" {
		return "String"
	}
	if a != "" {
		return n + "(" + a + ")"
	}
	return n
}

// parseParam parses a parameter's command-line values by its type; a list
// takes repeated options or comma-separated values.
func parseParam(c *types.Checker, task *resolve.Node, p types.Param, vals []string) (eval.Value, error) {
	name, arg := paramType(p)
	if name == "List" || name == "Set" {
		var out []eval.Value
		for _, v := range vals {
			for _, part := range strings.Split(v, ",") {
				x, err := parseScalar(c, task, p.Name, arg, strings.TrimSpace(part))
				if err != nil {
					return nil, err
				}
				out = append(out, x)
			}
		}
		return out, nil
	}
	if len(vals) > 1 {
		return nil, fmt.Errorf("--%s is given more than once", p.Name)
	}
	return parseScalar(c, task, p.Name, name, vals[0])
}

func parseScalar(c *types.Checker, task *resolve.Node, param, typ, s string) (eval.Value, error) {
	switch typ {
	case "", "String", "Any":
		return s, nil
	case "Int":
		i, err := strconv.ParseInt(s, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("--%s takes an Int, not %q", param, s)
		}
		return i, nil
	case "Float", "Decimal":
		f, err := strconv.ParseFloat(s, 64)
		if err != nil {
			return nil, fmt.Errorf("--%s takes a number, not %q", param, s)
		}
		return f, nil
	case "Bool":
		b, err := strconv.ParseBool(s)
		if err != nil {
			return nil, fmt.Errorf("--%s takes true or false, not %q", param, s)
		}
		return b, nil
	}
	sc := task.Body
	if sc == nil {
		sc = task.Decl.Scope
	}
	segs := strings.Split(typ, ".")
	d := sc.Lookup(segs[0], task.Decl.File, -1).Node
	for _, seg := range segs[1:] {
		if d != nil {
			d = d.Child(seg)
		}
	}
	if d != nil && c.IsEnum(d) {
		if c.Variant(d, s) == nil {
			var names []string
			for _, ch := range d.Children {
				names = append(names, ch.Name)
			}
			return nil, fmt.Errorf("--%s takes one of %s, not %q", param, strings.Join(names, ", "), s)
		}
		return s, nil
	}
	// Records and other types are given as JSON.
	if strings.HasPrefix(s, "{") || strings.HasPrefix(s, "[") {
		var v any
		dec := json.NewDecoder(strings.NewReader(s))
		dec.UseNumber()
		if err := dec.Decode(&v); err != nil {
			return nil, fmt.Errorf("--%s: %v", param, err)
		}
		return eval.FromPlain(v), nil
	}
	return s, nil
}

// isTTY reports whether the reader is a terminal, so missing parameters
// can be asked for.
func isTTY(r io.Reader) bool {
	if t, ok := r.(interface{ IsTerminal() bool }); ok {
		return t.IsTerminal()
	}
	f, ok := r.(*os.File)
	if !ok {
		return false
	}
	st, err := f.Stat()
	if err != nil || st.Mode()&os.ModeCharDevice == 0 {
		return false
	}
	// The null device is a character device too, but nobody answers there.
	null, err := os.Stat(os.DevNull)
	return err != nil || !os.SameFile(st, null)
}

// installGitPackages is setup's step before the check: it installs the git
// packages heron.lock pins, from the lock alone, then pins and installs the
// git imports of the tree the lock doesn't pin yet (all of them again with
// --update), so the tree that imports them checks and its setup task runs.
func installGitPackages(env *registry.Env, entry resolve.FileID, params []string) error {
	ctx := context.Background()
	update := false
	for _, p := range params {
		if p == "--update" || p == "--update=true" {
			update = true
		}
	}
	installed, err := packages.InstallFromLock(ctx, env.Dir, packages.ExecGit)
	for _, name := range installed {
		fmt.Fprintf(env.Stderr, "heron run: installed %s from heron.lock\n", name)
	}
	if err != nil {
		return err
	}
	t := check.NewSession().Resolver.Resolve(entry)
	pinned, err := packages.PinGitImports(ctx, env.Dir, t.GitImports, update, packages.ExecGit)
	for _, name := range pinned {
		fmt.Fprintf(env.Stderr, "heron run: pinned and installed %s\n", name)
	}
	return err
}
