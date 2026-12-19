# Worked example: jq's error messages

A real run of the four jq cases in `cases/jq.cases`, on macOS (darwin/arm64) with
jq-1.7.1-apple and slipcatch 0.1.0-dev, on 2026-12-19. Then the same loop on a small tool whose
messages could be changed. Every output below was printed by these runs; lines left out are
marked.

## The cases

Four known-good commands, each for one way input reaches jq: options, a value given with
`--arg`, a JSON file, and a jq program file.

```text
== jq-args
tool: jq
argv: ["jq", "--sort-keys", "--indent", "1", ".items | map(.name)", "data.json"]
files: jq-data
takes-value: --indent
slips: flag-typo missing-value missing-operand swap
version: ["jq", "--version"]

== jq-json
tool: jq
argv: ["jq", ".items[0].name", "data.json"]
files: jq-data
slip-file: data.json
slips: drop-close drop-open drop-separator drop-quote swap-tokens
version: ["jq", "--version"]

== jq-from-file
tool: jq
argv: ["jq", "--raw-output", "--from-file", "report.jq", "orders.json"]
files: jq-report
slip-file: report.jq
takes-value: --from-file
version: ["jq", "--version"]

== jq-arg
tool: jq
argv: ["jq", "--raw-output", "--arg", "want", "pear", ".items[] | select(.name == $want) | .size", "data.json"]
files: jq-data
takes-value: --arg
version: ["jq", "--version"]
```

`cases/files/jq-data/data.json`, the file the `jq-json` slips change:

```json
{
  "items": [
    {"name": "apple", "size": 3},
    {"name": "pear", "size": 5}
  ],
  "count": 2
}
```

## Check, list, run

These cases come with the repository, so they were read before anything ran, as the skill asks
for any case file you did not write yourself.

```text
$ slipcatch lint cases/jq.cases
slipcatch: 4 cases in 1 file, no problems
```

```text
$ slipcatch doctor cases/jq.cases
slipcatch 0.1.0-dev on darwin/arm64
network sandbox: no; no network sandbox on darwin: tools run with this machine's network; the offline variables are the only guard
case jq-args: jq at /usr/bin/jq (sha256:e4d3227110f47972f7f026c24f626ecf828081b44005890dcf819244a87a3c0e)
case jq-args: version: jq-1.7.1-apple
(six lines for the other three cases left out)
slipcatch: doctor checked 4 cases, all programs found; network sandbox: no
```

`slips` runs nothing. It printed 73 slips; a few of them:

```text
$ slipcatch slips cases/jq.cases
jq-args	flag-typo@1:2	argv[1]	"--sort-keys" -> "--osrt-keys"
jq-args	missing-value@3	argv[3]	"1" -> ""
jq-args	missing-operand@5	argv[5]	"data.json" -> ""
jq-args	swap@2	argv[2]	"--indent 1" -> "1 --indent"
jq-json	drop-close@3:32	data.json:3:32	"}" -> ""
jq-json	drop-quote@2:9	data.json:2:9	"\"" -> ""
jq-json	drop-separator@4:20	data.json:4:20	"," -> ""
jq-json	swap-tokens@3:23	data.json:3:23	"\"size\": 3}," -> "3}, \"size\":"
(65 more lines)
slipcatch: 73 slips in 4 cases (seed 1, max 20), fingerprint sha256:916c2397d995f0069b2b7897e63ff7f2d79d7be0bc97f4a34f71ffdd2b33ede6
```

```text
$ slipcatch run cases/jq.cases --out out/before
slipcatch: no network sandbox on darwin: tools run with this machine's network; the offline variables are the only guard
case jq-args: control passed; 17 of 17 slips ran, 14 refused
case jq-json: control passed; 20 of 20 slips ran, 20 refused
case jq-from-file: control passed; 20 of 20 slips ran, 18 refused
case jq-arg: control passed; 16 of 16 slips ran, 15 refused
slipcatch: 73 slips on 1 tool, 67 refused, 57 placed near the slip, 0 fixes pass, 0 could not tell
```

Exit 0. Every control passed, so all 73 slips ran, and `run` scored them, trying the fixes that
messages suggested. To score the stored runs again:

```text
$ slipcatch score out/before
slipcatch: 73 slips on 1 tool, 67 refused, 57 placed near the slip, 0 fixes pass, 0 could not tell; 3 fixes not judged: not rerun (score DIR --rerun CASES reruns them)
$ slipcatch score out/before --rerun cases/jq.cases
slipcatch: 73 slips on 1 tool, 67 refused, 57 placed near the slip, 0 fixes pass, 0 could not tell
```

