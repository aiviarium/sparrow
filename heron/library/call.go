package library

import (
	"context"
	"errors"
	"fmt"
	"sort"

	"github.com/aiviarium/sparrow/heron/internal/core/eval"
)

// Result is what a call of a task answers: its return value as a plain
// value, and the lines it logged, which go nowhere else.
type Result struct {
	Value  any
	Output []string
}

// CallError is a call that threw or failed: the error's message, and the
// lines the task logged before it.
type CallError struct {
	Message string
	Output  []string
	err     error
}

func (e *CallError) Error() string { return e.Message }
func (e *CallError) Unwrap() error { return e.err }

// Call calls the task at path with arguments by parameter name, without
// any grant, the environment, the clock or randomness. A call that runs
// past ctx or past the step budget fails with an error that wraps
// ctx.Err() or ErrSteps.
func (t *Tree) Call(ctx context.Context, path string, args map[string]any) (Result, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	n := t.res.Tree.Find(path)
	if n == nil || !own(n) {
		return Result{}, fmt.Errorf("heron: the tree has no node %s", path)
	}
	if k := t.res.Checker.KindOf(n); k == nil || (k.Name != "task" && k.Name != "func") || packageName(k) != "std/core" {
		return Result{}, fmt.Errorf("heron: %s is not a task", path)
	}
	m := t.machine()
	var out []string
	m.Caps.Log = func(line string) { out = append(out, line) }
	named := map[string]eval.Value{}
	names := make([]string, 0, len(args))
	for k := range args {
		names = append(names, k)
	}
	sort.Strings(names)
	for _, k := range names {
		named[k] = fromPlain(args[k])
	}
	v, err := m.Call(ctx, n, eval.Args{Named: named})
	_ = m.Close()
	if err != nil {
		var ee *eval.Error
		switch {
		case errors.As(err, &ee):
			c := *ee
			c.File = t.fileName(c.File)
			err = &c
		case errors.Is(err, eval.ErrBudget):
			err = ErrSteps
		case ctx.Err() != nil:
			err = ctx.Err()
		}
		return Result{Output: out}, &CallError{Message: err.Error(), Output: out, err: err}
	}
	return Result{Value: plain(v), Output: out}, nil
}

// noGrants refuses every access, as a missing grant does: the library
// runs code without any.
type noGrants struct{}

func (noGrants) Allow(a eval.Access, target string) error {
	return fmt.Errorf("not allowed: %s:%s (code the library runs has no grants)", a, target)
}

// noCaps stands in for the processes, files and network a run would reach
// past a grant. The permit refuses first, so it's never called.
type noCaps struct{}

var errNoCaps = errors.New("not available to code the library runs")

func (noCaps) Run(context.Context, eval.Command) (eval.Exit, error) { return eval.Exit{}, errNoCaps }
func (noCaps) Read(string) ([]byte, error)                          { return nil, errNoCaps }
func (noCaps) Write(string, []byte) error                           { return errNoCaps }
func (noCaps) TempDir() (string, error)                             { return "", errNoCaps }
func (noCaps) RemoveAll(string) error                               { return errNoCaps }
func (noCaps) List(string) ([]string, error)                        { return nil, errNoCaps }
func (noCaps) Do(context.Context, eval.Request) (eval.Response, error) {
	return eval.Response{}, errNoCaps
}
