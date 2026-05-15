package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"runtime"
	"strings"
	"syscall"
)

const (
	appName = "tsa-tool"
	version = "0.0.1"
)

var stdin = bufio.NewReader(os.Stdin)

func main() {
	if len(os.Args) < 2 {
		usage(2)
	}
	exitOnSigint()

	switch os.Args[1] {
	case "guide":
		cmdGuide(os.Args[2:])
	case "practice":
		cmdPractice(os.Args[2:])
	case "commands":
		cmdCommands(os.Args[2:])
	case "sample":
		cmdSample(os.Args[2:])
	case "list":
		cmdList()
	case "version", "--version", "-v":
		fmt.Printf("%s %s\n", appName, version)
	case "help", "--help", "-h":
		usage(0)
	default:
		unknownCommand(os.Args[1])
	}
}

var topLevelCommands = []string{"guide", "practice", "commands", "sample", "list", "version", "help"}

func unknownCommand(name string) {
	fmt.Fprintf(os.Stderr, "unknown command %q\n", name)
	usage(2)
}

func usage(code int) {
	out := os.Stdout
	if code != 0 {
		out = os.Stderr
	}
	fmt.Fprintf(out, `%s %s — practice the TSA method on a live Linux system

New here? Run: tsa-tool guide

Usage:
  tsa-tool guide [state]        Full TSA walkthrough, or drill into one state
  tsa-tool practice [state]     Free-form investigation with assessment builtins
  tsa-tool sample [--pid PID]   Capture per-thread state-time distribution
  tsa-tool commands [state]     Reference for thread-state investigation commands
  tsa-tool list                 Show available states
  tsa-tool version              Print version
  tsa-tool help                 This message

Available states: %s
`, appName, version, strings.Join(stateNames(), ", "))
	os.Exit(code)
}

func cmdList() {
	for _, name := range stateNames() {
		fmt.Printf("  %-12s  %s\n", name, investigations[name].Title)
	}
}

func cmdCommands(args []string) {
	if len(args) == 0 {
		for _, name := range stateNames() {
			printCommands(investigations[name], detectSystem())
		}
		return
	}
	inv, err := getInvestigation(args[0])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	printCommands(inv, detectSystem())
}

type CapturedCommand struct {
	Cmd      string
	Output   string
	Failed   bool
	ExitCode int
}

type Session struct {
	Investigation *Investigation
	System        SystemInfo
	Captured      []CapturedCommand
	LastSample    *Sample
}

type SystemInfo struct {
	NumCPU       int
	HasPidstat   bool
	HasPerf      bool
	HasOffcpu    bool // BCC offcputime (bpfcc-tools)
	HasRunqlat   bool // BCC runqlat
	HasPSI       bool
	HasCgroupV2  bool
	IsRoot       bool
}

func detectSystem() SystemInfo {
	return SystemInfo{
		NumCPU:      runtime.NumCPU(),
		HasPidstat:  haveCmd("pidstat"),
		HasPerf:     haveCmd("perf"),
		HasOffcpu:   haveCmd("offcputime-bpfcc") || haveCmd("offcputime"),
		HasRunqlat:  haveCmd("runqlat-bpfcc") || haveCmd("runqlat"),
		HasPSI:      fileExists("/proc/pressure/cpu"),
		HasCgroupV2: fileExists("/sys/fs/cgroup/cgroup.controllers"),
		IsRoot:      os.Geteuid() == 0,
	}
}

func haveCmd(name string) bool {
	_, err := exec.LookPath(name)
	return err == nil
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// runCommand executes a shell command, streaming output to stdout/stderr
// while capturing it for later inspection. Intentionally simple compared to
// use-tool's version — the TSA-specific error filtering (BCC permissions,
// missing perf, etc.) will land here as the sampler matures.
func runCommand(cmdStr string) CapturedCommand {
	cmd := exec.Command("sh", "-c", cmdStr)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin
	err := cmd.Run()
	c := CapturedCommand{Cmd: cmdStr}
	if err != nil {
		c.Failed = true
		if ee, ok := err.(*exec.ExitError); ok {
			c.ExitCode = ee.ExitCode()
		} else {
			c.ExitCode = -1
		}
	}
	return c
}

func (s *Session) runAndCapture(cmdStr string) CapturedCommand {
	c := runCommand(cmdStr)
	if !c.Failed {
		s.Captured = append(s.Captured, c)
	}
	return c
}

func readLine() (string, bool) {
	line, err := stdin.ReadString('\n')
	if err != nil {
		return "", false
	}
	return strings.TrimSpace(line), true
}

func exitOnSigint() {
	ch := make(chan os.Signal, 1)
	signal.Notify(ch, syscall.SIGINT)
	go func() {
		for range ch {
			fmt.Fprintln(os.Stderr, "\nInterrupted. Exiting.")
			os.Exit(130)
		}
	}()
}

func plural(n int) string {
	if n == 1 {
		return ""
	}
	return "s"
}
