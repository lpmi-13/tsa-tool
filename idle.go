package main

// idleInvestigation covers the Idle state: the thread is waiting for work to
// arrive. On Linux this is not a kernel-visible state — it manifests as
// Sleeping (epoll_wait, accept, blocking queue read) or as a quiet thread
// pool. The TSA method is explicit that Idle time is usually skipped in
// favour of investigating non-Idle states.
//
// The pedagogical purpose of this investigation is *negative*: teach the
// learner to recognize Idle-by-design and not waste time profiling threads
// that are working as designed.
//
// STUB. TODO:
//   - StepsFn: identify epoll_wait / accept / blocking-receive patterns,
//     compare client load (handoff to workload-tool)
//   - Observations: idle fraction (informational), idle-shaped stacks
//   - Commands: a smaller set than other states; the work isn't here.
var idleInvestigation = &Investigation{
	Name:  "idle",
	Title: "Idle — waiting for work",
	Description: "The thread is waiting for work, not stalled on a resource. The\n" +
		"investigation moves outward: workload-tool, client-side load, upstream\n" +
		"systems. Most of the time, Idle time should be excluded from analysis\n" +
		"in favour of the next-most-frequent state.",
	HandoffSuggestion: "workload-tool guide",
	Commands: []CommandRef{
		{
			Section: "Sample",
			Cmd:     "ps -eLo pid,tid,wchan,comm | awk '$1 == <PID>'",
			Summary: "Look for wchan values that are idle-by-design (ep_poll, poll_schedule_timeout,\nfutex_wait_queue_me without contention, do_accept).",
		},
		{
			Section: "Handoff",
			Cmd:     "workload-tool guide",
			Summary: "Canonical next move when Idle dominates: the work isn't here.\nCharacterize the workload (or the lack of it).",
		},
	},
}
