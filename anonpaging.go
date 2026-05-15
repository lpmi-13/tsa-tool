package main

// anonPagingInvestigation covers the Anonymous Paging state: runnable but
// waiting for memory residency. On Linux, "paging" in Gregg's TSA sense is
// what Linux calls "swapping" — anonymous pages being moved to/from swap.
//
// STUB. TODO:
//   - StepsFn: vmstat si/so, swapon -s, sar -B, /proc/pressure/memory
//   - Extractors: vmstat (memory columns), /proc/vmstat (pswpin/pswpout)
//   - Observations: anon-paging fraction, swap activity rate, PSI mem some/full
//   - Commands: full Sample / Drill-down / Handoff sections
var anonPagingInvestigation = &Investigation{
	Name:  "anon-paging",
	Title: "Anonymous Paging — waiting for memory residency",
	Description: "The thread is runnable but waiting for pages to come back into\n" +
		"memory. On Linux this is swap-in / swap-out activity. The handoff\n" +
		"is use-tool guide memory.",
	HandoffSuggestion: "use-tool guide memory",
	Commands: []CommandRef{
		{
			Section: "Sample",
			Cmd:     "vmstat 1 5",
			Summary: "Look at `si` and `so`. Sustained non-zero values are anonymous\npaging activity.",
		},
		{
			Section: "Sample",
			Cmd:     "cat /proc/pressure/memory",
			Summary: "PSI memory pressure. Sustained `some` indicates threads are stalled\non memory; sustained `full` indicates all threads are.",
			Requires: []string{"psi"},
		},
		{
			Section: "Handoff",
			Cmd:     "use-tool guide memory",
			Summary: "Canonical next move once anonymous paging is confirmed.",
		},
	},
}
