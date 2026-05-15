package main

import (
	"fmt"
	"os"
)

// cmdPractice dispatches `tsa-tool practice [state]`.
//
// Without an argument: opens a state-agnostic REPL where the learner can
// sample, run commands, and ask for handoff suggestions based on whatever
// they've captured.
//
// With a state argument: opens a REPL with one state's Investigation loaded
// (mirrors use-tool's `practice <resource>`).
func cmdPractice(args []string) {
	si := detectSystem()
	var inv *Investigation
	if len(args) > 0 {
		var err error
		inv, err = getInvestigation(args[0])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}
	s := &Session{Investigation: inv, System: si}

	if inv == nil {
		fmt.Println("\n=== tsa-tool — practice (full TSA) ===")
		fmt.Println("Free-form thread-state investigation. Builtins: sample, report, handoff,")
		fmt.Println("commands, evaluate, help, exit.")
	} else {
		fmt.Printf("\n=== %s — practice ===\n", inv.Title)
		fmt.Println(inv.Description)
		fmt.Println("Builtins: report, commands, evaluate, handoff, help, exit.")
	}
	fmt.Printf("Detected system: %d logical CPU%s. Root: %v.\n", si.NumCPU, plural(si.NumCPU), si.IsRoot)
	fmt.Println()

	practiceLoop(s)
}

func practiceLoop(s *Session) {
	for {
		fmt.Print("[practice] $ ")
		line, ok := readLine()
		if !ok {
			return
		}
		if line == "" {
			continue
		}
		switch line {
		case "exit", "quit":
			return
		case "help":
			fmt.Println("Builtins: sample, report, commands, evaluate, handoff, help, exit.")
			fmt.Println("Anything else is run as a shell command on this live system.")
		case "sample":
			fmt.Println("[stub: sampler not implemented; see sample.go and PLAN.md]")
		case "report":
			if s.Investigation == nil {
				fmt.Println("(No state-specific investigation loaded; snapshot is sampler-only.)")
				continue
			}
			s.Snapshot().Print()
		case "commands":
			if s.Investigation == nil {
				for _, name := range stateNames() {
					printCommands(investigations[name], s.System)
				}
			} else {
				printCommands(s.Investigation, s.System)
			}
		case "evaluate":
			fmt.Println("[stub: evaluate not implemented; see guide.go runOneGuideStep TODO]")
		case "handoff":
			suggestHandoff(s)
		default:
			s.runAndCapture(line)
		}
	}
}

// suggestHandoff prints the next-tool recommendation for the dominant
// non-Idle state in the most recent sample. With no sample, prints the
// reference mapping. TODO: produce evidence-attached suggestions.
func suggestHandoff(s *Session) {
	if s.LastSample == nil {
		fmt.Println("No sample available yet. Run `sample` first.")
		fmt.Println()
		fmt.Println("Reference state → handoff mapping:")
		for _, name := range stateNames() {
			fmt.Printf("  %-12s  %s\n", name, investigations[name].HandoffSuggestion)
		}
		return
	}
	dominant := s.LastSample.DominantState(false)
	if dominant == "" {
		fmt.Println("Sample did not identify a dominant non-Idle state.")
		return
	}
	inv := investigations[dominant]
	fmt.Printf("Dominant non-Idle state: %s\n", dominant)
	fmt.Printf("Suggested handoff: %s\n", inv.HandoffSuggestion)
}
