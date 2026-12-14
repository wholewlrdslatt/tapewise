// Package tm implements a deterministic, single-tape Turing Machine engine.
//
// A machine is described by a Definition (the 7-tuple
// Q, Σ, Γ, δ, q0, q_accept, q_reject) and executed one clock cycle at a time
// by a Machine. The engine enforces hard operational limits (tape size,
// input length, step count) so that it can never loop forever.
package tm

import (
	"errors"
	"fmt"
	"sort"
	"strings"
)

// Operational limits. These are documented in the README "Limitations" section.
const (
	// MaxInputLength is the longest input string accepted onto the tape.
	MaxInputLength = 64
	// TapeSize is the number of tape cells. The tape is bounded on the left
	// (cell 0) and right (cell TapeSize-1).
	TapeSize = 256
	// MaxSteps is the maximum number of transitions executed before the
	// simulator forcibly halts the machine (infinite-loop guard).
	MaxSteps = 1000
)

// Blank is the blank tape symbol (written ⊔ in most textbooks).
const Blank = '_'

// Move is a tape-head direction.
type Move int

const (
	Left  Move = -1
	Right Move = 1
)

func (m Move) String() string {
	if m == Left {
		return "L"
	}
	return "R"
}

// Rule is one entry of the transition function:
// δ(From, Read) = (To, Write, Dir).
type Rule struct {
	From  string
	Read  rune
	To    string
	Write rune
	Dir   Move
}

func (r Rule) String() string {
	return fmt.Sprintf("δ(%s, %c) = (%s, %c, %s)", r.From, r.Read, r.To, r.Write, r.Dir)
}

// Definition is the formal 7-tuple description of a Turing Machine plus some
// teaching metadata.
type Definition struct {
	ID          string // short command-line name, e.g. "anbm"
	Title       string // human readable title
	Language    string // set-builder description of L(M)
	Regex       string // equivalent regular expression
	Description string // how the machine works
	States      []string
	Input       []rune // Σ
	TapeAlpha   []rune // Γ (must contain Σ and Blank)
	Start       string
	Accept      string
	Reject      string
	Rules       []Rule
	StateNotes  map[string]string // meaning of each state
	Accepts     []string          // sample strings in L
	Rejects     []string          // sample strings not in L
}

type key struct {
	state string
	sym   rune
}

// Validate checks that the definition is a well-formed, deterministic and
// total Turing Machine. It reports every problem it finds.
func (d *Definition) Validate() error {
	var errs []string
	add := func(f string, a ...any) { errs = append(errs, fmt.Sprintf(f, a...)) }

	states := map[string]bool{}
	for _, q := range d.States {
		if states[q] {
			add("state %q listed twice", q)
		}
		states[q] = true
	}
	gamma := map[rune]bool{}
	for _, s := range d.TapeAlpha {
		gamma[s] = true
	}
	for _, q := range []string{d.Start, d.Accept, d.Reject} {
		if !states[q] {
			add("state %q is not in Q", q)
		}
	}
	if d.Accept == d.Reject {
		add("q_accept and q_reject must differ")
	}
	if !gamma[Blank] {
		add("blank symbol %q must be in Γ", Blank)
	}
	for _, s := range d.Input {
		if s == Blank {
			add("blank symbol must not be in Σ")
		}
		if !gamma[s] {
			add("input symbol %q is not in Γ", s)
		}
	}

	seen := map[key]bool{}
	for _, r := range d.Rules {
		if !states[r.From] || !states[r.To] {
			add("rule %s uses an unknown state", r)
		}
		if !gamma[r.Read] || !gamma[r.Write] {
			add("rule %s uses a symbol outside Γ", r)
		}
		if r.From == d.Accept || r.From == d.Reject {
			add("rule %s leaves a halting state", r)
		}
		if r.Dir != Left && r.Dir != Right {
			add("rule %s has an invalid direction", r)
		}
		k := key{r.From, r.Read}
		if seen[k] {
			add("non-deterministic: more than one rule for δ(%s, %c)", r.From, r.Read)
		}
		seen[k] = true
	}
	// Totality: every non-halting state must handle every tape symbol.
	for _, q := range d.States {
		if q == d.Accept || q == d.Reject {
			continue
		}
		for _, s := range d.TapeAlpha {
			if !seen[key{q, s}] {
				add("δ is not total: no rule for δ(%s, %c)", q, s)
			}
		}
	}
	if len(errs) > 0 {
		return errors.New(d.ID + ": " + strings.Join(errs, "; "))
	}
	return nil
}

// ValidateInput checks that w may be placed on the tape: it must be at most
// MaxInputLength symbols and contain only symbols from Σ.
func (d *Definition) ValidateInput(w string) error {
	runes := []rune(w)
	if len(runes) > MaxInputLength {
		return fmt.Errorf("input is %d symbols long; the maximum is %d", len(runes), MaxInputLength)
	}
	valid := map[rune]bool{}
	for _, s := range d.Input {
		valid[s] = true
	}
	for i, s := range runes {
		if !valid[s] {
			return fmt.Errorf("symbol %q at position %d is not in Σ = %s", s, i+1, SetString(d.Input))
		}
	}
	return nil
}

