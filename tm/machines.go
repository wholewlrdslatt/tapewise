package tm

// R is a shorthand constructor for a Rule.
func R(from string, read rune, to string, write rune, dir Move) Rule {
	return Rule{From: from, Read: read, To: to, Write: write, Dir: dir}
}

// total fills in every missing (state, symbol) pair of a non-halting state
// with an explicit "go to q_reject, leave the symbol, move right" rule, so the
// transition table is total and every reject is visible to the student.
func total(d *Definition) *Definition {
	have := map[key]bool{}
	for _, r := range d.Rules {
		have[key{r.From, r.Read}] = true
	}
	for _, q := range d.States {
		if q == d.Accept || q == d.Reject {
			continue
		}
		for _, s := range d.TapeAlpha {
			if !have[key{q, s}] {
				d.Rules = append(d.Rules, R(q, s, d.Reject, s, Right))
			}
		}
	}
	return d
}

// ORF recognises a simplified DNA open reading frame: the start codon ATG,
// any number of non-stop codons, then exactly one stop codon (TAA, TAG or
// TGA) at the very end. This is "string token matching" over {A, C, G, T}.
func ORF() *Definition {
	return total(&Definition{
		ID:       "orf",
		Title:    "DNA open reading frame  ATG … stop",
		Language: "L = { ATG·c₁…cₖ·s | k ≥ 0, each cᵢ a non-stop codon, s ∈ {TAA, TAG, TGA} }",
		Regex:    "ATG([ACG][ACGT][ACGT]|T[CT][ACGT]|TA[CT]|TG[CGT])*(TAA|TAG|TGA)",
		Description: "Reads the strand three bases (one codon) at a time. States s0→s1→s2 " +
			"check the start codon ATG. In the body, c0/n1/n2 track the position inside " +
			"a codon; a codon starting with T is followed through t1, tA, tG to detect " +
			"a stop codon. A stop codon must be the last thing on the tape.",
		States:    []string{"s0", "s1", "s2", "c0", "n1", "n2", "t1", "tA", "tG", "end", "qacc", "qrej"},
		Input:     []rune{'A', 'C', 'G', 'T'},
		TapeAlpha: []rune{'A', 'C', 'G', 'T', Blank},
		Start:     "s0",
		Accept:    "qacc",
		Reject:    "qrej",
		StateNotes: map[string]string{
			"s0":   "start: expect 'A' of ATG",
			"s1":   "expect 'T' of ATG",
			"s2":   "expect 'G' of ATG",
			"c0":   "at the first base of a body codon",
			"n1":   "2nd base of a codon that cannot be a stop",
			"n2":   "3rd base of a codon that cannot be a stop",
			"t1":   "codon began with T (could be a stop)",
			"tA":   "codon so far is TA",
			"tG":   "codon so far is TG",
			"end":  "stop codon read; tape must now be blank",
			"qacc": "accept (halt)",
			"qrej": "reject (halt)",
		},
		Rules: []Rule{
			R("s0", 'A', "s1", 'A', Right),
			R("s1", 'T', "s2", 'T', Right),
			R("s2", 'G', "c0", 'G', Right),

			R("c0", 'A', "n1", 'A', Right),
			R("c0", 'C', "n1", 'C', Right),
			R("c0", 'G', "n1", 'G', Right),
			R("c0", 'T', "t1", 'T', Right),

			R("n1", 'A', "n2", 'A', Right),
			R("n1", 'C', "n2", 'C', Right),
			R("n1", 'G', "n2", 'G', Right),
			R("n1", 'T', "n2", 'T', Right),

			R("n2", 'A', "c0", 'A', Right),
			R("n2", 'C', "c0", 'C', Right),
			R("n2", 'G', "c0", 'G', Right),
			R("n2", 'T', "c0", 'T', Right),

			R("t1", 'A', "tA", 'A', Right),
			R("t1", 'C', "n2", 'C', Right),
			R("t1", 'G', "tG", 'G', Right),
			R("t1", 'T', "n2", 'T', Right),

			R("tA", 'A', "end", 'A', Right), // TAA
			R("tA", 'C', "c0", 'C', Right),
			R("tA", 'G', "end", 'G', Right), // TAG
			R("tA", 'T', "c0", 'T', Right),

			R("tG", 'A', "end", 'A', Right), // TGA
			R("tG", 'C', "c0", 'C', Right),
			R("tG", 'G', "c0", 'G', Right),
			R("tG", 'T', "c0", 'T', Right),

			R("end", Blank, "qacc", Blank, Right),
			// every other (state, symbol) pair is filled in by total() → qrej
		},
		Accepts: []string{"ATGTAA", "ATGTGA", "ATGCCCTAG", "ATGTACGGATGA"},
		Rejects: []string{"", "ATG", "TAA", "ATGTA", "ATGTAATAA", "ATGCCTAA"},
	})
}

