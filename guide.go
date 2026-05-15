package main

import (
	"fmt"
	"os"
)

// cmdGuide dispatches `tsa-tool guide [state]`.
//
// Without an argument: the full TSA walkthrough — sample, identify dominant
// state, drill into that state. This is the methodologically faithful flow
// and the one a learner should reach for first.
//
// With a state argument: drill directly into that state's investigation.
// This is the training-mode entry point for a specific state.
func cmdGuide(args []string) {
	if len(args) == 0 {
		fullTSAGuide()
		return
	}
	inv, err := getInvestigation(args[0])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	si := detectSystem()
	s := &Session{Investigation: inv, System: si}

	fmt.Printf("\n=== %s — guided walkthrough ===\n", inv.Title)
	fmt.Println(inv.Description)
	fmt.Printf("\nDetected system: %d logical CPU%s. Root: %v.\n", si.NumCPU, plural(si.NumCPU), si.IsRoot)
	fmt.Println("At each step, run the suggested command (or an alternative). Type `skip` to move on, `exit` to quit.")

	if inv.StepsFn == nil {
		fmt.Println("\n[stub: this state's StepsFn is not implemented yet — see PLAN.md]")
		fmt.Printf("Handoff once confirmed: %s\n", inv.HandoffSuggestion)
		return
	}

	steps := inv.StepsFn(si)
	for i, step := range steps {
		printGuideStepHeader(i+1, len(steps), step)
		runOneGuideStep(s, step)
		if step.Teaching != "" {
			fmt.Println()
			fmt.Println("--- Teaching note ---")
			fmt.Println(step.Teaching)
		}
	}

	fmt.Println("\n--- Snapshot ---")
	s.Snapshot().Print()
	fmt.Printf("Suggested handoff: %s\n", inv.HandoffSuggestion)
}

// fullTSAGuide is the unique entry point that exercises TSA-as-methodology:
// sample first, then drill into whatever state dominates.
//
// TODO: implement. For now, prints what it would do.
func fullTSAGuide() {
	fmt.Println("=== TSA — full walkthrough ===")
	fmt.Println()
	fmt.Println("This mode is not yet implemented. The intended flow is:")
	fmt.Println("  1. Ask for a target PID (or --all for system-wide).")
	fmt.Println("  2. Sample the per-thread state distribution over a short window.")
	fmt.Println("  3. Identify the dominant non-Idle state.")
	fmt.Println("  4. Drill into that state's investigation (handoff guidance + reasoning).")
	fmt.Println()
	fmt.Println("Until this is built, use `tsa-tool guide <state>` to practice a single")
	fmt.Println("state's investigation, or `tsa-tool commands` for the full reference.")
}

func printGuideStepHeader(n, total int, step GuideStep) {
	fmt.Printf("\n--- Step %d/%d: %s ---\n", n, total, step.Name)
	fmt.Println(step.Intro)
	fmt.Printf("Suggested: %s\n", step.Suggested)
	for _, alt := range step.Alternatives {
		fmt.Printf("Alternative: %s\n", alt)
	}
}

// runOneGuideStep accepts shell commands at a `[guide] $` prompt until the
// learner produces a recognized capture or types `skip`. The full inline-
// question logic from use-tool's guide.go is intentionally not ported yet —
// this is the structural placeholder.
//
// TODO: port the inline-question / chooseGuideQuestions flow from use-tool.
func runOneGuideStep(s *Session, step GuideStep) {
	for {
		fmt.Print("[guide] $ ")
		line, ok := readLine()
		if !ok {
			return
		}
		if line == "" {
			continue
		}
		if line == "skip" {
			return
		}
		if line == "exit" || line == "quit" {
			fmt.Println("Exiting.")
			os.Exit(0)
		}
		c := s.runAndCapture(line)
		if step.AcceptAny && !c.Failed {
			return
		}
		// Without inline questions implemented yet, any non-failed command
		// completes the step.
		if !c.Failed {
			return
		}
		fmt.Println("(Command failed; fix it and try again, or `skip`.)")
	}
}
