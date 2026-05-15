package main

// sleepingInvestigation covers the Sleeping state: the thread is off-CPU
// waiting on I/O, network, or a page-in. Distinguishing Sleeping from Idle is
// the hard part on Linux (the kernel does not track an Idle state natively).
//
// Investigation here is primarily about off-CPU stack collection — what is
// the thread blocked on — which canonically comes from BCC's offcputime, or
// scheduler tracing via `perf sched`.
//
// STUB. TODO:
//   - StepsFn: ps -eLo wchan, /proc/<pid>/stack, offcputime
//   - Extractors: offcputime folded output (stack with blocked time)
//   - Observations: sleeping fraction, top blocking syscall, top blocking stack
//   - Commands: full Sample / Drill-down / Handoff sections
//
// Note: "is this Sleeping or Idle?" is a discrimination skill the guide
// should explicitly teach (epoll_wait, accept, futex with no contender, etc.
// are all idle-by-design even though the kernel calls them Sleeping).
var sleepingInvestigation = &Investigation{
	Name:  "sleeping",
	Title: "Sleeping — off-CPU on I/O, network, or page-in",
	Description: "The thread is off-CPU waiting for an event. The investigation\n" +
		"question is: what is it blocked on, and is the block legitimate work\n" +
		"or idle waiting? The handoff is flame-tool's off-CPU mode; the resource\n" +
		"USE path may also apply depending on what the block is for.",
	HandoffSuggestion: "flame-tool record --mode offcpu --pid <PID> --duration 30s --out sleeping.svg",
	Commands: []CommandRef{
		{
			Section: "Sample",
			Cmd:     "ps -eLo pid,tid,stat,wchan,comm | awk '$1 == <PID>'",
			Summary: "Per-thread blocking-point (wchan) for the target. Cheap, gives a\nrough first read on whether threads are blocked in epoll, futex,\nio_schedule, etc.",
		},
		{
			Section: "Sample",
			Cmd:     "cat /proc/<PID>/task/<TID>/stack",
			Summary: "Kernel stack at the current blocking point for one thread. Same\nidea as wchan but with full call path.",
			Requires: []string{"root"},
		},
		{
			Section: "Drill-down",
			Cmd:     "offcputime-bpfcc -d -f -p <PID> 30 > offcpu.folded",
			Summary: "Aggregate off-CPU stacks with blocked time over the window. The\nfolded output feeds directly into flame-tool render.",
			Requires: []string{"offcputime", "root"},
		},
		{
			Section: "Handoff",
			Cmd:     "flame-tool record --mode offcpu --pid <PID> --duration 30s --out sleeping.svg",
			Summary: "Canonical next move once Sleeping dominates. Read for breadth\n(stacks with most blocked time), not for depth.",
		},
	},
}
