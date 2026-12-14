// Command tapewise is an interactive, educational Turing Machine simulator.
//
// It runs deterministic single-tape Turing Machines that recognise regular
// languages and lets the user step through a computation one clock cycle at
// a time, or run it to completion.
//
// Usage:
//
//	tapewise                         interactive menu
//	tapewise -m orf                  interactive, starting on a machine
//	tapewise -m pairs -i aabaa       batch: print full trace, exit 0=accept 1=reject
//	tapewise -list                   list machines
//	tapewise -m orf -table           print a machine's definition and δ table
package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"tapewise/tm"
)

const (
	exitAccept = 0
	exitReject = 1
	exitError  = 2
)

func main() {
	machineID := flag.String("m", "", "machine to load (orf, bookend, pairs)")
	input := flag.String("i", "", "input string; with -m runs in batch mode and prints the trace (use 'eps' for ε)")
	list := flag.Bool("list", false, "list available machines and exit")
	table := flag.Bool("table", false, "print the formal definition and transition table of -m and exit")
	noColor := flag.Bool("no-color", false, "disable ANSI colours")
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Turing Machine Simulator\n\nUsage:\n  tapewise [flags]\n\nFlags:\n")
		flag.PrintDefaults()
	}
	flag.Parse()

	useColor = !*noColor && os.Getenv("NO_COLOR") == "" && isTerminal(os.Stdout)

	// Validate every built-in machine at start-up (determinism + totality).
	for _, d := range tm.All() {
		if err := d.Validate(); err != nil {
			fmt.Fprintln(os.Stderr, "invalid machine definition:", err)
			os.Exit(exitError)
		}
	}

	out := os.Stdout
	if *list {
		listMachines(out)
		return
	}

	var def *tm.Definition
	if *machineID != "" {
		def = tm.Lookup(*machineID)
		if def == nil {
			fmt.Fprintf(os.Stderr, "unknown machine %q\n", *machineID)
			listMachines(os.Stderr)
			os.Exit(exitError)
		}
	}

	inputSet := false
	flag.Visit(func(f *flag.Flag) {
		if f.Name == "i" {
			inputSet = true
		}
	})

	switch {
	case *table:
		if def == nil {
			fmt.Fprintln(os.Stderr, "-table needs -m <machine>")
			os.Exit(exitError)
		}
		printDefinition(out, def)
		fmt.Fprintln(out)
		printTable(out, def, "", 0)
	case inputSet:
		if def == nil {
			fmt.Fprintln(os.Stderr, "-i needs -m <machine>")
			os.Exit(exitError)
		}
		os.Exit(batch(out, def, normalizeInput(*input)))
	default:
		interactive(os.Stdin, out, def)
	}
}

func isTerminal(f *os.File) bool {
	fi, err := f.Stat()
	return err == nil && fi.Mode()&os.ModeCharDevice != 0
}

func listMachines(w io.Writer) {
	fmt.Fprintln(w, "Available machines:")
	for i, d := range tm.All() {
		fmt.Fprintf(w, "  %d) %-7s %s\n", i+1, d.ID, d.Title)
	}
}

func normalizeInput(s string) string {
	s = strings.TrimSpace(s)
	if s == "eps" || s == "ε" || s == `""` {
		return ""
	}
	return s
}

// batch runs one input to completion, printing a trace. Returns the exit code.
func batch(w io.Writer, def *tm.Definition, input string) int {
	m, err := tm.New(def)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return exitError
	}
	if err := m.Load(input); err != nil {
		fmt.Fprintln(os.Stderr, "invalid input:", err)
		printInputRules(os.Stderr, def)
		return exitError
	}
	runTrace(w, m)
	if m.Status() == tm.Accepted {
		return exitAccept
	}
	return exitReject
}

func runTrace(w io.Writer, m *tm.Machine) {
	rule(w, "Trace: "+m.Def.Title)
	fmt.Fprintf(w, "  %4s  %-6s %-32s %s\n", "step", "state", "rule applied", "tape ([ ] = head)")
	printTraceLine(w, m)
	for m.Step() {
		printTraceLine(w, m)
	}
	printVerdict(w, m)
}

// ---------------------------------------------------------------------------
// Interactive mode

type session struct {
	in  *bufio.Scanner
	out io.Writer
}

// ask prints a prompt and returns the trimmed line, or ok=false on EOF.
func (s *session) ask(prompt string) (string, bool) {
	fmt.Fprint(s.out, prompt)
	if !s.in.Scan() {
		fmt.Fprintln(s.out)
		return "", false
	}
	return strings.TrimSpace(s.in.Text()), true
}

