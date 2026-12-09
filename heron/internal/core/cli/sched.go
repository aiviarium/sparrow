package cli

import (
	"bytes"
	"container/heap"
	"context"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/aiviarium/sparrow/heron/internal/core/eval"
	"github.com/aiviarium/sparrow/heron/internal/core/eval/host"
	"github.com/aiviarium/sparrow/heron/internal/core/records"
	"github.com/aiviarium/sparrow/heron/internal/core/resolve"
	"github.com/aiviarium/sparrow/heron/internal/core/types"
)

// A parallel run takes the tasks of a run, as the graph their @needs make,
// from one ready queue: whenever one of its --jobs CPUs is free it starts
// the ready task with the longest path to the end, by the durations earlier
// run records give. A task holds one CPU; a <parallel> one also takes the
// free CPUs no other ready task wants, and its processes see how many it
// holds as HERON_CPUS. Each worker has a machine of its own, and they take
// turns: one lock covers the evaluation of Heron code, whose checker fills
// its caches as it goes, and a task lets go of it while its process runs.
// The processes are where a run spends its time; they run at once.

// job is one task of a parallel run.
type job struct {
	node       *resolve.Node
	path       string
	idx        int // its place in needsOrder's order, the tie-break
	role       string
	args       eval.Args
	waiting    int // needs not finished yet
	dependents []*job
	rank       time.Duration
	par        bool
	cpus       int
	wk         *worker
	result     eval.Value
	err        error
	cpu        time.Duration
	begin, end time.Time
	log        []byte // what its processes printed and its log lines

	// A subtask of run_each(…): a command, no Heron code.
	cmd      *eval.Command
	parent   *job
	subIdx   int
	exit     eval.Exit
	startErr error
	// A task waiting for its subtasks: how many are left, how they ended,
	// and where to send that.
	pending    int
	subResults []eval.SubtaskResult
	reply      chan []eval.SubtaskResult
}

// spawn is a task's run_each(…), on its way to the scheduler.
type spawn struct {
	parent *job
	subs   []eval.Subtask
	reply  chan []eval.SubtaskResult
}

type jobQueue []*job

func (q jobQueue) Len() int { return len(q) }
func (q jobQueue) Less(i, j int) bool {
	if q[i].rank != q[j].rank {
		return q[i].rank > q[j].rank
	}
	return q[i].idx < q[j].idx
}
func (q jobQueue) Swap(i, j int) { q[i], q[j] = q[j], q[i] }
func (q *jobQueue) Push(x any)   { *q = append(*q, x.(*job)) }
func (q *jobQueue) Pop() any {
	old := *q
	j := old[len(old)-1]
	*q = old[:len(old)-1]
	return j
}

// taskProcs runs the processes of the task a worker runs: it tells them
// how many CPUs the task holds, as HERON_CPUS, and adds up their CPU time.
type taskProcs struct {
	s      *scheduler
	job    *job        // the task it runs
	eval   *sync.Mutex // the run's evaluation lock, released while a process runs
	report string      // the report folder, as HERON_REPORT_DIR, or none
	mu     sync.Mutex
	cpus   int
	cpu    time.Duration
	log    bytes.Buffer
}

func (p *taskProcs) Run(ctx context.Context, c eval.Command) (eval.Exit, error) {
	p.mu.Lock()
	n := p.cpus
	p.mu.Unlock()
	if n > 0 {
		c.Env = append(c.Env, "HERON_CPUS="+strconv.Itoa(n))
	}
	if p.report != "" {
		c.Env = append(c.Env, "HERON_REPORT_DIR="+p.report)
	}
	p.eval.Unlock()
	exit, cpu, err := host.RunTimed(ctx, c)
	p.eval.Lock()
	p.mu.Lock()
	p.cpu += cpu
	fmt.Fprintf(&p.log, "$ %s %s\n", c.Path, strings.Join(c.Args, " "))
	p.log.Write(exit.Stdout)
	p.log.Write(exit.Stderr)
	if exit.Code != 0 {
		fmt.Fprintf(&p.log, "(exit %d)\n", exit.Code)
	}
	p.mu.Unlock()
	return exit, err
}

// RunAll hands run_each(…)'s subtasks to the scheduler, which queues them
// beside the other tasks, and waits for them without holding a CPU or the
// evaluation lock.
func (p *taskProcs) RunAll(ctx context.Context, subs []eval.Subtask) []eval.SubtaskResult {
	reply := make(chan []eval.SubtaskResult, 1)
	p.eval.Unlock()
	p.s.spawns <- spawn{parent: p.job, subs: subs, reply: reply}
	res := <-reply
	p.eval.Lock()
	return res
}

// logLine keeps a log(…) line of the task in its log.
func (p *taskProcs) logLine(l string) {
	p.mu.Lock()
	p.log.WriteString(l + "\n")
	p.mu.Unlock()
}

