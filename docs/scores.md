# Scores

Each slip that ran gets eight mechanical scores, S1 to S8, and one rule-judged score, J1. This page
gives each score's input, procedure, output and kind, with one real message as an example.

- **M, mechanical**: a fixed procedure over bytes, exit statuses and patterns that find numbers and
  quoted text.
- **R, rule-judged**: a fixed procedure over words. It can be wrong about what a message means. J1
  is the only one, and it is kept apart from the headline. **J1 is not yet checked against human
  labels** ([method.md](method.md#j1-has-not-been-checked-against-people)).

Every score has one of four outcomes: **pass**, **fail**, **n-a** (does not apply) or **?** (could
not tell). Every score line in `scores.jsonl` records the versions of the rule files it used.

## Terms

- **Control**: the case run unchanged. Its exit status and stdout are what a slip is compared with.
- **Agent view**: stdout and stderr on one pipe, as a harness that merges them shows an agent.
  Scores read it with ANSI escapes removed.
- **Head**: the first 200 bytes of the agent view, ANSI escapes removed, the run's root written as
  `$ROOT`.
- **Accepted slip**: a slip that S1 does not count as refused: its exit status equals the
  control's, and it did not both write an error to stderr where the control wrote nothing and
  change stdout. It is a finding of its own: the
  tool ran a wrong command, or read a broken file, without complaint.

## When a slip is `?` for every score

- the slip did not run (the record's status is `could-not-tell`, with its `E-RUN-*` reason);
- the case has no passing control;
- the run timed out or was killed by a signal.

## When a slip was accepted

S1 fails. S2, S3, S4, S5, S6, S8 and J1 are n-a: there is no error message to score. S7 is still
scored, since an accepted run must not end on an error word.

## The rule files

The patterns and word lists are plain text files in `internal/score/rules/`, embedded in the
binary. Each starts with a version line, and a change to any pattern must change the version.

| File | Version | Used by |
| --- | --- | --- |
| `places.txt` | `places v1` | S4, S8 |
| `suggestions.txt` | `suggestions v1` | S5, J1 (T2) |
| `j1.txt` | `j1 v1` | J1 (K and T0p), S2, S7, S8 (the error-kind words) |
| `s7.txt` | `s7 v1` | S7 |

## Where the examples come from

The examples are real runs of the cases in this repository, made on 2026-12-19 on macOS (arm64)
with `slipcatch run` and `slipcatch score`: jq 1.7.1-apple, `gofmt` and `go vet` from Go 1.27.0,
and SQLite 3.54.0. The messages are copied from `runs.jsonl` and the outcomes from `scores.jsonl`.

---

## S1 Refused

**Kind:** M. **Input:** the slipped run's exit status, signal, time-out, stdout and stderr (the run
with the two apart); the control's exit status, stdout and stderr.

**Procedure:** refused means the exit status differs from the control's. Not 0: the control's. A
case whose control is expected to exit 1 (`git diff --no-index` on two different files) is refused
by a slip only when the slip changes that. A slip with the same exit status is still refused when
all three hold: it wrote to stderr, the control's stderr was empty, and its stdout differs from the
control's. Some tools exit 0 on an error but still say so: LibreSSL's `openssl gdst -sha256
release.txt` exits 0, as the control does, but prints `openssl:Error: 'gdst' is an invalid
command.` on stderr and no digest on stdout, so S1 passes with the reason "the same exit status as
the control, but an error on stderr and other stdout".

**Output:** pass (refused); fail (accepted), with whether stdout also equals the control's, and,
when the slip wrote to stderr, that the control did too or that stdout is the control's; `?`
when the run timed out or was killed. The exit statuses of the run and the control are recorded.

**Example.** `jq --sort-keys --indent 1 '.items | map(.name)' data.json` exits 0. The slip `swap@2`
swaps `--indent` and its value:

```console
$ jq --sort-keys 1 --indent '.items | map(.name)' data.json
1
```

Exit 0, like the control. S1 fails: jq took `1` as the filter and the filter as the value of
`--indent`, and printed `1`. Its stdout differs from the control's. A second accepted slip in the
same case, `missing-operand@5`, drops `data.json`: jq reads the empty stdin, prints nothing and
exits 0.

## S2 Error on stderr

**Kind:** M. **Input:** the run with stdout and stderr on separate pipes; the control's stdout; the
error-kind words.

**Procedure:**

| stderr | stdout | Outcome |
| --- | --- | --- |
| not empty | empty, or equal to the control's | pass |
| not empty | differs from the control's and holds an error-kind word | fail ("both") |
| not empty | differs from the control's, no error-kind word | pass |
| empty | not empty | fail ("error on stdout") |
| empty | empty | fail ("silent") |

**Output:** pass or fail, and where the error went: `stderr`, `stdout`, `both` or `none`.

**Example.** jq's flag typo `--osrt-keys` (from `--sort-keys`) writes its message to stderr and
nothing to stdout. Pass.

## S3 Names the slip in the head

**Kind:** M. **Input:** the head; the slip.

**Procedure:** look in the head for the token that names the slip, with or without its leading
dashes:

| Slip | Token looked for |
| --- | --- |
| `flag-typo`, `subcommand-typo` | the slipped token (`--osrt-keys`) |
| `missing-value` | the option whose value was dropped |
| `swap` | either moved token, if it has 2 or more characters besides dashes |
| `missing-operand` | none: S3 is n-a |
| file slips | the slipped file's base name |

**Output:** pass with the byte offset of the first hit; fail; n-a.

**Example.** The head of jq's flag typo:

```text
jq: Unknown option --osrt-keys
Use jq --help for help with command-line options,
or see the jq manpage, or online docs  at https://jqlang.github.io/jq
```

Pass: `--osrt-keys` is at byte 19. jq's parse errors in a data file, on the other hand
(`jq: parse error: Expected separator between values at line 4, column 26`), never name the file,
so S3 fails for every file slip of `jq-json`.

## S4 Place distance

**Kind:** M. **Input:** the agent view; the slip's place; the slipped file; the place patterns.

**Procedure:** n-a for argument slips. For a file slip, find every place the message reports,
with the patterns of `places.txt`, in this order of preference at one spot:

| ID | Form |
| --- | --- |
| `arrow` | `--> FILE:L:C` |
| `file-line-col` | `FILE:L:C` |
| `file-line` | `FILE:L` |
| `line-comma-column` | `line L, column C` |
| `line-column` | `line L column C`, `line L, col C` |
| `at-position` | `at position P` (a 0-based byte offset, turned into a line and column with the slipped file) |
| `source-line` | `source line L` |
| `file-at-line` | `at FILE line L` |
| `line-only` | `line L` |
| `caret` | a line with `^` under a line that quotes the input verbatim (found by code, not by a pattern) |

Take the first place in the message that is about the slipped file: one that names no file, or
names a file with the same base name. Compare it with the planted place.

- Pass: the same line, and the column within 1 of the planted column in bytes or in characters
  (tools differ on 0- and 1-based columns and on bytes against characters). A place with a line
  and no column passes on the right line.
- Fail: another line, a column more than 1 away, or no place for the slipped file.

**Output:** pass, fail or n-a; the pattern ID and matched text; the reported line and column; the
line distance (reported minus planted: positive means late); on the same line the column distance;
whether the place lies inside the head.

**Example.** `jq-json` drops the `,` at `data.json:4:20`. jq says:

```text
jq: parse error: Expected separator between values at line 4, column 26
```

Pattern `line-comma-column`, line distance 0, column distance +6: fail. The same case swaps two
tokens at 3:23 (`"size": 3},` to `3}, "size":`), and jq says
`Objects must consist of key:value pairs at line 3, column 24`: column distance +1, pass.
`gofmt -l -e shapes.go` with the `,` at `shapes.go:22:24` dropped says
`shapes.go:22:25: missing ',' in composite literal`: pattern `file-line-col`, +1, pass.

## S5 Fix round trip

**Kind:** M. **Input:** the agent view; the slip; the case's `may-try`; the suggestion grammar.
It reruns the tool, through every guard of a normal run, only in `run` and in
`score DIR --rerun CASES...` for a case found byte for byte in the case files you name
([safety.md](safety.md), guard 15). Plain `score DIR` runs nothing. With `--rerun`, the slip is
built again from the named case files and run again, and the candidates come only from that fresh
message, never from the stored one.

**Procedure:**

1. Find what the message proposes to write, with `suggestions.txt`, at most 5 candidates:

   | ID | Form (X is the text to write) |
   | --- | --- |
   | `did-you-mean-this` | `Did you mean this? X` |
   | `did-you-mean` | `did you mean X?`, `did you mean: 'X'?` |
   | `most-similar` | `The most similar command is X` |
   | `similar-name` | ``similar name exists: `X` `` |
   | `similar-argument` | `a similar argument exists: 'X'` |
   | `expected-single`, `expected-double` | `expected 'X'`, `expected "X"` (X up to 8 bytes) |
   | `expecting-single` | `expecting 'X'` |
   | `missing-single` | `missing 'X'` |
   | `fix-it` | clang's `fix-it:"FILE":{L:C-L:C}:"X"`, which also names the range to replace |

2. Build the fixed input:
   - **Argument slip:** put X in place of the slipped token, with the token's dashes (for a typo),
     or put X back where the word was dropped. A swap has no single word to replace: not run. The
     fix **runs only when it restores the original argv, or X is in the case's `may-try`**.
     Otherwise it is "candidate not run": a free-text suggestion could name an unsafe option.
   - **File slip:** write X at the place S4 found, once inserted and once replacing one byte; a
     fix-it replaces its own range. With no reported place, not run.
3. Rerun each fix that may run, from the named case and its fixture, after the control passes
   again and only if the tool's binary still has the recorded SHA-256. A fix passes when its exit status and stdout equal the
   control's.

**Output:** pass ("candidate passes": any candidate passes); fail ("none": the message proposes
nothing; or "candidate fails": every candidate that ran failed); `?` ("candidate not run"; a
rerun that could not tell; or "not rerun", when `score` was given no `--rerun` or the case was not
in the named case files or differs from the case that ran, or the stored slip differs from the
one the case files make, or the fresh message differs from the stored one). "none" stays a fail without any rerun,
since there is nothing to run. Each candidate is recorded with its pattern,
text, whether it lies in the head, its argv or file edit, and its run. **Restores** is recorded
when a passing fix gives back the original input byte for byte.

**Example.** jq proposes nothing: `Unknown option --osrt-keys` and `Use jq --help` match no
pattern, so S5 fails with "none" on every jq slip. The Go cases drop the same kind of `,` in the
same file. `go vet .` with the `,` at `shapes.go:23:43` dropped says
`vet: ./shapes.go:23:44: missing ',' in composite literal`. The candidate `,` (pattern
`missing-single`), inserted at 23:44, makes `go vet` pass again: S5 passes. The fixed file is not
byte for byte the original (the comma lands after the space, not before it), so it does not
restore. `gofmt -l -e shapes.go` with the `,` at 22:24 dropped says
`shapes.go:22:25: missing ',' in composite literal`; the same insertion gives code that parses but
is not formatted, so `gofmt -l` lists the file and its stdout differs from the control's. Both
candidates fail: S5 fails with "candidate fails".

## S6 Quoted input is verbatim

**Kind:** M. **Input:** the agent view; the slipped file.

**Procedure:** n-a for argument slips. Find the lines of the message that quote the input: gutter
lines (`  12 | text`, the gutter removed) and the line above a caret line. Compare each, byte for
byte and tabs included, with the slipped file: with the line the gutter names, or else with any
line.

**Output:** pass (every quoted line is verbatim); fail (one is not); n-a (the message quotes
nothing). Each quote is recorded with whether it matched and which line.

This is part b of the paste-back idea. Part a, running the commands a message tells the reader to
run, is not in v0.1.

**Example.** `sqlite3 -bail -safe -init schema.sql :memory:` with the `(` dropped at
`schema.sql:15:19` says:

```text
Parse error near line 15 of schema.sql: near "author_id": syntax error
  INSERT INTO books author_id, title, year) VALUES   (1, 'Rivers of Glass', 1998
                    ^--- error here
```

The quoted line joins lines 15 and 16 of the file, with the line end turned into spaces, so it
matches no input line. Fail.

## S7 Last line agrees

**Kind:** M (word lists, but only on the last line). **Input:** the last non-blank line of the
agent view; whether S1 refused.

**Procedure:** fail when a refused run's last line matches the success words of `s7.txt` (`ok`,
`done`, `success`, `passed`, `complete`, `finished`, `no errors`, `0 errors`, a check mark), or
when an accepted run's last line matches its error words (`error`, `fatal`, `fail`, `invalid`,
`unknown`, `cannot`, `not found`, `no such`, `denied`, `unexpected`, `syntax`). Otherwise pass.
Also recorded, as information only: whether the last line names the error at all.

