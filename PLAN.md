# tsa-tool — Plan

`tsa-tool` is a planned Go command-line tool for practicing Brendan Gregg's
**Thread State Analysis (TSA) Method** on a live Linux system. It is a peer to:

- `use-tool`, which scaffolds the USE method for resource investigation.
- `workload-tool`, which scaffolds workload characterization and target
  selection.
- `flame-tool`, which captures and renders flame graphs.

The four together cover the methodologies that show up at the top of Gregg's
performance analysis taxonomy. `tsa-tool` is the missing fourth.

## Why TSA Needs Its Own Tool

The USE Method and the TSA Method are **complementary starting points** in
Gregg's framework, not nested. USE asks "which resource is the bottleneck?"
TSA asks "where is each thread spending its time?" They produce different
investigation paths and they generalize to different problem shapes:

- USE is strong when the problem is resource-shaped (one disk saturated, NIC
  errors, OOM) and weaker when threads are slow for reasons that aren't visible
  in resource utilization (lock contention, CPU throttling under low overall
  load, off-CPU waits dominated by a single syscall).
- TSA is strong when the application is the obvious target and the question is
  *why* its threads are slow. It is weaker when the bottleneck is system-wide
  and no specific PID is in scope yet.

Choosing **which methodology to start with** is itself a skill. A separate tool
makes that choice explicit. Folding TSA into `use-tool` collapses the choice
into a single block of blocked practice and removes the discrimination step.

## Methodology Summary

The TSA Method, condensed from Gregg's writing:

1. For each thread of interest, measure total time in each thread state.
2. Investigate states from most to least frequent, using state-appropriate
   tools.

The six generic thread states `tsa-tool` will use:

| State | What it means | Where investigation goes next |
|---|---|---|
| **Executing** | Running on-CPU | On-CPU flame graph (`flame-tool record`) |
| **Runnable** | Ready to run, waiting for a CPU | CPU saturation + cgroup throttling (`use-tool guide cpu`) |
| **Anonymous Paging** | Runnable but waiting for memory residency | Memory saturation (`use-tool guide memory`) |
| **Sleeping** | Off-CPU waiting on I/O, network, page-in, etc. | Off-CPU flame graph (`flame-tool record --mode offcpu`), plus relevant resource USE |
| **Lock** | Waiting on a synchronization primitive | Off-CPU flame graph + wakeup tracing |
| **Idle** | Waiting for work | Workload characterization (`workload-tool`) — the work isn't here |

The Idle state is intentionally distinguished from Sleeping. Linux kernels do
not split it out natively, so part of the tool's job is teaching the learner
to recognize idle-by-design wait (epoll, accept, blocking on a queue) versus
work-in-progress wait.

## Linux-Specific Constraints

Solaris microstate accounting (the original inspiration for TSA) gives
per-thread cumulative time in each state for free. Linux does not. Building a
TSA snapshot on Linux requires assembling signal from several places:

- `/proc/<pid>/task/<tid>/status` — current state code (R, S, D, T, Z, ...).
- `/proc/<pid>/task/<tid>/schedstat` — cumulative time on-CPU and time waiting
  on the run queue.
- `/proc/<pid>/task/<tid>/stack` — kernel stack at the blocking point (a cheap
  proxy for *why* the thread is sleeping).
- BCC tools when available: `offcputime` (blocked time + stacks), `runqlat`
  and `runqlen` (run-queue latency distribution), `wakeuptime` (who woke whom).
- `/sys/fs/cgroup/.../cpu.stat` — CPU throttling time, which directly explains
  Runnable-state time in cgroup-constrained environments.
- `/proc/pressure/{cpu,memory,io}` (PSI) — system-wide signal that
  complements per-thread sampling.

The tool will treat the per-thread state distribution as a **sampled estimate**
rather than an exact accounting, and will be honest about that in the
snapshot. A 30-second sample window with sub-second polling, combined with
schedstat deltas, is enough to identify the dominant state for almost any
real workload. It is not enough to claim 99th-percentile precision.

## Relationship to the Other Tools

`tsa-tool` deliberately does not duplicate captures already available
elsewhere. Once it has identified the dominant state, it hands off:

- **Executing dominant** → `flame-tool record --pid <PID> --duration 30s`
- **Runnable dominant** → `use-tool guide cpu`; also check
  `/sys/fs/cgroup/.../cpu.stat` for throttling
- **Anonymous Paging dominant** → `use-tool guide memory`
- **Sleeping dominant** → `flame-tool record --mode offcpu --pid <PID>`,
  plus `use-tool guide disk` or `use-tool guide network` depending on the
  blocking kind
- **Lock dominant** → `flame-tool record --mode offcpu --pid <PID>` plus
  wakeup tracing (and any lock-specific instrumentation the application
  supports)