The first runs no program. Three slips in `jq-from-file` had a message with a fix that slipcatch
could try (jq's `expecting '}'` and the like), so their S5 became `?`, "not rerun", and the
scorecard leaves them out of "fix passes". The second made every slip again from
`cases/jq.cases`, ran it again, took the fixes from the fresh messages, which matched the stored
ones, and wrote a `scores.jsonl` identical to the one `run` wrote. All three fixes failed.
Use plain `score` on a results folder you did not make; nothing in it is ever run.

## What came back

Before the report exists, or to see every slip at once, this prints the case, the slip, the exit
status and the head (the first 200 bytes an agent sees, `\n` for a line break) of each slipped run:

```sh
jq -r 'select(.role=="slip") | [.case, .slip.id, .agent.exit, (.head // "")] | @tsv' out/before/runs.jsonl
```

Some of its lines, in four groups:

```text
jq-args	flag-typo@1:2	2	jq: Unknown option --osrt-keys\nUse jq --help for help with command-line options,\nor see the jq manpage, or online docs  at https://jqlang.github.io/jq\n
jq-arg	flag-typo@2:2	2	jq: Unknown option --rag\nUse jq --help for help with command-line options,\nor see the jq manpage, or online docs  at https://jqlang.github.io/jq\n

jq-args	missing-value@3	3	jq: error: data/0 is not defined at <top-level>, line 1:\ndata.json\njq: 1 compile error\n
jq-arg	swap@1	3	jq: error: pear/0 is not defined at <top-level>, line 1:\npear\njq: 1 compile error\n

jq-json	drop-close@3:32	5	jq: parse error: Unmatched ']' at line 5, column 3\n
jq-json	drop-quote@2:9	5	jq: parse error: Invalid string: control characters from U+0000 through U+001F must be escaped at line 3, column 6\n
jq-json	drop-separator@4:20	5	jq: parse error: Expected separator between values at line 4, column 26\n

jq-args	missing-operand@5	0	
jq-args	swap@2	0	1\n
jq-arg	missing-operand@6	0	
jq-from-file	swap-tokens@1:9	0	Lin: 26 in 1 orders\nAda: 13 in 2 orders\n
```

What this shows, read by hand from the run (the scores below are what slipcatch computes):

1. **Option typos are refused and named, with no fix.** Exit 2, on stderr, and the first line
   names the bad option as given. But no line says `--sort-keys`: the next two lines send the
   reader to `--help`, the manual and a web page. An agent must run `jq --help` and search it.
2. **A dropped value is blamed on the wrong word.** Without its value, `--indent` took the filter
   as its value, and jq then read `data.json` as the filter. The message is about `data/0`, and
   names neither `--indent` nor the missing value. Swaps in `jq-arg` do the same with `pear` and
   `want`. These are the messages most likely to send an agent the wrong way.
3. **JSON places are near the slip, often not at it, and never name the file.** A `}` dropped on
   line 3, column 32 was reported at line 5, column 3; a `"` dropped on line 2, column 9 at line
   3, column 6; a `,` dropped on line 4, column 20 at line 4, column 26. Of the 20 heads, one
   names `data.json` (`jq: error (at data.json:2): ...`, after a dropped first `{`); the
   `parse error` lines do not, so with several input files an agent cannot tell which one is
   broken.
4. **Some slips were accepted.** With its file name dropped, jq read the empty standard input,
   printed nothing and exited 0, as the control did; an agent sees success. Two swaps in `jq-args`
   printed `1` with exit 0. Not every accepted slip is a fault: `swap-tokens@1:9` swapped two
   words of a comment in `report.jq`, and the output equals the control's. Read the stdout
   difference before you call an accepted slip a finding.

In `jq-from-file`, the slips land in a jq program, and jq quotes the line it stopped at with
"(Unix shell quoting issues?)", a guess that cannot apply to a program read from a file.

## The scores

```text
$ slipcatch report out/before
slipcatch: report on 73 slips on 1 tool written to out/before: scorecard.json, scorecard.md, worst.md, rows.draft with 64 draft rows
```

The headline of `scorecard.md`, then J1, kept apart:

```text
| Tool | Version | Slips | ? | Refused (S1) | Error on stderr (S2) | Named or placed near the slip in the head (S3/S4) | Placed far | Fix passes (S5) |
|---|---|---|---|---|---|---|---|---|
| jq | jq-1.7.1-apple | 73 | 0 | 67/73, 91.8% (83.2–96.2) | 67/67, 100.0% (94.6–100.0) | 57/67, 85.1% (74.7–91.7) | 6 | 0/67, 0.0% (0.0–5.4) |

Rule j1 v1, suggestions v1, places v1, not yet checked against human labels. Kept apart from the mechanical shares. J1's "places the slip" part counts a
place in the head at any distance from the slip, not only near it as the headline does.

| Tool | J1 passes (rule j1 v1, any distance) |
|---|---|
| jq | 3/67, 4.5% (1.5–12.4) |
```

And its count of every score:

```text
| Score | pass | fail | n-a | ? |
|---|---|---|---|---|
| S1 refused | 67 | 6 | 0 | 0 |
| S2 error on stderr | 67 | 0 | 6 | 0 |
| S3 names the slip | 27 | 40 | 6 | 0 |
| S4 place distance | 14 | 23 | 36 | 0 |
| S5 fix round trip | 0 | 67 | 6 | 0 |
| S6 quoted input verbatim | 0 | 0 | 73 | 0 |
| S7 last line agrees | 71 | 0 | 2 | 0 |
| S8 noise before the message | 67 | 0 | 6 | 0 |
| J1 says what to write (rule j1 v1, any distance) | 3 | 64 | 6 | 0 |
```

The scores agree with the reading above. jq refuses most slips, on stderr, and names most of
them in the head. Of 37 reported places, 23 are not at the slip (S4), and 6 file slips are
placed more than a line away ("placed far"), so they do not count in the headline. No fix
works (S5: 0 of 67): 64 messages suggest none, and the three that do were tried and failed.
The worst messages in `worst.md` are three places far from the slip in the jq program file, then
the two dropped values. The first and the fourth:

````text
### jq-from-file drop-separator@2:36

Slip: drop-separator, ";" to "". Command: `jq --raw-output --from-file report.jq orders.json`. Exit 3 (control 0).
J1 fail: the head does not say what to write (T0). Named or placed near the slip in the head: no (placed far: line 10, +8 from the slip). Before the message: 0 bytes of 219.

```text
jq: error: syntax error, unexpected end of file (Unix shell quoting issues?) at <top-level>, line 10:
| "\(.customer): \(.spent) in \(.orders) orders"                                                
j
```

### jq-arg missing-value@3

Slip: missing-value, "want" to "". Command: `jq --raw-output --arg pear '.items[] | select(.name == $want) | .size' data.json`. Exit 3 (control 0).
J1 fail: the head neither names nor places the slip; does not say what to write (T0). Named or placed near the slip in the head: no. Before the message: 0 bytes of 87.

```text
jq: error: data/0 is not defined at <top-level>, line 1:
data.json
jq: 1 compile error
```
````

The `;` that ends a `def` on line 2 was dropped, and jq reported the end of the file, line 10. The
lone `j` is where the head's 200 bytes end.

Its "Accepted slips" section lists the six slips that exited 0 like the control, each with its
stdout against the control's. Two of them it marks "Stdout equals the control's": the moved
`--from-file` and the swap inside a comment. One of the others:

````text
### jq-args missing-operand@5

Slip: missing-operand, "data.json" to "". Command: `jq --sort-keys --indent 1 '.items | map(.name)'`. Exit 0, as the control's.

```text
- [
-  "apple",
-  "pear"
- ]
```
````

`rows.draft` holds 64 drafts in throwline's row format, one per refused slip that failed J1, with
`cause: TODO` and `write: TODO` for a person to fill in.

## A tool you can change

jq's messages are not ours to change, so the second half of the loop ran on `greet`, a small
shell script made for this example and kept outside the repository: `greet --name NAME [--loud]
FILE` prints `hello NAME`. In a folder of its own, its case was `cases/greet.cases`, with
`cases/files/greet-names/names.txt` as its fixture:

```text
== greet-args
tool: greet
argv: ["greet", "--name", "ada", "--loud", "names.txt"]
files: greet-names
takes-value: --name
version: ["greet", "--version"]
```

The script was in `bin/`, so every command put that folder first on PATH. Before the change,
every error was the word `error` with exit 1, and `greet --version` printed `error` too:

