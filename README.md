# Tapewise: Turing Machine Simulator

Tapewise is an interactive command-line simulator for **deterministic, single-tape Turing Machines**.
It is a teaching tool for formal language theory. Pick a machine, type a test string, and step through
the computation one clock cycle at a time, or run it straight to **ACCEPT** or **REJECT**.

At every step the simulator shows:

- the **tape contents**, drawn as cells with their index numbers
- the **tape head position**, shown as a highlighted cell and a `▲` marker
- the **current state**
- the **active transition rule**: the rule just applied and the rule that will fire next.
  The `t` command also highlights the next rule inside the full δ table.

Written in **Go** (standard library only, no third-party dependencies).

**Repository:** <https://github.com/wholewlrdslatt/tapewise>

**Quick start (macOS):** install Go (`brew install go`), then from the project folder run `./run.sh`

---

## Contents

1. [Building and running on macOS](#1-building-and-running-on-macos)
2. [Using the simulator](#2-using-the-simulator)
3. [Formal definitions of the implemented machines](#3-formal-definitions-of-the-implemented-machines)
4. [Input constraints](#4-input-constraints)
5. [Limitations](#5-limitations)
6. [Project layout](#6-project-layout)
7. [Testing](#7-testing)

---

## 1. Building and running on macOS

These steps work on both Apple Silicon (M1/M2/M3/M4) and Intel Macs, macOS 12 Monterey or later.

### 1.1 Install Go (1.21 or newer)

**Option A: Homebrew (recommended)**

```bash
# Install Homebrew first if you don't have it: https://brew.sh
brew install go
```

**Option B: Official installer**

Download the macOS `.pkg` for your chip (ARM64 for Apple Silicon, x86-64 for Intel) from
<https://go.dev/dl/>, open it, and follow the installer. Then open a **new** Terminal window.

Check the installation:

```bash
go version        # should print go1.21 or newer
```

### 1.2 Get the source

```bash
git clone https://github.com/wholewlrdslatt/tapewise.git
cd tapewise
```

(Or unzip the submitted archive and `cd` into the `tapewise` folder.)

### 1.3 Build and run in one step (execution script)

```bash
chmod +x run.sh   # only needed if the file lost its executable bit when unzipped
./run.sh          # checks for Go, builds, and starts the interactive simulator
./run.sh -m pairs -i aabaa   # flags are passed through to tapewise
./run.sh test     # runs the test suite
```

### 1.4 Build manually

```bash
go build -o tapewise .
```

Or, with the included Makefile (`make` ships with the Xcode Command Line Tools: `xcode-select --install`):

```bash
make build
```

This produces a single executable named `tapewise` in the project folder.

### 1.5 Run

```bash
./tapewise
```

That's it. You can also run it without building a binary first:

```bash
go run .
```

> **Tip:** The default macOS Terminal and iTerm2 both show the box-drawing characters and colours
> correctly. If your terminal shows odd escape codes, add `-no-color`.

### 1.6 Optional: install it on your PATH

```bash
go install .                       # installs to $(go env GOPATH)/bin
export PATH="$PATH:$(go env GOPATH)/bin"   # add this line to ~/.zshrc to keep it
tapewise
```

### 1.7 Command-line flags

| Command | What it does |
|---|---|
| `./tapewise` | Interactive mode: main menu → pick machine → enter strings → step |
| `./tapewise -m orf` | Interactive mode, starting directly on a machine |
| `./tapewise -m pairs -i aabaa` | Batch mode: prints the full step-by-step trace and verdict |
| `./tapewise -m bookend -i eps` | Batch mode with the empty string ε |
| `./tapewise -m orf -table` | Print the formal 7-tuple and the full δ table, then exit |
| `./tapewise -list` | List the available machines |
| `./tapewise -no-color` | Disable colours (also honoured: the `NO_COLOR` environment variable) |

Batch mode exit codes: `0` = accept, `1` = reject (or halted by a limit), `2` = invalid input or usage error.

---

## 2. Using the simulator

```
$ ./tapewise

  TURING MACHINE SIMULATOR
── Main menu ───────────────────────────────────────────────────
  1) orf     DNA open reading frame  ATG … stop
  2) bookend Same first and last bit (two-way sweep)
  3) pairs   Every run of a's has even length
  q) quit

Choose a machine [1-3]: 3
```

After you choose a machine, the simulator prints its formal definition and an **Input rules** box.
The box lists the valid symbols, the length bounds, the initial tape, head and state, the step limit,
and sample strings to try. Then it asks for an input:

```
Input over {a, b} (0-64 symbols, 'eps' = ε) or :t table, :b back, :q quit
> aabaa
```

Each configuration is drawn like this:

```
  Step 2   State closed   Head @ cell 2
    ┌───┬───┬───┬───┬───┬───┐
    │ ( │ ) │ b │ a │ a │ _ │ _ _ …
    └───┴───┴───┴───┴───┴───┘
      0   1   2   3   4   5
              ▲ closed
  Applied rule  δ(open, a) = (closed, ), R)
  Next rule     δ(closed, b) = (closed, b, R)
```

### Commands while simulating

| Key | Action |
|---|---|
| `Enter` or `s` | Execute **one** transition (one clock cycle) |
| `r` | **Run to completion**: prints a compact trace of every step, then ACCEPT/REJECT |
| `t` | Show the δ table with the next rule highlighted |
| `x` | Restart the same input from step 0 |
| `n` | Enter a new input string for the same machine |
| `b` | Back to the main menu |
| `q` | Quit |

At the input prompt: `:t` shows the δ table, `:i` shows the definition again, `:b` goes back, `:q` quits.

---

## 3. Formal definitions of the implemented machines

All machines are standard deterministic Turing Machines (Sipser's definition), written as a 7-tuple

$$M = (Q,\ \Sigma,\ \Gamma,\ \delta,\ q_0,\ q_{accept},\ q_{reject})$$

where

- $Q$ is a finite set of states;
- $\Sigma$ is the input alphabet, with the blank $\sqcup \notin \Sigma$;
- $\Gamma$ is the tape alphabet, with $\Sigma \subseteq \Gamma$ and $\sqcup \in \Gamma$;
- $\delta : (Q \setminus \{q_{accept}, q_{reject}\}) \times \Gamma \to Q \times \Gamma \times \{L, R\}$
  is the transition function;
- $q_0 \in Q$ is the start state; $q_{accept} \ne q_{reject}$ are the halting states.

The program and the tables below write the blank $\sqcup$ as `_`.

**Conventions used by every machine**

- $\delta$ is **total**: it is defined for every non-halting state and every symbol in $\Gamma$.
  The simulator checks this at start-up and refuses to run a machine whose table has gaps.
- $\delta$ is **deterministic**: there is at most one rule per (state, symbol) pair, also checked at start-up.
- Moving `L` from cell 0 leaves the head on cell 0.
- A table entry `p, s, D` means: write `s`, move the head `D`, and enter state `p`.

All three languages are **regular**, so each has an equivalent regular expression (listed below).
The automated tests compare every machine with its regular expression on every possible input up to a fixed length.

---

### 3.1 `orf`: DNA open reading frame (string token matching)

**Language.** A simplified open reading frame. The string starts with the start codon `ATG`, continues
with any number of codons that are *not* stop codons, and ends with exactly one stop codon
(`TAA`, `TAG` or `TGA`):

$$L_{orf} = \{\ \texttt{ATG}\,c_1 c_2 \cdots c_k\,s \mid k \ge 0,\ c_i \in \Sigma^3 \setminus S,\ s \in S \ \},\quad S = \{\texttt{TAA}, \texttt{TAG}, \texttt{TGA}\}$$

**Regular expression:** `ATG([ACG][ACGT][ACGT]|T[CT][ACGT]|TA[CT]|TG[CGT])*(TAA|TAG|TGA)`

**7-tuple**

| Component | Value |
|---|---|
| $Q$ | `{s0, s1, s2, c0, n1, n2, t1, tA, tG, end, qacc, qrej}` |
| $\Sigma$ | `{A, C, G, T}` |
| $\Gamma$ | `{A, C, G, T, _}` |
| $q_0$ | `s0` |
| $q_{accept}$ | `qacc` |
| $q_{reject}$ | `qrej` |

**State meanings.** `s0`/`s1`/`s2` read `A`, `T`, `G` of the start codon. `c0` is at the first base of
a body codon. A codon that starts with `A`, `C` or `G` can never be a stop, so it passes through `n1` and `n2`.
A codon that starts with `T` goes to `t1`. From `t1`, `TA` goes to `tA` and `TG` goes to `tG`.
`TC…` and `TT…` drop back to `n2`. `end` means a stop codon has just been read, so the next cell must be blank.

**Transition function δ**

| state | A | C | G | T | _ |
|---|---|---|---|---|---|
| →`s0` | s1, A, R | qrej, C, R | qrej, G, R | qrej, T, R | qrej, _, R |
| `s1` | qrej, A, R | qrej, C, R | qrej, G, R | s2, T, R | qrej, _, R |
| `s2` | qrej, A, R | qrej, C, R | c0, G, R | qrej, T, R | qrej, _, R |
| `c0` | n1, A, R | n1, C, R | n1, G, R | t1, T, R | qrej, _, R |
| `n1` | n2, A, R | n2, C, R | n2, G, R | n2, T, R | qrej, _, R |
| `n2` | c0, A, R | c0, C, R | c0, G, R | c0, T, R | qrej, _, R |
| `t1` | tA, A, R | n2, C, R | tG, G, R | n2, T, R | qrej, _, R |
| `tA` | **end**, A, R | c0, C, R | **end**, G, R | c0, T, R | qrej, _, R |
| `tG` | **end**, A, R | c0, C, R | c0, G, R | c0, T, R | qrej, _, R |
| `end` | qrej, A, R | qrej, C, R | qrej, G, R | qrej, T, R | **qacc**, _, R |

Accepted examples: `ATGTAA`, `ATGTGA`, `ATGCCCTAG`, `ATGTACGGATGA`.
Rejected examples: ε, `ATG` (no stop), `TAA` (no start), `ATGTAATAA` (stop codon in the middle), `ATGCCTAA` (not a whole number of codons).

---

### 3.2 `bookend`: same first and last bit (two-way sweep)

**Language.**

$$L_{bookend} = \{\ w \in \{0,1\}^{+} \mid w_1 = w_{|w|}\ \}$$

**Regular expression:** `0|1|0[01]*0|1[01]*1`

A DFA would only ever read left to right. This machine shows the extra freedom a Turing Machine has:
it remembers the first bit in its state, sweeps right to the first blank, then moves **left**
to look at the last bit.

**7-tuple**

| Component | Value |
|---|---|
| $Q$ | `{q0, seek0, seek1, chk0, chk1, qacc, qrej}` |
| $\Sigma$ | `{0, 1}` |
| $\Gamma$ | `{0, 1, _}` |
| $q_0$ | `q0` |
| $q_{accept}$ | `qacc` |
| $q_{reject}$ | `qrej` |

**Transition function δ**

| state | 0 | 1 | _ |
|---|---|---|---|
| →`q0` | seek0, 0, R | seek1, 1, R | qrej, _, R |
| `seek0` | seek0, 0, R | seek0, 1, R | chk0, _, **L** |
| `seek1` | seek1, 0, R | seek1, 1, R | chk1, _, **L** |
| `chk0` | **qacc**, 0, R | qrej, 1, R | qrej, _, R |
| `chk1` | qrej, 0, R | **qacc**, 1, R | qrej, _, R |

`(chk0, _)` and `(chk1, _)` can never happen, because the head always turns around onto a non-blank
symbol. They are still listed so that δ stays total.

Accepted examples: `0`, `1`, `00`, `101`, `0110`, `110011`.
Rejected examples: ε, `01`, `10`, `0001`, `1110`.

---

### 3.3 `pairs`: every run of a's has even length (writes to the tape)

**Language.**

$$L_{pairs} = \{\ w \in \{a,b\}^{*} \mid \text{every maximal block of consecutive } a\text{'s in } w \text{ has even length}\ \}$$

**Regular expression:** `(b|aa)*`

This machine shows that a TM can **write**. Each pair of a's is overwritten with `(` and `)`,
so after an accepting run the tape for `aabaaaa` reads `()b()()`.

**7-tuple**

| Component | Value |
|---|---|
| $Q$ | `{closed, open, qacc, qrej}` |
| $\Sigma$ | `{a, b}` |
| $\Gamma$ | `{a, b, (, ), _}` |
| $q_0$ | `closed` |
| $q_{accept}$ | `qacc` |
| $q_{reject}$ | `qrej` |

`closed`: every `a` read so far has been paired. `open`: one `a` (now written as `(`) is waiting for its partner.

**Transition function δ**

| state | a | b | ( | ) | _ |
|---|---|---|---|---|---|
| →`closed` | open, **(**, R | closed, b, R | qrej, (, R | qrej, ), R | **qacc**, _, R |
| `open` | closed, **)**, R | qrej, b, R | qrej, (, R | qrej, ), R | qrej, _, R |

The head never moves left, so it never reads `(` or `)`. Those columns exist only to keep δ total.

Accepted examples: ε, `b`, `aa`, `baab`, `aabaaaa`, `bbaabb`.
Rejected examples: `a`, `aaa`, `ab`, `baaab`, `aabab`.

---

## 4. Input constraints

The simulator states these rules before every run. It **refuses** any input that breaks them and
explains why (for example: `symbol 'X' at position 3 is not in Σ = {a, b}`).

| Rule | Value |
|---|---|
| Allowed input symbols | Exactly the machine's Σ: `orf` → `A C G T` (uppercase); `bookend` → `0 1`; `pairs` → `a b` (lowercase) |
| Forbidden in input | The blank `_` and any tape-only symbol (e.g. `(`, `)` for `pairs`), spaces, any other character |
| Minimum length | 0 symbols. Type `eps` (or `ε`) for the empty string |
| Maximum length | **64** symbols |
| Initial tape | Input written left-aligned starting at cell 0; every other cell of the 256-cell tape holds `_` |
| Initial head position | Cell 0 (the leftmost input symbol, or a blank if the input is ε) |
| Initial state | The machine's $q_0$ (`s0`, `q0` or `closed`) |
| Surrounding whitespace | Trimmed |

---

## 5. Limitations

| Constraint | Value / behaviour |
|---|---|
| **Maximum input length** | 64 symbols. Longer inputs are rejected before execution. |
| **Maximum tape size** | 256 cells, bounded on both ends. Moving `L` at cell 0 leaves the head on cell 0. If a machine tries to move `R` past cell 255, the run stops with `HALTED: tape bound (256 cells) exceeded`. The built-in machines use at most *input length + 2* cells. |
| **Maximum step count** | 1000 transitions. A run that has not halted by then is stopped with `HALTED: step limit (1000) reached`. This guards against infinite loops. The built-in machines always halt within *input length + 2* steps. |
| **Determinism only** | Non-deterministic TMs are **not supported**. Every machine is checked at start-up, and a definition with two rules for the same (state, symbol) pair is refused with a `non-deterministic` error. The simulator never branches or backtracks. |
| **Total δ required** | Every non-halting state must have a rule for every symbol of Γ, otherwise the definition is refused. |
| **Single tape, single head** | No multi-tape or multi-head machines. Moves are `L` and `R` only (no "stay"). |
| **Supported alphabet symbols** | One printable character per tape symbol. `_` is reserved for the blank. Input is case-sensitive. |
| **Built-in machines only** | The three machines are compiled into the program (`tm/machines.go`). There is no file format for loading user-defined machines at run time. New machines can be added in Go, and they are checked automatically. |
| **Language class** | The included machines recognise **regular** languages. The engine itself can run any deterministic single-tape TM that fits within the tape and step limits. |
| **Display window** | At most 24 tape cells are drawn at once. The view scrolls to keep the head visible. |
| **Terminal** | Needs a UTF-8 terminal for the box-drawing characters (macOS Terminal and iTerm2 are fine). Colours turn off automatically when output is not a terminal. |

---

## 6. Project layout

```
.
├── main.go              CLI: flags, menu, input prompts, step/run loop
├── render.go            Drawing of the tape, head, state, rules and δ table
├── tm/
│   ├── machine.go       Engine: Definition (7-tuple), validation, Machine, Step/Run, limits
│   ├── machines.go      The three built-in machines (orf, bookend, pairs)
│   └── machine_test.go  Unit tests
├── run.sh               Execution script: checks for Go, builds, runs (or `./run.sh test`)
├── Makefile
├── go.mod
└── README.md
```

---

## 7. Testing

```bash
go test ./...        # or: make test
```

The tests check:

- each machine against its regular expression on **every** string up to length 12
  (length 9 for the 4-letter DNA alphabet)
- the sample accept/reject strings
- an exact step-by-step trace (state, head position and tape after each step)
- that `bookend` really moves left and `pairs` really writes `()` marks
- input validation: wrong symbols, tape-only symbols, the blank, and the length bound
- that the validator catches non-deterministic and partial (non-total) δ tables
- that the step limit and tape bound stop runaway machines