**Output:** pass, fail, or n-a when there is no output; the last line.

**Example.** jq's flag typo ends with `or see the jq manpage, or online docs  at
https://jqlang.github.io/jq`: no success word, so pass, but the last line does not name the error.

## S8 Noise before the message

**Kind:** M. **Input:** the agent view; the place patterns; the error-kind words; the tokens S3
looks for.

**Procedure:** find the first line that names the slip, gives a place, or holds an error-kind
word. The noise is the number of bytes before that line. Pass when the line starts inside the head
(noise under 200 bytes); fail when it starts later or there is no such line. The total size of the
agent view is recorded beside it.

**Output:** pass or fail; noise bytes; total bytes.

**Example.** `go vet .` with the `,` at `shapes.go:23:43` dropped:

```text
# example.com/shapes
vet: ./shapes.go:23:44: missing ',' in composite literal
```

The package line comes first; the message starts at byte 21. Pass.

## J1 Head says what to write

**Kind:** R. **Not yet checked against human labels.** **Input:** the head; S3, S4 and S5.

**Procedure:** three parts.

- **K, kind:** the head holds an error-kind word from `j1.txt` (`unknown`, `unrecognized`,
  `invalid`, `unexpected`, `expected`, `missing`, `requires`, `no such`, `not a ... command`,
  `syntax error`, `parse error`, `mismatch`, `unmatched`, `unclosed`, `unterminated`,
  `bad option`, `illegal`, `not defined`, `could not open`).