func interactive(r io.Reader, w io.Writer, def *tm.Definition) {
	s := &session{in: bufio.NewScanner(r), out: w}
	fmt.Fprintln(w, bold("\n  TURING MACHINE SIMULATOR"))
	fmt.Fprintln(w, dim("  Deterministic single-tape TMs for regular languages"))
	for {
		if def == nil {
			var ok bool
			def, ok = s.chooseMachine()
			if !ok {
				fmt.Fprintln(w, "Goodbye.")
				return
			}
		}
		if quit := s.machineLoop(def); quit {
			fmt.Fprintln(w, "Goodbye.")
			return
		}
		def = nil
	}
}

func (s *session) chooseMachine() (*tm.Definition, bool) {
	all := tm.All()
	for {
		fmt.Fprintln(s.out)
		rule(s.out, "Main menu")
		for i, d := range all {
			fmt.Fprintf(s.out, "  %d) %-7s %s\n", i+1, d.ID, d.Title)
		}
		fmt.Fprintln(s.out, "  q) quit")
		line, ok := s.ask("\nChoose a machine [1-" + strconv.Itoa(len(all)) + "]: ")
		if !ok || line == "q" || line == ":q" {
			return nil, false
		}
		if n, err := strconv.Atoi(line); err == nil && n >= 1 && n <= len(all) {
			return all[n-1], true
		}
		if d := tm.Lookup(line); d != nil {
			return d, true
		}
		fmt.Fprintln(s.out, red("  Please enter a number from the list, a machine name, or q."))
	}
}

// machineLoop asks for input strings for one machine. Returns true to quit the program.
func (s *session) machineLoop(def *tm.Definition) bool {
	m, err := tm.New(def)
	if err != nil {
		fmt.Fprintln(s.out, red(err.Error()))
		return false
	}
	fmt.Fprintln(s.out)
	printDefinition(s.out, def)
	for {
		fmt.Fprintln(s.out)
		prompt := fmt.Sprintf("Input over %s (0-%d symbols, 'eps' = ε) or :t table, :b back, :q quit\n> ",
			tm.SetString(def.Input), tm.MaxInputLength)
		line, ok := s.ask(prompt)
		if !ok {
			return true
		}
		switch line {
		case ":q":
			return true
		case ":b":
			return false
		case ":t":
			printTable(s.out, def, "", 0)
			continue
		case ":h", ":i":
			printDefinition(s.out, def)
			continue
		}
		if err := m.Load(normalizeInput(line)); err != nil {
			fmt.Fprintln(s.out, red("  ✘ Invalid input: "+err.Error()))
			printInputRules(s.out, def)
			continue
		}
		switch s.stepLoop(m) {
		case "quit":
			return true
		case "back":
			return false
		}
	}
}

// stepLoop drives one computation. Returns "quit", "back" (to menu) or "" (new input).
func (s *session) stepLoop(m *tm.Machine) string {
	rule(s.out, "Simulation")
	printConfig(s.out, m)
	for {
		var prompt string
		if m.Status().Halted() {
			prompt = "\n[x] replay  [t] table  [n] new input  [b] menu  [q] quit\n> "
		} else {
			prompt = "\n[Enter/s] step  [r] run to end  [t] table  [x] restart  [n] new input  [b] menu  [q] quit\n> "
		}
		line, ok := s.ask(prompt)
		if !ok {
			return "quit"
		}
		switch strings.ToLower(line) {
		case "", "s":
			if m.Status().Halted() {
				fmt.Fprintln(s.out, dim("  The machine has halted. Press x to replay or n for a new input."))
				continue
			}
			m.Step()
			printConfig(s.out, m)
		case "r":
			if m.Status().Halted() {
				printVerdict(s.out, m)
				continue
			}
			fmt.Fprintf(s.out, "  %4s  %-6s %-32s %s\n", "step", "state", "rule applied", "tape ([ ] = head)")
			for m.Step() {
				printTraceLine(s.out, m)
			}
			printConfig(s.out, m)
		case "t":
			if next, ok := m.NextRule(); ok {
				printTable(s.out, m.Def, next.From, next.Read)
			} else {
				printTable(s.out, m.Def, "", 0)
			}
		case "x":
			m.Reset()
			rule(s.out, "Restarted")
			printConfig(s.out, m)
		case "n":
			return ""
		case "b":
			return "back"
		case "q":
			return "quit"
		default:
			fmt.Fprintln(s.out, red("  Unknown command."))
		}
	}
}
