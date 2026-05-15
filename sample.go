package main

import (
	"flag"
	"fmt"
	"os"
)

// Sample is a sampled per-thread state-time distribution. It is the unique
// primitive tsa-tool contributes; everything else delegates to use-tool or
// flame-tool once the dominant state is identified.
//
// On Linux there is no microstate accounting, so a sample is an estimate
// assembled from /proc/<pid>/task/<tid>/{status,schedstat,stack} polled over
// a window, optionally augmented by BCC tools (offcputime, runqlat).
type Sample struct {
	PID         int    // -1 means system-wide
	Duration    int    // seconds
	Threads     []ThreadObservation
	BCCEnriched bool
}

type ThreadObservation struct {
	TID         int
	Comm        string
	StateCounts map[string]int // raw count of samples in each state
	TotalSamples int
}

// Distribution returns the per-state fraction of thread time across all
// observed threads. Always returns the six canonical state names.
func (s *Sample) Distribution() map[string]float64 {
	if s == nil {
		return nil
	}
	total := 0
	totals := map[string]int{}
	for _, t := range s.Threads {
		for state, count := range t.StateCounts {
			totals[state] += count
			total += count
		}
	}
	out := map[string]float64{
		"executing":   0,
		"runnable":    0,
		"anon-paging": 0,
		"sleeping":    0,
		"lock":        0,
		"idle":        0,
	}
	if total == 0 {
		return out
	}
	for state, count := range totals {
		out[state] = float64(count) / float64(total)
	}
	return out
}

// DominantState returns the name of the state with the largest fraction,
// excluding Idle by default. Returns "" if no sample is available.
func (s *Sample) DominantState(includeIdle bool) string {
	if s == nil {
		return ""
	}
	dist := s.Distribution()
	best := ""
	bestVal := -1.0
	for state, frac := range dist {
		if state == "idle" && !includeIdle {
			continue
		}
		if frac > bestVal {
			bestVal = frac
			best = state
		}
	}
	return best
}

func cmdSample(args []string) {
	fs := flag.NewFlagSet("sample", flag.ExitOnError)
	pid := fs.Int("pid", -1, "process to sample (omit or use --all for system-wide)")
	all := fs.Bool("all", false, "system-wide sampling")
	duration := fs.Int("duration", 30, "sample window in seconds")
	_ = fs.Parse(args)

	if *all {
		*pid = -1
	}
	if *pid < 0 && !*all {
		fmt.Fprintln(os.Stderr, "tsa-tool sample: pass --pid <PID> or --all")
		os.Exit(2)
	}

	fmt.Fprintln(os.Stderr, "tsa-tool sample: not yet implemented (skeleton)")
	fmt.Fprintf(os.Stderr, "  would sample PID=%d for %ds, classify each thread per poll\n", *pid, *duration)
	fmt.Fprintln(os.Stderr, "  by reading /proc/<pid>/task/<tid>/status and assembling state fractions.")
	os.Exit(2)
}

// classifyProcState maps a Linux /proc/<pid>/task/<tid>/status State: code to
// one of the six TSA state buckets. The mapping is intentionally lossy:
//   R   → executing OR runnable (disambiguated by run-queue evidence)
//   S   → sleeping OR idle      (disambiguated by stack / app heuristics)
//   D   → sleeping              (uninterruptible disk/network wait)
//   T,t → not modeled here      (stopped/traced)
//   Z   → not modeled here      (zombie)
//
// This is a stub. The real classifier needs schedstat deltas to split R into
// executing-vs-runnable, and stack inspection to split S into sleeping-vs-idle.
// TODO: implement.
func classifyProcState(code string) string {
	switch code {
	case "R":
		return "executing" // optimistic; needs run-queue evidence to be correct
	case "S":
		return "sleeping" // pessimistic; many S threads are idle
	case "D":
		return "sleeping"
	default:
		return ""
	}
}