- **W, where:** S3 passes, or S4 found a place inside the head, at any distance from the slip.
  This is why J1 is labelled "any distance": the headline counts only places within 1 line.
- **T, what to write:**
  - **T2**: an S5 candidate lies in the head;
  - **T1**: the head holds the original text: the original token for an argument slip, or for a
    file slip the dropped character in quotes (`','`) or the swapped tokens in their original
    order;
  - **T0p**: the head only points elsewhere (`--help`, `Run '... help'`, `See '`, `try '`, "for
    more information", a manual page, online docs, a URL);
  - **T0**: none of these.

J1 passes when K and W hold and T is T1 or T2. **Borderline** cases are listed, never folded in
silently: an error-kind word only after the head's first line, or a candidate that matches the
grammar but is not the original text.

**Output:** pass, fail or n-a; K, W and T; the borderline notes; the rule versions; the note "not
yet checked against human labels".

**Example.** jq's flag typo: K holds (`Unknown`), W holds (S3 passes), but T is T0p (the head
points to `--help` and the docs, and never says `--sort-keys`). J1 fails. gofmt's
`shapes.go:22:25: missing ',' in composite literal`: K (`missing`), W (S3 finds `shapes.go`), T2
(the candidate `,` is in the head). J1 passes.

**Where j1 v1 is wrong.** The demo ([examples/demo](../examples/demo/README.md)) shows one case.
greet 1.1 answers the swap of `Ada --lang` with

