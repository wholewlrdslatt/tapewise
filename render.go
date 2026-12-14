package main

import (
	"fmt"
	"io"
	"strings"

	"tapewise/tm"
)

// ANSI styling, disabled with -no-color, NO_COLOR, or when stdout is not a terminal.
var useColor = true

func style(code, s string) string {
	if !useColor {
		return s
	}
	return "\x1b[" + code + "m" + s + "\x1b[0m"
}

func bold(s string) string   { return style("1", s) }
func dim(s string) string    { return style("2", s) }
func cyan(s string) string   { return style("36", s) }
func yellow(s string) string { return style("33", s) }
func green(s string) string  { return style("1;32", s) }
func red(s string) string    { return style("1;31", s) }

func rule(w io.Writer, title string) {
	line := strings.Repeat("─", 64)
	if title == "" {
		fmt.Fprintln(w, dim(line))
		return
	}
	pad := 64 - len([]rune(title)) - 4
	if pad < 0 {
		pad = 0
	}
	fmt.Fprintln(w, dim("── ")+bold(title)+" "+dim(strings.Repeat("─", pad)))
}

// printDefinition prints the formal 7-tuple and the input rules.
func printDefinition(w io.Writer, d *tm.Definition) {
	rule(w, "Machine: "+d.Title)
	fmt.Fprintf(w, "  Language     %s\n", d.Language)
	fmt.Fprintf(w, "  Regex        %s\n", d.Regex)
	fmt.Fprintf(w, "  How it works %s\n", wrap(d.Description, 14, 64))
	fmt.Fprintln(w)
	fmt.Fprintf(w, "  Q        = {%s}\n", strings.Join(d.States, ", "))
	fmt.Fprintf(w, "  Σ        = %s\n", tm.SetString(d.Input))
	fmt.Fprintf(w, "  Γ        = %s   (%c is the blank)\n", tm.SetString(d.TapeAlpha), tm.Blank)
	fmt.Fprintf(w, "  q0       = %s\n", d.Start)
	fmt.Fprintf(w, "  q_accept = %s\n", d.Accept)
	fmt.Fprintf(w, "  q_reject = %s\n", d.Reject)
	fmt.Fprintf(w, "  δ        = %d rules (type :t to view the table)\n", len(d.Rules))
	fmt.Fprintln(w)
	printInputRules(w, d)
}

func printInputRules(w io.Writer, d *tm.Definition) {
	rule(w, "Input rules")
	fmt.Fprintf(w, "  • Valid input symbols: %s  (anything else is refused)\n", yellow(tm.SetString(d.Input)))
	fmt.Fprintf(w, "  • Length: 0 to %d symbols. Type %s for the empty string ε.\n", tm.MaxInputLength, yellow("eps"))
	fmt.Fprintf(w, "  • Initial conditions: input written from cell 0; the rest of the %d-cell tape is blank (%c);\n", tm.TapeSize, tm.Blank)
	fmt.Fprintf(w, "    head on cell 0, state = %s.\n", d.Start)
	fmt.Fprintf(w, "  • The run is stopped after %d steps (infinite-loop guard).\n", tm.MaxSteps)
	fmt.Fprintf(w, "  • Try: %s (accept)   %s (reject)\n",
		green(quoteList(d.Accepts)), red(quoteList(d.Rejects)))
}

func quoteList(ws []string) string {
	out := make([]string, len(ws))
	for i, s := range ws {
		if s == "" {
			s = "ε"
		}
		out[i] = s
	}
	return strings.Join(out, " ")
}

// printTable prints the transition function δ as a state × symbol grid.
func printTable(w io.Writer, d *tm.Definition, hlState string, hlSym rune) {
	rule(w, "Transition table δ : (Q \\ {q_accept, q_reject}) × Γ → Q × Γ × {L, R}")
	cellW := 14
	stateW := 7
	for _, q := range d.States {
		if len(q)+2 > stateW {
			stateW = len(q) + 2
		}
	}
	idx := map[[2]string]tm.Rule{}
	for _, r := range d.Rules {
		idx[[2]string{r.From, string(r.Read)}] = r
	}
	fmt.Fprintf(w, "  %-*s", stateW, "state")
	for _, s := range d.TapeAlpha {
		fmt.Fprintf(w, "│ %-*s", cellW-2, "read "+string(s))
	}
	fmt.Fprintln(w)
	fmt.Fprintf(w, "  %s", strings.Repeat("─", stateW))
	for range d.TapeAlpha {
		fmt.Fprintf(w, "┼%s", strings.Repeat("─", cellW-1))
	}
	fmt.Fprintln(w)
	for _, q := range d.States {
		if q == d.Accept || q == d.Reject {
			continue
		}
		label := q
		if q == d.Start {
			label = "→" + q
		}
		fmt.Fprintf(w, "  %-*s", stateW, label)
		for _, s := range d.TapeAlpha {
			r := idx[[2]string{q, string(s)}]
			txt := fmt.Sprintf("%s,%c,%s", r.To, r.Write, r.Dir)
			padded := fmt.Sprintf("%-*s", cellW-2, txt)
			if q == hlState && s == hlSym {
				padded = style("7", padded) // reverse video = active rule
			}
			fmt.Fprintf(w, "│ %s", padded)
		}
		fmt.Fprintln(w)
	}
	fmt.Fprintln(w)
	fmt.Fprintln(w, "  State meanings:")
	for _, q := range d.States {
		fmt.Fprintf(w, "    %-6s %s\n", q, d.StateNotes[q])
	}
	fmt.Fprintf(w, "  Cell format: next-state, write-symbol, move.  %s marks q0.\n", "→")
	if hlState != "" {
		fmt.Fprintln(w, "  The highlighted cell is the rule the machine will apply next.")
	}
}