func (p *taskProcs) start(j *job, cpus int) {
	p.mu.Lock()
	p.job, p.cpus, p.cpu = j, cpus, 0
	p.log.Reset()
	p.mu.Unlock()
}

func (p *taskProcs) takeLog() []byte {
	p.mu.Lock()
	defer p.mu.Unlock()
	return append([]byte(nil), p.log.Bytes()...)
}

func (p *taskProcs) used() time.Duration {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.cpu
}

type worker struct {
	m     *eval.Machine
	procs *taskProcs
}

// lockedPermit lets the machines of a parallel run share one policy, and
// its questions, one at a time.
type lockedPermit struct {
	mu sync.Mutex
	p  eval.Permit
}

func (l *lockedPermit) Allow(a eval.Access, target string) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.p.Allow(a, target)
}

type scheduler struct {
	jobs    int
	machine func(procs *taskProcs) *eval.Machine
	checker *types.Checker
	rec     *records.RunRecorder
	history map[string]time.Duration
	say     func(line string) // a line on standard error, between the log lines
	onTask  func(string)
	workers []*worker
	eval    sync.Mutex
	report  *reporter
	spawns  chan spawn
}

// defaultDuration is what a task without history is taken to last: the
// median of those with one, or a second.
func (s *scheduler) defaultDuration() time.Duration {
	if len(s.history) == 0 {
		return time.Second
	}
	ds := make([]time.Duration, 0, len(s.history))
	for _, d := range s.history {
		ds = append(ds, d)
	}
	sort.Slice(ds, func(i, j int) bool { return ds[i] < ds[j] })
	return ds[len(ds)/2]
}

func (s *scheduler) newWorker() *worker {
	p := &taskProcs{s: s, eval: &s.eval}
	if s.report != nil {
		p.report = s.report.dir
	}
	wk := &worker{m: s.machine(p), procs: p}
	s.workers = append(s.workers, wk)
	return wk
}

func (s *scheduler) close() {
	for _, wk := range s.workers {
		wk.m.Close()
	}
}

// run runs the tasks of order, which needsOrder gave, the asked task with
// vars, and returns the exit status, the asked task's result, the error
// and the tasks that finished, in the order they did.
func (s *scheduler) run(ctx context.Context, order []*resolve.Node, task *resolve.Node, vars map[string]eval.Value) (int, eval.Value, error, []*resolve.Node) {
	jobs := map[*resolve.Node]*job{}
	for i, n := range order {
		j := &job{node: n, path: n.Path(), idx: i, role: "needed", par: types.HasKindFlag(n, "parallel")}
		if n == task {
			j.role, j.args = "task", eval.Args{Named: vars}
		}
		jobs[n] = j
	}
	for _, n := range order {
		j := jobs[n]
		seen := map[*job]bool{}
		for _, d := range annotationRefs(n, "needs") {
			if dj := jobs[d]; dj != nil && !seen[dj] {
				seen[dj] = true
				j.waiting++
				dj.dependents = append(dj.dependents, j)
			}
		}
	}
	// The longest path to the end, the task itself included; order lists
	// every task after what it needs, so backwards each task's dependents
	// are ranked before it.
	def := s.defaultDuration()
	for i := len(order) - 1; i >= 0; i-- {
		j := jobs[order[i]]
		d, ok := s.history[j.path]
		if !ok {
			d = def
		}
		var longest time.Duration
		for _, x := range j.dependents {
			if x.rank > longest {
				longest = x.rank
			}
		}
		j.rank = d + longest
		if s.jobs == 1 {
			// One at a time: in needsOrder's order.
			j.rank = time.Duration(len(order) - j.idx)
		}
	}

	ready := &jobQueue{}
	for _, n := range order {
		if j := jobs[n]; j.waiting == 0 {
			heap.Push(ready, j)
		}
	}
	var idle []*worker
	done := make(chan *job)
	s.spawns = make(chan spawn)
	used, running := 0, 0
	var failed *job
	var finished []*resolve.Node
	var result eval.Value
	for {
		if failed != nil {
			// After a failure only the subtasks of tasks already running start.
			var subs []*job
			for ready.Len() > 0 {
				if j := heap.Pop(ready).(*job); j.cmd != nil {
					subs = append(subs, j)
				}
			}
			for _, j := range subs {
				heap.Push(ready, j)
			}
		}
		for ready.Len() > 0 && used < s.jobs {
			j := heap.Pop(ready).(*job)
			j.cpus = 1
			if j.par {
				if n := s.jobs - used - ready.Len(); n > 1 {
					j.cpus = n
				}
			}
			used += j.cpus
			if j.cmd == nil {
				if len(idle) > 0 {
					j.wk, idle = idle[len(idle)-1], idle[:len(idle)-1]
				} else {
					j.wk = s.newWorker()
				}
			}
			running++
			go func(j *job) {
				s.runJob(ctx, j)
				done <- j
			}(j)
		}
		if running == 0 {
			break
		}
		var j *job
		select {
		case sp := <-s.spawns:
			// The task sleeps until its subtasks end: its CPUs are free.
			p := sp.parent
			used -= p.cpus
			p.pending, p.subResults, p.reply = len(sp.subs), make([]eval.SubtaskResult, len(sp.subs)), sp.reply
			if len(sp.subs) == 0 {
				used += p.cpus
				sp.reply <- nil
			}
			for i, sub := range sp.subs {
				c := sub.Command
				sj := &job{path: p.path + "/" + sub.Name, role: "subtask", cmd: &c, par: sub.Parallel, parent: p, subIdx: i, idx: p.idx}
				d, ok := s.history[sj.path]
				if !ok {
					d = def
				}
				sj.rank = p.rank + d
				heap.Push(ready, sj)
			}
			continue
		case j = <-done:
		}
		running--
		used -= j.cpus
		if s.report != nil {
			s.report.task(j)
		}
		if j.cmd != nil {
			p := j.parent
			p.subResults[j.subIdx] = eval.SubtaskResult{Exit: j.exit, Err: j.startErr}
			p.pending--
			if p.pending == 0 {
				used += p.cpus
				p.reply <- p.subResults
			}
			continue
		}
		idle = append(idle, j.wk)
		if j.err != nil {
			s.say(fmt.Sprintf("heron run: %s failed: %v", j.path, j.err))
			if failed == nil {
				failed = j
			}
			continue
		}
		finished = append(finished, j.node)
		if j.node == task {
			result = j.result
		}
		for _, d := range j.dependents {
			d.waiting--
			if d.waiting == 0 {
				heap.Push(ready, d)
			}
		}
	}
	if failed != nil {
		return exitFailed, nil, fmt.Errorf("%s failed: %w", failed.path, failed.err), finished
	}
	return 0, result, nil, finished
}