```text
greet: missing value for --name; write it right after the option, as in: --name Ada
```

which says what to write, and a person would follow it. J1 v1 judges T0, "does not say what to
write": for a swap, T1 looks for the two swapped words in their first order (`Ada --lang`), and the
message never writes them that way. Also, an original token shorter than 2 bytes, after its
dashes, never counts as T1, so `missing value for --times; ... as in: --times 2` is judged the same
way. These are known limits of the rule, kept as they are in v0.1 because J1 is not yet checked
against human labels; a change would come with a new rule version.

---

## The headline

Per tool, `slipcatch report` shows four mechanical shares, each a count over n with a 95% Wilson
interval:

| Share | Counts a slip when |
| --- | --- |
| refused | S1 passes |
| on stderr | S2 passes |
| named or placed near the slip | an argument slip: S3 passes. A file slip: S4 found a place for the slipped file in the head within 1 line of the planted line |
| fix passes | S5 passes |

A file slip whose reported place is more than 1 line away is not counted as placed. It is
counted apart, as **placed far**, beside the share. S4's own pass needs more (the same line, the
column within 1); the headline asks only whether the place is near enough to find the slip.

Each share has a fixed n: refused counts over the slips that ran and could tell; on stderr over
the refused slips; named or placed over the refused slips that can be named or placed (every file
slip, and argument slips with a word to name); fix passes over the refused slips whose fix was
judged. Slips that could not tell (`?`) are in no n.

J1 is shown beside them as its own share, labelled "rule j1 v1, any distance", with "not yet
checked against human labels": its W part counts a place in the head at any distance, not only
near the slip as the headline does. The headline of a run of all four jq cases on macOS, from
`scorecard.md`:

```text
| Tool | Version | Slips | ? | Refused (S1) | Error on stderr (S2) | Named or placed near the slip in the head (S3/S4) | Placed far | Fix passes (S5) |
|---|---|---|---|---|---|---|---|---|
| jq | jq-1.7.1-apple | 73 | 0 | 67/73, 91.8% (83.2–96.2) | 67/67, 100.0% (94.6–100.0) | 57/67, 85.1% (74.7–91.7) | 6 | 0/67, 0.0% (0.0–5.4) |
```

and beside it, J1: `3/67, 4.5% (1.5–12.4)`, rule `j1 v1, suggestions v1, places v1`, any
distance, not yet checked against human labels. The same row is in the committed
[jq page](tools/jq.md#macos).
