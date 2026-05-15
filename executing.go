package main

// executingInvestigation covers the Executing state: the thread is on-CPU.
// Investigation here is about *what code* is running, which is canonically
// answered by on-CPU flame graphs. tsa-tool does not capture flame graphs
// itself — that work belongs to flame-tool. What tsa-tool teaches is:
//
//   1. How to confirm the state really is Executing (vs. Runnable masquerading
//      under a high %CPU because the thread keeps getting rescheduled).
//   2. The split between user and system CPU time, which directs whether to
//      profile user-space stacks or kernel stacks.
//   3. The handoff to flame-tool, with the right flags.
var executingInvestigation = &Investigation{
	Name:  "executing",
	Title: "Executing — on-CPU thread time",
	Description: "The thread is running on a CPU. The investigation question is:\n" +
		"\"what code is it running, and is that code efficient?\"\n" +
		"tsa-tool teaches confirming the state and choosing the right profile;\n" +
		"the profile itself is captured by flame-tool.",
	StepsFn:           executingSteps,
	Extractors:        executingExtractors,
	Observations:      executingObservations,
	Commands:          executingCommands,
	HandoffSuggestion: "flame-tool record --pid <PID> --duration 30s --out executing.svg",
}

func executingSteps(si SystemInfo) []GuideStep {
	steps := []GuideStep{
		{
			Name: "confirm-on-cpu",
			Intro: "Step 1: confirm the target thread is actually executing, not just\n" +
				"runnable. Per-thread %CPU close to 100% is consistent with both;\n" +
				"the way to disambiguate is to compare to run-queue evidence.",
			Suggested: "pidstat -t -p <PID> 1 3",
			Teaching: "A thread reporting near 100% %CPU while the system also reports\n" +
				"high run-queue length (vmstat r > NumCPU) may be losing time to\n" +
				"Runnable. If r is low and the thread is hot, Executing is the\n" +
				"correct lens.",
		},
		{
			Name: "user-vs-system",
			Intro: "Step 2: split user and system time. They direct to different\n" +
				"profile targets.",
			Suggested: "pidstat -t -u -p <PID> 1 3",
			Teaching: "%usr time → profile user stacks. %system time → profile kernel\n" +
				"stacks; consider syscall rate (strace -c or perf stat -e syscalls:*)\n" +
				"before profiling, because high system time often points at syscall\n" +
				"volume rather than slow kernel code.",
		},
		{
			Name:               "handoff",
			Intro:              "Step 3: capture the on-CPU flame graph with flame-tool.",
			Suggested:          "flame-tool record --pid <PID> --duration 30s --out executing.svg",
			AcceptAny:          true,
			EmptyOutputMessage: "Run the suggested command in another terminal; this step is the handoff.",
			Teaching: "The flame graph attributes on-CPU time to code paths. Read it for\n" +
				"width (time spent), not depth (call-stack depth). Wide leaves are\n" +
				"the hot code.",
		},
	}
	return steps
}

var executingExtractors = []Extractor{
	{BaseCmd: "pidstat", QuestionsFn: pidstatExecutingQuestions},
}

// pidstatExecutingQuestions is a placeholder. Real implementation will parse
// pidstat -t output (per-thread CPU breakdown) and generate comprehension
// questions about which thread is hot and what %usr vs %system means.
// TODO: implement parsing + question generation.
func pidstatExecutingQuestions(si SystemInfo, c CapturedCommand) []Question {
	return nil
}

var executingObservations = []Observation{
	{
		Name:    "executing_fraction",
		Title:   "Fraction of thread time in Executing state",
		Section: "Sample",
		Extract: func(si SystemInfo, _ []CapturedCommand, samp *Sample) (Value, bool) {
			if samp == nil {
				return Value{}, false
			}
			dist := samp.Distribution()
			return Value{Number: dist["executing"] * 100, Unit: "%"}, true
		},
	},
}

var executingCommands = []CommandRef{
	{
		Section: "Sample",
		Cmd:     "pidstat -t -p <PID> 1 N",
		Summary: "Per-thread %CPU breakdown. Combined with vmstat r, helps confirm\nExecuting vs Runnable.",
		Requires: []string{"pidstat"},
	},
	{
		Section: "Sample",
		Cmd:     "ps -eLo pid,tid,stat,pcpu,comm | awk '$1 == <PID>'",
		Summary: "Per-thread current state code (R/S/D) and instantaneous %CPU.\nUse alongside the sampled distribution, not as a substitute.",
	},
	{
		Section: "Drill-down",
		Cmd:     "perf stat -p <PID> -- sleep 10",
		Summary: "Instruction count, IPC, cache misses for the target. High system time\nwith low IPC suggests memory-stall-bound user code.",
		Requires: []string{"perf"},
	},
	{
		Section: "Drill-down",
		Cmd:     "strace -c -p <PID> -f",
		Summary: "Syscall histogram. High system time with one or two dominant\nsyscalls reframes the investigation from \"slow kernel code\" to\n\"too many syscalls\".",
	},
	{
		Section: "Handoff",
		Cmd:     "flame-tool record --pid <PID> --duration 30s --out executing.svg",
		Summary: "Capture and render an on-CPU flame graph. This is the canonical\nnext move when Executing dominates.",
	},
}