```text
$ PATH="$PWD/bin:$PATH" slipcatch run cases --out out/before
slipcatch: no network sandbox on darwin: tools run with this machine's network; the offline variables are the only guard
case greet-args: control passed; 11 of 11 slips ran, 7 refused
slipcatch: 11 slips on 1 tool, 7 refused, 0 placed near the slip, 0 fixes pass, 0 could not tell
$ PATH="$PWD/bin:$PATH" slipcatch report out/before
slipcatch: report on 11 slips on 1 tool written to out/before: scorecard.json, scorecard.md, worst.md, rows.draft with 7 draft rows
```

The change: each error names the bad token, says what to write, and exits 2; a second file name
is refused instead of replacing the first; `--version` prints `greet 0.2`. The same cases, run
into a new folder:

```text
$ PATH="$PWD/bin:$PATH" slipcatch run cases --out out/after
slipcatch: no network sandbox on darwin: tools run with this machine's network; the offline variables are the only guard
case greet-args: control passed; 11 of 11 slips ran, 9 refused
slipcatch: 11 slips on 1 tool, 9 refused, 8 placed near the slip, 0 fixes pass, 0 could not tell
$ PATH="$PWD/bin:$PATH" slipcatch report out/after
slipcatch: report on 11 slips on 1 tool written to out/after: scorecard.json, scorecard.md, worst.md, rows.draft with 3 draft rows
```

Exit and head of each slip, before and after, from the `jq` command above:

```text
slip              before                 after
flag-typo@1:2     1  error\n             2  greet: unknown option --anme; the options are --name NAME and --loud\n
missing-value@2   0  hello --loud\n      0  hello --loud\n
missing-operand@4 1  error\n             2  greet: missing FILE: write greet --name NAME FILE\n
swap@1            0  hello --loud\n      2  greet: one FILE only; got ada and names.txt\n
swap@2            0  hello --loud\n      2  greet: one FILE only; got ada and names.txt\n
swap@3            0  hello ada\n         0  hello ada\n
```

(The five other flag typos changed as `flag-typo@1:2` did.) Then compare:

```text
$ slipcatch compare out/before out/after
Each share is k of n; both folders count n by the same rule, and a slip that could not tell (?) is in no n:
  refused: n = slips that ran and could tell (S1 pass or fail)
  on_stderr: n = refused slips (S2 pass or fail)
  placed_in_head: n = refused slips that can be named or placed: every file slip, and argument slips with a word to name
  fix_passes: n = refused slips whose fix was judged (S5 pass or fail; a fix not run is ?)
greet refused: 63.6% (7/11) -> 81.8% (9/11), +18.2 points
greet on_stderr: 100.0% (7/7) -> 100.0% (9/9), +0.0 points (n 7 -> 9; could not tell 0 -> 0)
greet placed_in_head: 0.0% (0/6) -> 100.0% (8/8), +100.0 points (n 6 -> 8; could not tell 0 -> 0)
greet fix_passes: 0.0% (0/7) -> 0.0% (0/9), +0.0 points (n 7 -> 9; could not tell 0 -> 0)
slipcatch: compared 4 shares on 1 tool; no --fail-on threshold set
```

Exit 0. The same two folders in the other order, as if the change had made things worse:

```text
$ slipcatch compare out/after out/before --fail-on 5
(the same five lines on n)
greet refused: 81.8% (9/11) -> 63.6% (7/11), -18.2 points, DROPPED past the threshold
greet on_stderr: 100.0% (9/9) -> 100.0% (7/7), +0.0 points (n 9 -> 7; could not tell 0 -> 0)
greet placed_in_head: 100.0% (8/8) -> 0.0% (0/6), -100.0 points (n 8 -> 6; could not tell 0 -> 0), DROPPED past the threshold
greet fix_passes: 0.0% (0/9) -> 0.0% (0/7), +0.0 points (n 9 -> 7; could not tell 0 -> 0)
slipcatch: FAILED: 2 of 4 shares dropped by more than 5 points
```

Exit 1. J1 went from 0 of 7 to 6 of 9 (`| greet | 6/9, 66.7% (35.4–87.9) |` in the second
scorecard). Its three fails show why J1 is kept apart. `greet: missing FILE: write greet --name
NAME FILE` does say what to write, but the rule finds no name or place in it, since a dropped
operand leaves no token to name, and marks it T0. `greet: one FILE only; got ada and names.txt`
fails for lack of an error-kind word. Read the messages, not only the J1 figure.

Two slips are still accepted. `swap@3` moved `--loud` after the file name, which greet allows;
its output equals the control's `hello ada`, so it is not a fault. `missing-value@2` is: without
its value, `--name` took `--loud` as the name. The next change is to refuse a value that starts
with `--`. That is how the loop goes: one kind of failure per round, the same cases each time.
