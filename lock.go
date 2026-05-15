package main

// lockInvestigation covers the Lock state: the thread is waiting to acquire a
// synchronization primitive. On Linux this is largely indistinguishable from
// Sleeping at the kernel level — both are off-CPU futex/mutex waits. The
// distinguishing feature is *who is holding the lock*, which requires either
// wakeup tracing or application-specific lock instrumentation.
//
// STUB. TODO:
//   - StepsFn: offcputime focused on futex waits, wakeuptime, app-specific
//     (e.g. perf lock for kernel locks)
//   - Extractors: offcputime / wakeuptime folded output
//   - Observations: lock fraction, top waiter stack, top waker stack
//   - Commands: full Sample / Drill-down / Handoff sections
var lockInvestigation = &Investigation{
	Name:  "lock",
	Title: "Lock — waiting on a synchronization primitive",
	Description: "The thread is off-CPU specifically waiting on a lock or futex. The\n" +
		"primary investigation is identifying both the waiter and the waker;\n" +
		"the handoff is flame-tool's off-CPU mode paired with wakeup tracing.",
	HandoffSuggestion: "flame-tool record --mode offcpu --pid <PID> --duration 30s --out lock.svg",
	Commands: []CommandRef{
		{
			Section: "Sample",
			Cmd:     "offcputime-bpfcc -d -f -p <PID> 30 | grep -A1 futex",
			Summary: "Off-CPU stacks filtered to futex-related waits. A reasonable first\ncut at \"is this thread blocked on a lock?\"",
			Requires: []string{"offcputime", "root"},
		},
		{
			Section: "Drill-down",
			Cmd:     "wakeuptime-bpfcc -p <PID> 30",
			Summary: "Who is waking the blocked thread. Pairing waiter + waker stacks is\nwhat lock analysis actually needs.",
			Requires: []string{"root"},
		},
		{
			Section: "Handoff",
			Cmd:     "flame-tool record --mode offcpu --pid <PID> --duration 30s --out lock.svg",
			Summary: "Canonical next move once Lock dominates. Pair with the wakeup view.",
		},
	},
}
