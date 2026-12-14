package tm

import (
	"regexp"
	"strings"
	"testing"
)

// allStrings returns every string over alphabet of length 0..maxLen.
func allStrings(alpha []rune, maxLen int) []string {
	out := []string{""}
	layer := []string{""}
	for n := 1; n <= maxLen; n++ {
		var next []string
		for _, p := range layer {
			for _, s := range alpha {
				next = append(next, p+string(s))
			}
		}
		out = append(out, next...)
		layer = next
	}
	return out
}

func run(t *testing.T, d *Definition, w string) Status {
	t.Helper()
	m, err := New(d)
	if err != nil {
		t.Fatal(err)
	}
	if err := m.Load(w); err != nil {
		t.Fatalf("Load(%q): %v", w, err)
	}
	return m.Run()
}

// Every machine must agree with its documented regular expression on all
// strings up to length 12.
func TestMachinesMatchRegex(t *testing.T) {
	for _, d := range All() {
		re := regexp.MustCompile("^(?:" + d.Regex + ")$")
		maxLen := 12
		if len(d.Input) > 2 {
			maxLen = 9
		}
		for _, w := range allStrings(d.Input, maxLen) {
			got := run(t, d, w)
			want := Rejected
			if re.MatchString(w) {
				want = Accepted
			}
			if got != want {
				t.Errorf("%s(%q) = %v, regex says %v", d.ID, w, got, want)
			}
		}
	}
}

func TestSamples(t *testing.T) {
	for _, d := range All() {
		for _, w := range d.Accepts {
			if run(t, d, w) != Accepted {
				t.Errorf("%s should accept %q", d.ID, w)
			}
		}
		for _, w := range d.Rejects {
			if run(t, d, w) != Rejected {
				t.Errorf("%s should reject %q", d.ID, w)
			}
		}
	}
}

func TestStepByStepTrace(t *testing.T) {
	m, _ := New(Pairs())
	if err := m.Load("aa"); err != nil {
		t.Fatal(err)
	}
	want := []struct {
		state string
		head  int
		tape  string
	}{
		{"open", 1, "(a_"},
		{"closed", 2, "()_"},
		{"qacc", 3, "()_"},
	}
	for i, w := range want {
		if !m.Step() {
			t.Fatalf("step %d: machine halted early", i+1)
		}
		tape := string([]rune{m.Cell(0), m.Cell(1), m.Cell(2)})
		if m.State() != w.state || m.Head() != w.head || tape != w.tape {
			t.Errorf("step %d: got (%s, head %d, %s) want (%s, head %d, %s)",
				i+1, m.State(), m.Head(), tape, w.state, w.head, w.tape)
		}
	}
	if m.Status() != Accepted || m.Step() {
		t.Errorf("expected halted in accept, got %v", m.Status())
	}
}

func TestInputValidation(t *testing.T) {
	d := Pairs()
	if err := d.ValidateInput("abc"); err == nil {
		t.Error("expected error for symbol outside Σ")
	}
	if err := d.ValidateInput("("); err == nil {
		t.Error("tape-only symbol ( must not be accepted as input")
	}
	if err := d.ValidateInput("_"); err == nil {
		t.Error("blank must not be accepted as input")
	}
	if err := d.ValidateInput(strings.Repeat("a", MaxInputLength)); err != nil {
		t.Errorf("max-length input refused: %v", err)
	}
	if err := d.ValidateInput(strings.Repeat("a", MaxInputLength+1)); err == nil {
		t.Error("over-length input accepted")
	}
}

func TestValidateRejectsNonDeterminism(t *testing.T) {
	d := Bookend()
	d.Rules = append(d.Rules, R("seek0", '0', "seek1", '0', Right))
	if err := d.Validate(); err == nil || !strings.Contains(err.Error(), "non-deterministic") {
		t.Errorf("expected non-determinism error, got %v", err)
	}
}

func TestValidateRejectsPartialDelta(t *testing.T) {
	d := Bookend()
	d.Rules = d.Rules[1:]
	if err := d.Validate(); err == nil || !strings.Contains(err.Error(), "not total") {
		t.Errorf("expected totality error, got %v", err)
	}
}

func TestStepLimit(t *testing.T) {
	// Bounces forever between cells 0 and 1.
	d := &Definition{
		ID: "loop", States: []string{"a", "b", "acc", "rej"},
		Input: []rune{'0'}, TapeAlpha: []rune{'0', Blank},
		Start: "a", Accept: "acc", Reject: "rej",
		Rules: []Rule{
			R("a", '0', "b", '0', Right), R("a", Blank, "b", Blank, Right),
			R("b", '0', "a", '0', Left), R("b", Blank, "a", Blank, Left),
		},
	}
	if got := run(t, d, "0"); got != StepLimit {
		t.Errorf("got %v want StepLimit", got)
	}
}

func TestTapeOverflow(t *testing.T) {
	// Runs right forever over blanks.
	d := &Definition{
		ID: "runaway", States: []string{"a", "acc", "rej"},
		Input: []rune{'0'}, TapeAlpha: []rune{'0', Blank},
		Start: "a", Accept: "acc", Reject: "rej",
		Rules: []Rule{R("a", '0', "a", '0', Right), R("a", Blank, "a", Blank, Right)},
	}
	if got := run(t, d, ""); got != TapeOverflow {
		t.Errorf("got %v want TapeOverflow", got)
	}
}

// Bookend must actually move left: check the head after the turn-around.
func TestBookendMovesLeft(t *testing.T) {
	m, _ := New(Bookend())
	if err := m.Load("10"); err != nil {
		t.Fatal(err)
	}
	m.Step() // q0 -> seek1, head 1
	m.Step() // seek1 -> seek1, head 2 (blank)
	m.Step() // seek1 on blank -> chk1, move L
	if m.State() != "chk1" || m.Head() != 1 {
		t.Fatalf("got state %s head %d, want chk1 head 1", m.State(), m.Head())
	}
	if m.Run() != Rejected {
		t.Error("10 should be rejected")
	}
}

// Pairs must leave the "()" marks on the tape.
func TestPairsMarksTape(t *testing.T) {
	m, _ := New(Pairs())
	_ = m.Load("aabaa")
	if m.Run() != Accepted {
		t.Fatal("aabaa should be accepted")
	}
	var got []rune
	for i := 0; i < 5; i++ {
		got = append(got, m.Cell(i))
	}
	if string(got) != "()b()" {
		t.Errorf("tape = %q, want %q", string(got), "()b()")
	}
}