// printConfig shows the tape, head, state and active rules for the current configuration.
func printConfig(w io.Writer, m *tm.Machine) {
	const window = 24 // maximum cells shown at once
	n := m.UsedLength()
	start := 0
	if n > window {
		start = m.Head() - window/2
		if start < 0 {
			start = 0
		}
		if start+window > n {
			start = n - window
		}
		n = start + window
	}

	status := m.Status()
	var stateTxt string
	switch status {
	case tm.Accepted:
		stateTxt = green(m.State())
	case tm.Rejected, tm.StepLimit, tm.TapeOverflow:
		stateTxt = red(m.State())
	default:
		stateTxt = cyan(m.State())
	}
	fmt.Fprintf(w, "\n  Step %s   State %s   Head @ cell %s\n",
		bold(fmt.Sprint(m.Steps())), bold(stateTxt), bold(fmt.Sprint(m.Head())))

	var top, mid, bot, idx, ptr strings.Builder
	lead := "  "
	if start > 0 {
		lead = dim("… ")
	}
	top.WriteString("    ")
	mid.WriteString("  " + lead)
	bot.WriteString("    ")
	idx.WriteString("    ")
	ptr.WriteString("    ")
	for i := start; i < n; i++ {
		first := i == start
		if first {
			top.WriteString("┌───")
			mid.WriteString("│")
			bot.WriteString("└───")
		} else {
			top.WriteString("┬───")
			mid.WriteString("│")
			bot.WriteString("┴───")
		}
		sym := string(m.Cell(i))
		if i == m.Head() {
			mid.WriteString(style("1;7", " "+sym+" "))
			ptr.WriteString("  ▲ ")
		} else {
			mid.WriteString(" " + sym + " ")
			ptr.WriteString("    ")
		}
		idx.WriteString(dim(fmt.Sprintf("%3d ", i)))
	}
	top.WriteString("┐")
	mid.WriteString("│ " + dim("_ _ …"))
	bot.WriteString("┘")
	fmt.Fprintln(w, top.String())
	fmt.Fprintln(w, mid.String())
	fmt.Fprintln(w, bot.String())
	fmt.Fprintln(w, idx.String())
	fmt.Fprintln(w, strings.TrimRight(ptr.String(), " ")+" "+cyan(m.State()))

	if last := m.LastRule(); last != nil {
		fmt.Fprintf(w, "  Applied rule  %s\n", last)
	} else {
		fmt.Fprintf(w, "  Applied rule  %s\n", dim("(none yet — initial configuration)"))
	}
	if next, ok := m.NextRule(); ok {
		fmt.Fprintf(w, "  Next rule     %s\n", yellow(next.String()))
	}
	if status.Halted() {
		printVerdict(w, m)
	}
}

func printVerdict(w io.Writer, m *tm.Machine) {
	in := m.Input()
	if in == "" {
		in = "ε"
	}
	switch m.Status() {
	case tm.Accepted:
		fmt.Fprintf(w, "\n  %s  \"%s\" ∈ L   (%d steps)\n", green("✔ ACCEPT"), in, m.Steps())
	case tm.Rejected:
		fmt.Fprintf(w, "\n  %s  \"%s\" ∉ L   (%d steps)\n", red("✘ REJECT"), in, m.Steps())
	default:
		fmt.Fprintf(w, "\n  %s\n", red("■ "+m.Status().String()))
	}
}

// printTraceLine prints a single compact line for run-to-completion mode.
func printTraceLine(w io.Writer, m *tm.Machine) {
	var tape strings.Builder
	n := m.UsedLength()
	for i := 0; i < n; i++ {
		if i == m.Head() {
			tape.WriteString("[" + string(m.Cell(i)) + "]")
		} else {
			tape.WriteString(" " + string(m.Cell(i)) + " ")
		}
	}
	ruleTxt := "(initial configuration)"
	if r := m.LastRule(); r != nil {
		ruleTxt = r.String()
	}
	fmt.Fprintf(w, "  %4d  %-6s %-32s %s\n", m.Steps(), m.State(), ruleTxt, tape.String())
}

func wrap(s string, indent, width int) string {
	words := strings.Fields(s)
	var b strings.Builder
	col := 0
	for i, wd := range words {
		if i > 0 {
			if col+1+len([]rune(wd)) > width {
				b.WriteString("\n" + strings.Repeat(" ", indent+1))
				col = 0
			} else {
				b.WriteString(" ")
				col++
			}
		}
		b.WriteString(wd)
		col += len([]rune(wd))
	}
	return b.String()
}
