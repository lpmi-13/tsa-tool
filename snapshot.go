package main

import (
	"fmt"
	"math"
	"strings"
)

// Value mirrors use-tool's Value: a single observation, optionally with a
// distribution of samples, plus unit and free-text annotations.
type Value struct {
	Number  float64
	Samples []float64
	Unit    string
	Text    string
	Note    string
}

func (v Value) Mean() float64 {
	if len(v.Samples) == 0 {
		return math.NaN()
	}
	sum := 0.0
	for _, x := range v.Samples {
		sum += x
	}
	return sum / float64(len(v.Samples))
}

type Observation struct {
	Name    string
	Title   string
	Section string // "Sample", "Drill-down"
	Extract func(SystemInfo, []CapturedCommand, *Sample) (Value, bool)
	Recall  func(Value) []Question
}

type Snapshot struct {
	State    string // which state this snapshot is from (or "" for full TSA)
	Sections []SnapshotSection
	Values   map[string]Value
	// StateDistribution is only populated when a sample exists; it is the
	// per-state fraction of thread time observed during the sample window.
	StateDistribution map[string]float64
}

type SnapshotSection struct {
	Title string
	Items []SnapshotItem
}

type SnapshotItem struct {
	Title string
	Value Value
}

func (s *Session) Snapshot() Snapshot {
	grouped := map[string][]SnapshotItem{}
	values := map[string]Value{}
	for _, obs := range s.Investigation.Observations {
		v, ok := obs.Extract(s.System, s.Captured, s.LastSample)
		if !ok {
			continue
		}
		grouped[obs.Section] = append(grouped[obs.Section], SnapshotItem{Title: obs.Title, Value: v})
		values[obs.Name] = v
	}
	var sections []SnapshotSection
	for _, name := range []string{"Sample", "Drill-down"} {
		if items, ok := grouped[name]; ok {
			sections = append(sections, SnapshotSection{Title: name, Items: items})
		}
	}
	snap := Snapshot{
		State:    s.Investigation.Name,
		Sections: sections,
		Values:   values,
	}
	if s.LastSample != nil {
		snap.StateDistribution = s.LastSample.Distribution()
	}
	return snap
}

func (s Snapshot) Print() {
	fmt.Println()
	fmt.Println(strings.Repeat("=", 60))
	if len(s.StateDistribution) > 0 {
		fmt.Println("Thread state distribution (sampled):")
		for _, name := range []string{"executing", "runnable", "anon-paging", "sleeping", "lock", "idle"} {
			pct, ok := s.StateDistribution[name]
			if !ok {
				continue
			}
			fmt.Printf("  %-12s %5.1f%%\n", name, pct*100)
		}
		fmt.Println()
	}
	for _, sec := range s.Sections {
		fmt.Println(sec.Title)
		for _, it := range sec.Items {
			fmt.Printf("  %-30s %s\n", it.Title, formatValue(it.Value))
		}
		fmt.Println()
	}
}

func formatValue(v Value) string {
	if v.Text != "" {
		return v.Text
	}
	if math.IsNaN(v.Number) {
		return "—"
	}
	return fmt.Sprintf("%g%s", v.Number, v.Unit)
}