// Bookend recognises non-empty binary strings whose first and last symbols
// are equal. Unlike a DFA it moves in both directions: it remembers the first
// symbol in its state, sweeps right to the blank, then steps LEFT to inspect
// the last symbol.
func Bookend() *Definition {
	return total(&Definition{
		ID:       "bookend",
		Title:    "Same first and last bit (two-way sweep)",
		Language: "L = { w ∈ {0,1}⁺ | the first symbol of w equals the last symbol of w }",
		Regex:    "0|1|0[01]*0|1[01]*1",
		Description: "Remembers the first bit in its state (seek0 or seek1), sweeps right " +
			"to the first blank, then moves one cell LEFT and compares the last bit " +
			"(chk0 or chk1). Single symbols are accepted; ε is rejected.",
		States:    []string{"q0", "seek0", "seek1", "chk0", "chk1", "qacc", "qrej"},
		Input:     []rune{'0', '1'},
		TapeAlpha: []rune{'0', '1', Blank},
		Start:     "q0",
		Accept:    "qacc",
		Reject:    "qrej",
		StateNotes: map[string]string{
			"q0":    "start: read and remember the first bit",
			"seek0": "first bit was 0; sweeping right to the end",
			"seek1": "first bit was 1; sweeping right to the end",
			"chk0":  "on the last bit; accept iff it is 0",
			"chk1":  "on the last bit; accept iff it is 1",
			"qacc":  "accept (halt)",
			"qrej":  "reject (halt)",
		},
		Rules: []Rule{
			R("q0", '0', "seek0", '0', Right),
			R("q0", '1', "seek1", '1', Right),
			R("q0", Blank, "qrej", Blank, Right),

			R("seek0", '0', "seek0", '0', Right),
			R("seek0", '1', "seek0", '1', Right),
			R("seek0", Blank, "chk0", Blank, Left),
			R("seek1", '0', "seek1", '0', Right),
			R("seek1", '1', "seek1", '1', Right),
			R("seek1", Blank, "chk1", Blank, Left),

			R("chk0", '0', "qacc", '0', Right),
			R("chk0", '1', "qrej", '1', Right),
			R("chk1", '1', "qacc", '1', Right),
			R("chk1", '0', "qrej", '0', Right),
			// (chk0, _) and (chk1, _) cannot occur; total() sends them to qrej
		},
		Accepts: []string{"0", "1", "00", "101", "0110", "110011"},
		Rejects: []string{"", "01", "10", "0001", "1110"},
	})
}

// Pairs recognises strings over {a, b} in which every maximal run of a's has
// even length. It rewrites each a-pair on the tape as "()" so the pairing is
// visible as the machine runs.
func Pairs() *Definition {
	return total(&Definition{
		ID:       "pairs",
		Title:    "Every run of a's has even length",
		Language: "L = { w ∈ {a,b}* | every maximal block of consecutive a's in w has even length }",
		Regex:    "(b|aa)*",
		Description: "Scans left to right pairing up a's: the first a of a pair is " +
			"overwritten with '(' and the second with ')'. A 'b' or the end of the " +
			"input while a pair is still open means an odd run, so the machine rejects.",
		States:    []string{"closed", "open", "qacc", "qrej"},
		Input:     []rune{'a', 'b'},
		TapeAlpha: []rune{'a', 'b', '(', ')', Blank},
		Start:     "closed",
		Accept:    "qacc",
		Reject:    "qrej",
		StateNotes: map[string]string{
			"closed": "start: no unmatched 'a' (all a's so far are paired)",
			"open":   "one 'a' written as '(' is waiting for its partner",
			"qacc":   "accept (halt)",
			"qrej":   "reject (halt)",
		},
		Rules: []Rule{
			R("closed", 'a', "open", '(', Right),
			R("closed", 'b', "closed", 'b', Right),
			R("closed", Blank, "qacc", Blank, Right),
			R("open", 'a', "closed", ')', Right),
			R("open", 'b', "qrej", 'b', Right),
			R("open", Blank, "qrej", Blank, Right),
			// '(' and ')' are only ever behind the head; total() sends them to qrej
		},
		Accepts: []string{"", "b", "aa", "baab", "aabaaaa", "bbaabb"},
		Rejects: []string{"a", "aaa", "ab", "baaab", "aabab"},
	})
}

// All returns every built-in machine, in menu order.
func All() []*Definition {
	return []*Definition{ORF(), Bookend(), Pairs()}
}

// Lookup finds a built-in machine by ID.
func Lookup(id string) *Definition {
	for _, d := range All() {
		if d.ID == id {
			return d
		}
	}
	return nil
}