// SetString formats a symbol set as {a, b, _}.
func SetString(syms []rune) string {
	parts := make([]string, len(syms))
	for i, s := range syms {
		parts[i] = string(s)
	}
	return "{" + strings.Join(parts, ", ") + "}"
}

// SortedRules returns the rules ordered by state (in Q order) then symbol (in Γ order).
func (d *Definition) SortedRules() []Rule {
	stateIdx := map[string]int{}
	for i, q := range d.States {
		stateIdx[q] = i
	}
	symIdx := map[rune]int{}
	for i, s := range d.TapeAlpha {
		symIdx[s] = i
	}
	out := append([]Rule(nil), d.Rules...)
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].From != out[j].From {
			return stateIdx[out[i].From] < stateIdx[out[j].From]
		}
		return symIdx[out[i].Read] < symIdx[out[j].Read]
	})
	return out
}

// Status is the run state of a Machine.
type Status int

const (
	Running      Status = iota
	Accepted            // entered q_accept
	Rejected            // entered q_reject
	StepLimit           // MaxSteps reached without halting
	TapeOverflow        // head tried to move past the right end of the tape
)

func (s Status) String() string {
	switch s {
	case Running:
		return "RUNNING"
	case Accepted:
		return "ACCEPT"
	case Rejected:
		return "REJECT"
	case StepLimit:
		return fmt.Sprintf("HALTED: step limit (%d) reached", MaxSteps)
	case TapeOverflow:
		return fmt.Sprintf("HALTED: tape bound (%d cells) exceeded", TapeSize)
	}
	return "UNKNOWN"
}

// Halted reports whether the machine can no longer step.
func (s Status) Halted() bool { return s != Running }

// Machine is a running instance of a Definition.
type Machine struct {
	Def    *Definition
	delta  map[key]Rule
	tape   []rune
	input  string
	head   int
	state  string
	steps  int
	status Status
	last   *Rule
}

// New validates def and returns a Machine ready to Load an input.
func New(def *Definition) (*Machine, error) {
	if err := def.Validate(); err != nil {
		return nil, err
	}
	m := &Machine{Def: def, delta: make(map[key]Rule, len(def.Rules))}
	for _, r := range def.Rules {
		m.delta[key{r.From, r.Read}] = r
	}
	return m, nil
}

// Load validates w, writes it onto a fresh blank tape starting at cell 0,
// places the head on cell 0 and sets the state to q0.
func (m *Machine) Load(w string) error {
	if err := m.Def.ValidateInput(w); err != nil {
		return err
	}
	m.tape = make([]rune, TapeSize)
	for i := range m.tape {
		m.tape[i] = Blank
	}
	copy(m.tape, []rune(w))
	m.input = w
	m.head = 0
	m.state = m.Def.Start
	m.steps = 0
	m.last = nil
	m.status = Running
	m.checkHalt()
	return nil
}

// Reset reloads the most recent input.
func (m *Machine) Reset() { _ = m.Load(m.input) }

func (m *Machine) checkHalt() {
	switch m.state {
	case m.Def.Accept:
		m.status = Accepted
	case m.Def.Reject:
		m.status = Rejected
	}
}

// NextRule returns the rule that the next Step will apply, if any.
func (m *Machine) NextRule() (Rule, bool) {
	if m.status.Halted() {
		return Rule{}, false
	}
	r, ok := m.delta[key{m.state, m.tape[m.head]}]
	return r, ok
}

// Step executes one clock cycle. It returns false if the machine was already halted.
func (m *Machine) Step() bool {
	if m.status.Halted() {
		return false
	}
	if m.steps >= MaxSteps {
		m.status = StepLimit
		return false
	}
	r, ok := m.NextRule()
	if !ok {
		// Unreachable for validated (total) machines; treat as implicit reject.
		m.state = m.Def.Reject
		m.status = Rejected
		return false
	}
	m.tape[m.head] = r.Write
	m.state = r.To
	m.steps++
	m.last = &r
	switch {
	case r.Dir == Left && m.head == 0:
		// Left end of tape: the head stays put (Sipser convention).
	case r.Dir == Right && m.head == TapeSize-1:
		m.status = TapeOverflow
		return true
	default:
		m.head += int(r.Dir)
	}
	m.checkHalt()
	if !m.status.Halted() && m.steps >= MaxSteps {
		m.status = StepLimit
	}
	return true
}

// Run steps until the machine halts and returns the final status.
func (m *Machine) Run() Status {
	for m.Step() {
	}
	return m.status
}

// Accessors.
func (m *Machine) State() string   { return m.state }
func (m *Machine) Head() int       { return m.head }
func (m *Machine) Steps() int      { return m.steps }
func (m *Machine) Status() Status  { return m.status }
func (m *Machine) Input() string   { return m.input }
func (m *Machine) LastRule() *Rule { return m.last }

// Cell returns the symbol in tape cell i.
func (m *Machine) Cell(i int) rune { return m.tape[i] }

// UsedLength returns how many leading cells are worth displaying: the input,
// the head position, and one trailing blank.
func (m *Machine) UsedLength() int {
	n := len([]rune(m.input)) + 1
	if m.head+2 > n {
		n = m.head + 2
	}
	if n > TapeSize {
		n = TapeSize
	}
	return n
}
