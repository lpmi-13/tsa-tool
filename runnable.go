package main

// runnableInvestigation covers the Runnable state: the thread is ready to run
// but waiting for a CPU. This is the canonical "CPU saturated" or "I am
// cgroup-throttled" state. Investigation directs to use-tool's CPU path, with
// an extra step for cgroup throttling that USE alone doesn't surface.
//
// STUB. TODO:
//   - StepsFn: mpstat sweep, vmstat r, runqlat (if BCC), cpu.stat throttling
//   - Extractors: mpstat, vmstat, cat /sys/fs/cgroup/.../cpu.stat
//   - Observations: runnable fraction, runqueue length, throttled_time delta
//   - Commands: full Sample / Drill-down / Handoff sections
var runnableInvestigation = &Investigation{
	Name:  "runnable",
	Title: "Runnable — run-queue latency",
	Description: "The thread is ready to run but waiting for a CPU. Investigate\n" +
		"system CPU saturation and cgroup CPU throttling; the handoff is\n" +
		"use-tool guide cpu (plus a throttling check).",
	HandoffSuggestion: "use-tool guide cpu",
	Commands: []CommandRef{
		{
			Section: "Sample",
			Cmd:     "vmstat 1 5",
			Summary: "Look at `r`. Sustained r > NumCPU is run-queue saturation.",
		},
		{
			Section: "Sample",
			Cmd:     "runqlat-bpfcc 10 1",
			Summary: "BCC: run-queue latency distribution. Tail latency here is the\nquantitative form of Runnable time.",
			Requires: []string{"runqlat", "root"},
		},
		{
			Section: "Drill-down",
			Cmd:     "cat /sys/fs/cgroup/$(cat /proc/<PID>/cgroup | head -1 | cut -d: -f3)/cpu.stat",
			Summary: "Cgroup CPU throttling. nr_throttled and throttled_time identify\ncgroup-imposed Runnable time that is invisible to vmstat.",
			Requires: []string{"cgroup-v2"},
		},
		{
			Section: "Handoff",
			Cmd:     "use-tool guide cpu",
			Summary: "Canonical next move once Runnable is confirmed.",
		},
	},
}
