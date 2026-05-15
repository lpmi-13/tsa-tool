package main

import (
	"fmt"
	"math/rand"
	"sort"
	"strings"
	"time"
)

// Investigation is one thread state's worth of TSA scaffolding: how to guide a
// learner through investigating the state, which commands belong to it, what
// observations the harness can extract from captured output, and what
// synthesis rules apply across observations.
//
// The shape intentionally mirrors use-tool's Investigation so a learner moving
// between the two tools sees the same structure.
type Investigation struct {
	Name           string
	Title          string
	Description    string
	StepsFn        func(SystemInfo) []GuideStep
	Extractors     []Extractor
	Observations   []Observation
	SynthesisRules []SynthesisRule
	Commands       []CommandRef
	// HandoffSuggestion is the canonical next move when this state dominates
	// the sampled distribution. e.g. "flame-tool record --pid <PID> ..."
	HandoffSuggestion string
}

type GuideStep struct {
	Name               string
	Intro              string
	Suggested          string
	Alternatives       []string
	QuestionsFn        func(SystemInfo, CapturedCommand) []Question
	QuestionCount      int
	AcceptAny          bool
	EmptyOutputMessage string
	Teaching           string
}

type Extractor struct {
	BaseCmd     string
	QuestionsFn func(SystemInfo, CapturedCommand) []Question
}

type Question struct {
	Stem        string
	Correct     string
	Distractors []string
}

type QuestionResult struct {
	Correct bool
	Quit    bool
	Skipped bool
}

type SynthesisRule struct {
	Requires []string
	Generate func(SystemInfo, map[string]Value) (Question, bool)
}

type CommandRef struct {
	Cmd                 string
	Section             string // "Sample", "Drill-down", "Handoff"
	Summary             string
	Requires            []string
	HideWhenUnavailable bool
}

// investigations registers all six thread-state investigations. The state
// names here are the values accepted by `tsa-tool guide <state>` etc.
var investigations = map[string]*Investigation{
	"executing":    executingInvestigation,
	"runnable":     runnableInvestigation,
	"anon-paging":  anonPagingInvestigation,
	"sleeping":     sleepingInvestigation,
	"lock":         lockInvestigation,
	"idle":         idleInvestigation,
}

var appRand = rand.New(rand.NewSource(time.Now().UnixNano()))

func stateNames() []string {
	out := make([]string, 0, len(investigations))
	for k := range investigations {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func getInvestigation(name string) (*Investigation, error) {
	inv, ok := investigations[name]
	if !ok {
		return nil, fmt.Errorf("unknown state %q (available: %s)", name, strings.Join(stateNames(), ", "))
	}
	return inv, nil
}

func printCommands(inv *Investigation, si SystemInfo) {
	fmt.Printf("\n%s — command reference\n", inv.Title)
	fmt.Println(strings.Repeat("=", 60))
	bySection := map[string][]CommandRef{}
	for _, c := range inv.Commands {
		bySection[c.Section] = append(bySection[c.Section], c)
	}
	for _, sec := range []string{"Sample", "Drill-down", "Handoff"} {
		cmds, ok := bySection[sec]
		if !ok {
			continue
		}
		fmt.Printf("\n%s\n%s\n", sec, strings.Repeat("-", len(sec)))
		for _, c := range cmds {
			if status := commandStatus(c, si); status != "" {
				if c.HideWhenUnavailable {
					continue
				}
				fmt.Printf("\n  %s  [%s]\n", c.Cmd, status)
			} else {
				fmt.Printf("\n  %s\n", c.Cmd)
			}
			for _, line := range strings.Split(c.Summary, "\n") {
				fmt.Printf("      %s\n", line)
			}
		}
	}
	fmt.Println()
}

func commandStatus(c CommandRef, si SystemInfo) string {
	var missing []string
	for _, req := range c.Requires {
		if !requirementAvailable(req, si) {
			missing = append(missing, req+" not found")
		}
	}
	if len(missing) == 0 {
		return ""
	}
	return "unavailable: " + strings.Join(missing, ", ")
}

func requirementAvailable(req string, si SystemInfo) bool {
	switch req {
	case "pidstat":
		return si.HasPidstat
	case "perf":
		return si.HasPerf
	case "offcputime":
		return si.HasOffcpu
	case "runqlat":
		return si.HasRunqlat
	case "psi":
		return si.HasPSI
	case "cgroup-v2":
		return si.HasCgroupV2
	case "root":
		return si.IsRoot
	default:
		return haveCmd(req)
	}
}