- **Idle dominant** → `workload-tool` (or "no system problem; check the
  client load")

Handoff suggestions are part of the snapshot output, with the supporting
evidence attached.

## CLI Surface

```
tsa-tool guide                 Full walkthrough: sample, identify dominant state, drill in
tsa-tool guide <state>         Drill into a specific state's investigation (training mode)
tsa-tool practice              Free-form REPL with assessment builtins
tsa-tool sample --pid <PID>    Capture a per-thread state-time distribution
tsa-tool sample --all          System-wide sampling
tsa-tool commands              State-by-state command reference
tsa-tool commands <state>      Reference for one state
tsa-tool list                  Show available states
tsa-tool version
tsa-tool help
```

States accepted as arguments: `executing`, `runnable`, `anon-paging`,
`sleeping`, `lock`, `idle`.

`sample` is also available as a builtin inside `practice` mode, plus the
usual `report`, `commands`, `evaluate`, `handoff`, `help`, `exit`.

## Project Layout

Mirrors `use-tool`:

```
main.go              entrypoint, dispatch, REPL primitives, system detection
investigation.go     generic types (Investigation, Question, GuideStep, ...),
                     registry, askQuestion, printCommands
snapshot.go          Value, Observation, Snapshot, formatting
sample.go            per-thread state-time sampler (the unique TSA primitive)
executing.go         Executing state: observations, extractors, recall fns,
                     synthesis rules, command reference, guide steps
runnable.go          Runnable state: same shape as executing.go
anonpaging.go        Anonymous Paging state: same shape
sleeping.go          Sleeping state: same shape
lock.go              Lock state: same shape
idle.go              Idle state: same shape
guide.go             guided walkthrough flow
practice.go          free-form REPL flow
handoff.go           handoff suggestion logic from snapshot to next tool
synopsis.go          end-of-session synopsis and state-distribution summary
*_test.go            unit tests for parsers, extractors, synthesis rules,
                     and sampler aggregation
```

The state-per-file layout matches `use-tool`'s resource-per-file layout, so
the learning curve for contributors moving between the tools is small.

## Question Types

Same shape as `use-tool`:

| Type | Tests | Answer source |
|---|---|---|
| Comprehension | "Can you read this output?" | Fixed (e.g. what does the `D` state code mean) |
| Recall | "Did you actually look at it?" | The learner's captured data |
| Synthesis | "Do these numbers cohere?" | Logical rules over observed values |
| Handoff | "Where would you go next, given this distribution?" | State-to-tool mapping |

The Handoff type is new to `tsa-tool` and is the closest thing to a TSA
methodology-purity check — given a sampled distribution, can the learner pick
the right next tool, and justify it from the evidence?

## What the Tool Does Not Do

- **No load generation.** Like `use-tool`, the tool reads the live system;
  it does not put threads into specific states. Pair with `stress-ng`,
  application load, or — eventually — engineered scenarios from a separate
  scenario tool.
- **No root-cause claims.** The tool reports which state a thread spent
  time in. It does not claim the *reason* the thread was in that state. The
  reason is what the handoff investigation produces.
- **No replacement of `offcputime` or `perf`.** Where BCC or `perf` already
  produces the right view, the tool shells out and parses; it does not
  reimplement scheduler tracing.
- **No long-running daemon mode.** Snapshot windows are short (default 30s)
  and one-shot.
- **No microstate-accuracy claim.** Sampled state distributions are honest
  estimates, not exact accounting.

## Scope Intentionally Left Out (MVP)

- Per-thread visualizations (heat maps, frequency trails). These are useful
  but live in a follow-on.
- Java / managed-runtime thread state mapping (JVM thread states, GC threads).
  The MVP targets native and kernel threads.
- Differential state distributions ("before fix vs. after fix"). Possibly
  later.

## MVP Milestones

1. CLI scaffold, dispatch, version, help, list. **(this skeleton)**
2. Per-state command references (`commands` / `commands <state>`).
3. Sampler: `sample` reads `/proc/<pid>/task/*/status` over a window, emits
   per-state fractions.
4. Sampler v2: incorporate `schedstat` deltas and `cpu.stat` cgroup throttling.
5. Per-state guide flows for the two most pedagogically important states
   first (Executing, Runnable), then the remaining four.
6. Practice REPL with `evaluate`, `report`, `handoff`, `commands`, `sample`
   builtins.
7. Handoff suggestion logic — deterministic mapping from snapshot to next
   tool, with evidence attached.
8. Synopsis: end-of-session summary including state distribution and
   recommended handoff.
9. Tests for sampler aggregation, state-code parsing, and handoff rules.

The MVP should not require root for `sample` against a process the user
owns. BCC integration (which does require root) is a v2 enhancement.

## Pedagogical Posture

Same conservative style as the other tools:

- Report what was observed, not what state the system is "supposed" to be in.
- Distinguish facts (sampled fractions, raw schedstat) from interpretation
  (dominant state, suggested handoff).
- Make handoffs concrete and runnable (paste-able commands).
- Test reading and reasoning ("which state dominated?") and discrimination
  ("USE or TSA — which would you start with here?"), not memorized scenario
  patterns.

Once a scenario library exists, `tsa-tool` will be one of the four tools the
dojo interleaves between. The training modes (`guide`, `practice`) live in
the tool; the summative assessment lives outside it.