func (s *scheduler) runJob(ctx context.Context, j *job) {
	if j.cmd != nil {
		s.runSubtask(ctx, j)
		return
	}
	if s.onTask != nil {
		s.onTask(j.path)
	}
	j.wk.procs.start(j, j.cpus)
	s.eval.Lock()
	defer s.eval.Unlock()
	tr := s.rec.Begin(j.path, j.role)
	j.wk.m.OnEvent = tr.OnEvent
	j.begin = time.Now()
	j.result, j.err = j.wk.m.Call(ctx, j.node, j.args)
	j.end = time.Now()
	j.cpu = j.wk.procs.used()
	j.log = j.wk.procs.takeLog()
	tr.Finish(j.result, j.err, j.cpus, j.cpu)
}

// runSubtask runs a subtask's command, as taskProcs runs a task's.
func (s *scheduler) runSubtask(ctx context.Context, j *job) {
	c := *j.cmd
	c.Env = append(c.Env, "HERON_CPUS="+strconv.Itoa(j.cpus))
	if s.report != nil {
		c.Env = append(c.Env, "HERON_REPORT_DIR="+s.report.dir)
	}
	tr := s.rec.Begin(j.path, j.role)
	j.begin = time.Now()
	exit, cpu, err := host.RunTimed(ctx, c)
	j.end = time.Now()
	j.exit, j.cpu, j.startErr = exit, cpu, err
	var log bytes.Buffer
	fmt.Fprintf(&log, "$ %s %s\n", c.Path, strings.Join(c.Args, " "))
	log.Write(exit.Stdout)
	log.Write(exit.Stderr)
	switch {
	case err != nil:
		j.err = err
	case exit.Code != 0:
		fmt.Fprintf(&log, "(exit %d)\n", exit.Code)
		j.err = fmt.Errorf("%s exited with status %d", c.Path, exit.Code)
	}
	j.log = log.Bytes()
	tr.Finish(nil, j.err, j.cpus, cpu)
}

// taskHistory reads how long each task last took from the newest run
// records that ran it and passed, for the order of the next parallel run.
func taskHistory(store *records.Store) map[string]time.Duration {
	out := map[string]time.Duration{}
	recs, err := store.List(records.RunKind)
	if err != nil {
		return out
	}
	if len(recs) > 50 {
		recs = recs[:50]
	}
	for _, r := range recs {
		ts, _ := r.Data["tasks"].([]any)
		for _, x := range ts {
			t, _ := x.(map[string]any)
			path, _ := t["task"].(string)
			if path == "" || t["status"] != "ok" {
				continue
			}
			if _, ok := out[path]; ok {
				continue
			}
			start, ok1 := number(t["start_ms"])
			end, ok2 := number(t["end_ms"])
			if ok1 && ok2 && end >= start {
				out[path] = time.Duration(end-start) * time.Millisecond
			}
		}
	}
	return out
}

func number(v any) (int64, bool) {
	switch n := v.(type) {
	case float64:
		return int64(n), true
	case int64:
		return n, true
	case int:
		return int64(n), true
	}
	return 0, false
}
