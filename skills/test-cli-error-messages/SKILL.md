---
name: test-cli-error-messages
description: Tests and scores a command-line tool's error messages for coding agents with slipcatch. It plants one small slip at a time in a known-good command or input file - a typo in an option or subcommand, a dropped value or operand, a missing bracket, comma or quote - runs the tool in a fresh folder, and checks what comes back - refused or not, on stderr, the bad token or its file, line and column named in the first 200 bytes, a suggested fix that works. Use when someone maintains a CLI, compiler, linter, formatter or build tool and wants to test, score or improve its error messages for AI agents, make it agent-friendly, find bad input it accepts with exit 0, or check that a change to the messages made them better; also for writing slipcatch cases and reading slipcatch codes such as E-CASE or E-RUN. Skip it for fixing a failed command of your own, for unit tests of the tool's logic, for crash or security fuzzing, and for MCP servers, which slipcatch does not test yet.
license: Apache-2.0
compatibility: Needs the slipcatch program (built with Go 1.25 or later) and the tool under test on PATH. macOS and Linux. A case file is code, so read it before running it. slipcatch runs each case in a fresh folder with a fixed environment and a fake home folder. It has no network of its own; on macOS the tools it runs keep the machine's network.
metadata:
  project: slipcatch
  version: "0.1.0"
---

# Test CLI error messages

slipcatch measures what a tool prints when its input has one small mistake in it. You give it a
command that works; it plants one slip at a time, runs the tool, and scores the answer for a
coding agent: was the slip refused, did the error go to stderr, does the head (the first 200
bytes) name the bad token or its place, does a suggested fix work. Then you change the tool's
messages, run again, and compare the two runs.

It tests the tool's messages, not the agent and not the tool's logic. It runs no model. Paths that
start with `cases/` or `docs/` are in the slipcatch repository,
https://github.com/ravistakumar/slipcatch; `references/` is in this skill's folder.

## Before you start

1. The program. `command -v slipcatch` prints a path when it is installed, and
   `slipcatch version` prints its version. Without it, check for Go: `command -v go` must print a
   path and `go version` must say 1.25 or later. When Go is missing or older, stop, run no `go`
   command, and tell the user that slipcatch builds with Go 1.25 or later. With Go, and after the
   user agrees, since it fetches code from GitHub:

   ```sh
   go install github.com/ravistakumar/slipcatch/cmd/slipcatch@latest
   ```

   It goes into `$(go env GOPATH)/bin`, or `$GOBIN` when that is set. If `command -v slipcatch`
   still prints nothing, that folder is not on PATH: tell the user, and change a shell profile only
   after their yes. In a clone of the repository, `make build` writes `bin/slipcatch` instead.
2. The tool. slipcatch runs the program named first in each case's `argv`, found on PATH. To test
   a build of the project you are working in, put its folder first on PATH for every slipcatch
   command, for example `PATH="$PWD/bin:$PATH" slipcatch ...`, and check with `slipcatch doctor`
   which file it found.
3. Consent. Test only tools the user maintains or asked you to test. A case for docker, podman,
   npm, npx, yarn, pnpm or gh must say `care: yes` (lint refuses it otherwise), and so should any
   other tool with network, daemon or account hazards. slipcatch skips a care case unless the run
   has `--allow-care`. Never add `--allow-care` on your own: show the user the care cases and
   their argv, and wait for a clear yes in this conversation. When no one can answer, as in a
   subagent or a scheduled run, leave the care cases out and say so in your report.
4. Trust. A case file is code: slipcatch runs what it says, and its never-run list is a list of
   known hazards, not a sandbox. A case can still start other programs through a script in its
   fixture, a git alias or awk's `system()`.
   So before you run a case file you did not write yourself in this session (from the
   repository, a pull request, an issue or the web), show the user its cases and wait for a yes.
   A results folder is data: `score`, `report` and `compare` never run anything from it, and
   `score` reruns a tool only for case files you name with `--rerun`.

## The loop

The output below is from real runs on macOS on 2026-12-19, of the jq cases in `cases/jq.cases`
with jq-1.7.1-apple. `references/worked-example-jq.md` has the full run and what it found. For
your tool, name its case file instead, or a folder: a folder gives every `.cases` file in it.

1. Pick two to five commands of the tool that work, one for each way input reaches it: options,
   a subcommand, an input file it parses. Each must be offline, change nothing outside its own
   folder, finish in under 20 seconds, print the same bytes every time, and write nothing to
   stderr. A dry run, a check, a lint or a format check of a small fixture is the usual choice.
   `argv[0]` is the tool itself, never a wrapper such as `env`, `xargs`, `timeout` or `nice`.
   Name files with relative paths inside the fixture: lint refuses absolute paths (`/dev/null`
   too, and `-o/x` or `@/etc/x`), a leading `~`, `..` and URLs in argv, and tokens that look
   like a network address need `care: yes`.
2. Write them as cases in `cases/<tool>.cases`, with fixture files in `cases/files/<name>/`
   beside it. `references/writing-cases.md` lists every key and how to keep a case safe. Two of
   the four cases in `cases/jq.cases`, one for argument slips and one for file slips:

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
   ```

3. Lint them. `slipcatch lint cases/jq.cases` printed
   `slipcatch: 4 cases in 1 file, no problems`, exit 0. A problem names the file, line and case,
   says what to write, and ends with a code; lint exits 3 on any. A file with two bad cases gave:

   ```text
   cases/bad.cases:4: case jq-bad: remove "-n" from takes-value: it is protected, and dropping its value would change what it does [E-CASE-PROTECTED]
   cases/bad.cases:9: case git-bad: remove this case: the argv token "fetch" is never run with git, and cases cannot override that list [E-CASE-NEVER-RUN]
   slipcatch: 2 problems in 2 cases; each line says what to write instead
   ```

4. Look at the slips before anything runs. `slipcatch slips cases/jq.cases` runs nothing. It
   prints each slip that `run` would run and a fingerprint of the list (two of 73 lines here):

   ```text
   jq-args	flag-typo@1:2	argv[1]	"--sort-keys" -> "--osrt-keys"
   jq-json	drop-close@3:32	data.json:3:32	"}" -> ""
   slipcatch: 73 slips in 4 cases (seed 1, max 20), fingerprint sha256:916c2397d995f0069b2b7897e63ff7f2d79d7be0bc97f4a34f71ffdd2b33ede6
   ```

   Read the slipped commands. If one of them could do harm, the case is wrong: change the case,
   not the slip. Then `slipcatch doctor cases/jq.cases` shows which program file each case will
   run and its version:

   ```text
   case jq-args: jq at /usr/bin/jq (sha256:e4d3227110f47972f7f026c24f626ecf828081b44005890dcf819244a87a3c0e)
   case jq-args: version: jq-1.7.1-apple
   ```

5. Run them into a new folder. `run` refuses a folder that already holds a run. A folder named
   `out/` keeps results away from anything committed.

   ```sh
   slipcatch run cases/jq.cases --out out/before
   ```

   ```text
   slipcatch: no network sandbox on darwin: tools run with this machine's network; the offline variables are the only guard
   case jq-args: control passed; 17 of 17 slips ran, 14 refused
   case jq-json: control passed; 20 of 20 slips ran, 20 refused
   case jq-from-file: control passed; 20 of 20 slips ran, 18 refused
   case jq-arg: control passed; 16 of 16 slips ran, 15 refused
   slipcatch: 73 slips on 1 tool, 67 refused, 57 placed near the slip, 0 fixes pass, 0 could not tell
   ```

   `run` stores every run in `runs.jsonl` and scores it into `scores.jsonl`. Each case runs its
   unchanged command first, the control. When the control does not give what the case expects,
   every slip of that case is "could not tell" (`?`) and nothing else runs. Exit 0 means done;
   3 means some slips could not tell, and each case's line says why.

   `slipcatch score DIR` scores the stored runs again and runs nothing. A fix that a message
   suggests (S5) can only be judged by running the tool, so without `--rerun` those fixes stay
   `?` and the last line says how many:

   ```text
   $ slipcatch score out/before
   slipcatch: 73 slips on 1 tool, 67 refused, 57 placed near the slip, 0 fixes pass, 0 could not tell; 3 fixes not judged: not rerun (score DIR --rerun CASES reruns them)
   $ slipcatch score out/before --rerun cases/jq.cases
   slipcatch: 73 slips on 1 tool, 67 refused, 57 placed near the slip, 0 fixes pass, 0 could not tell
   ```

   With `--rerun`, slipcatch makes each slip again from the named case files, runs it again, and
   takes fixes only from that fresh message, never from text stored in the folder. A slip that
   differs from the case files, or whose fresh message differs from the stored one, keeps S5 `?`.
   The second command wrote the same `scores.jsonl` as `run`. Use plain `score` on a results folder you did not make.
   `run` judges the fixes itself; if you scored without `--rerun` since, score again with it
   before `report`, or the scorecard leaves those fixes out and says so.

6. Write the report and read it. `slipcatch report out/before` printed
   `slipcatch: report on 73 slips on 1 tool written to out/before: scorecard.json, scorecard.md, worst.md, rows.draft with 64 draft rows`.
   Read `worst.md` first. It quotes up to five messages per tool that help an agent least, then
   lists the slips the tool accepted, with their stdout against the control's. One entry:

   ````text
   ### jq-arg missing-value@3

   Slip: missing-value, "want" to "". Command: `jq --raw-output --arg pear '.items[] | select(.name == $want) | .size' data.json`. Exit 3 (control 0).
   J1 fail: the head neither names nor places the slip; does not say what to write (T0). Named or placed near the slip in the head: no. Before the message: 0 bytes of 87.

   ```text
   jq: error: data/0 is not defined at <top-level>, line 1:
   data.json
   jq: 1 compile error
   ```
   ````

   Then read `scorecard.md` for the shares, each as k of n, the percent and a 95% interval. Its
   headline and J1 lines for jq:

   ```text
   | Tool | Version | Slips | ? | Refused (S1) | Error on stderr (S2) | Named or placed near the slip in the head (S3/S4) | Placed far | Fix passes (S5) |
   | jq | jq-1.7.1-apple | 73 | 0 | 67/73, 91.8% (83.2–96.2) | 67/67, 100.0% (94.6–100.0) | 57/67, 85.1% (74.7–91.7) | 6 | 0/67, 0.0% (0.0–5.4) |

   | Tool | J1 passes (rule j1 v1, any distance) |
   | jq | 3/67, 4.5% (1.5–12.4) |
   ```

   jq refuses most slips and names the bad token, 6 file slips are placed more than a line away,
   no message suggests a fix that works, and by rule J1 only 3 of 67 say what to write. The
   scorecard also splits every share by slip kind. "Reading the scores" below says what each
   score means.
7. Change the tool's messages, one kind of failure at a time, in the tool's own code. Fix the
   message for every input of that kind, not for the slips slipcatch planted. A message serves an
   agent when, in its first line, on stderr, with a non-zero exit, it names the bad token or its
   file, line and column, and says what to write. From a small test tool, `greet`, after its
   one-word `error` message was changed:
   `greet: unknown option --anme; the options are --name NAME and --loud`.
8. Build the tool, run the same cases into a second folder, report, and compare. For `greet`,
   whose build is in `bin/`, the `run` and `report` commands had `PATH="$PWD/bin:$PATH"` in front:

   ```sh
   slipcatch run cases --out out/after
   slipcatch report out/after
   slipcatch compare out/before out/after
   ```

   ```text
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

   With `--fail-on PCT`, compare exits 1 when a headline share drops by more than PCT points, and
   its last line starts `slipcatch: FAILED:`. Keep both folders, so the change can be shown.
   `references/worked-example-jq.md` has both runs of `greet`.

Done when the second run's slips run with 0 could not tell, `compare` shows the shares you set
out to raise went up and none dropped, and you have shown the user `worst.md` of both runs.

## Shortcuts that are not allowed

Each of these raises a score while the messages stay as bad as they were.

- Never change a case to dodge a slip: no dropping a kind from `slips`, no new `protect` tokens.
  The two runs of a comparison use the same case files, `--seed` and `--max`; a case that has to
  change starts a new pair of runs.
- Never make the tool detect slipcatch: not its environment (`TERM=dumb`, `NO_COLOR=1`,
  `LC_ALL=C`), not its folder names, not the slipped tokens.
- Never add `--allow-care`, or remove `care: yes`, without the user's yes.
- Never call a rule-judged figure (J1) checked by people. Until a labelled sample exists, it
  carries the words "not yet checked against human labels"; keep them when you quote it.
- Never edit `runs.jsonl`, `scores.jsonl` or the report files by hand. `slipcatch score DIR`
  recomputes the scores from the stored runs; a figure that it cannot recompute is not a result.
  `score DIR` alone runs no program; `--rerun CASES` reruns only the cases you name.

## Reading the scores

Mechanical scores (M) are fixed checks on bytes and exit statuses. J1 is judged by rules over
words (R), so it can be wrong about meaning, and is shown apart. Each slip gets pass, fail, n-a
(does not apply) or `?` (could not tell) on each score. `docs/scores.md` has the exact rules.

| Score | What it checks | Kind |
| --- | --- | --- |
| S1 Refused | The slipped run's exit status differs from the control's; or the status is the same, but the slip wrote to stderr where the control wrote nothing and its stdout differs from the control's. Otherwise the slip was accepted: the tool went on with input it should have refused | M |
| S2 Error on stderr | The error is on stderr, not mixed into stdout, and not silent | M |
| S3 Names the slip | The head holds the slipped token, or for a file slip, the file's name | M |
| S4 Place | How far the place the message reports (`FILE:L:C`, `line L, column C` and others) is from the slip: lines apart, and columns apart with a tolerance of one | M |
| S5 Fix round trip | A fix the message suggests ("did you mean X") makes the command work again when applied | M |
| S6 Quoted input | An input line the message quotes equals that line of the file | M |
| S7 Last line agrees | The last line does not say "done" or "ok" after a failure, or "error" after a success | M |
| S8 Noise | Bytes before the first line about the error, and the total size | M |
| J1 Says what to write | The head says what kind of error, where, and what to write | R |

The headline for a tool is four mechanical shares, each with a 95% interval: refused (S1), error
on stderr (S2), named or placed near the slip in the head (S3/S4), and fix passes (S5). An
argument slip counts as named when the slipped word is in the head. A file slip counts as placed
only when the place the message reports is in the head and within 1 line of the slip; places
further away are counted apart, as "placed far". J1 counts a place at any distance. A wide
interval means too few slips: add cases rather than reading much into it.

What to change for each failure:

- S1 fails: the tool accepted bad input. This is the most serious finding. In the jq run, a
  dropped file name made jq read empty stdin and print nothing, with exit 0. Read each accepted
  slip before you call it a finding: when its output equals the control's, the slip may have
  landed where it changes nothing, such as a swap of words in a comment.
- S2 fails: write errors to stderr, and keep stdout for results.
- S3 or S4 fails: quote the bad token as it was given, and give `FILE:LINE:COLUMN` for input files.
  In the jq run, a dropped `;` on line 2 of a jq program was reported at line 10, the end of the
  file: "placed far".
- S5 fails, or the message has no candidate: suggest the nearest valid option or subcommand.
- S7 fails: end with the error, not with usage text or "done".
- S8 is high: put the error first, before banners, progress lines or a page of usage.

## When a run could not tell

A slip that could not tell has a reason code. Fix the case or the machine, never the rule.

| Code | What happened | Do |
| --- | --- | --- |
| `E-RUN-CONTROL` | The unchanged command did not exit as `expect` says, wrote to stderr, gave different bytes in its two runs, passed the capture cap, or could not tell itself (such as `E-RUN-LIMIT`) | Run the argv by hand in an empty folder; fix the argv, its fixture, `expect`, or set `control-stderr: any` when the tool always prints there on success |
| `E-RUN-CARE` | The case is `care: yes`, or runs a care program, and the run had no `--allow-care` | Ask the user; without a yes, leave the case out |
| `E-RUN-NETNS` | A care case on Linux, where the kernel refused a network namespace | Run it where namespaces work, or leave it out |
| `E-RUN-NOT-FOUND` | The program, or one from `needs`, is not on PATH | Install it, or put its folder first on PATH |
| `E-RUN-SETUP` | The fresh folder, the fixture, the program or the run's limits could not be set up | Read the detail; check that PATH finds the same file `doctor` shows. Where it says that the limits cannot be set, start slipcatch from a shell whose own `ulimit -t` and `ulimit -f` are no lower |
| `E-RUN-LIMIT` | The run's folder grew past 64 MiB in all | Choose a command that writes less; a slip that makes the tool write without end is a finding to read |
| `E-RUN-NEVER-RUN`, `E-RUN-PROTECTED` | A guard stopped this slip before it ran: the slipped argv, or a file name on the way to the program's real file, is on the never-run list, reaches outside the run, or touches a protected token | Nothing ran, so nothing to fix in the tool; leave the guard alone |

Inside a sandbox, Apple's tools in `/usr/bin` (git, make, python3, clang) can print
"couldn't create cache file" on stderr, so their controls fail with `E-RUN-CONTROL`. That is the
sandbox, not the tool: run those cases outside it, and never loosen the control to get past it.

## What slipcatch does not protect

On macOS there is no network sandbox: a tool can reach the network, and the offline variables
(`GOPROXY=off`, `npm_config_offline=true` and others) are the only guard. Each run gets a fresh
folder, a fake HOME and a fixed environment, and lint refuses argv tokens that reach outside the
run (absolute paths, also attached ones such as `-o/x`, `~`, `..`, URLs other than
`file://$ROOT/...`) and, without `care: yes`, tokens that look like a host. But a tool can
still open an absolute path it builds itself, a script in the fixture can run any program, and on
macOS a process that leaves its session (`setsid`) can outlive the run. The never-run list names
known hazards; it is not a sandbox. So choose commands that cannot write outside their folder or
reach the network, even after a slip. `care: yes` holds a case back until someone agrees; it
does not make the case safe. `docs/safety.md` lists every guard.

Results are written with the run's folder shown as `$ROOT` and the home folder as `~`, and
`report` refuses, with `E-RESULT-PRIVATE` and exit 3, a folder that still holds a home or temp
folder path. Still read a results folder before you commit it or paste it anywhere.

`slipcatch table` builds the repository's public table from committed results; you do not need
it to test your own tool.

## What to copy

| To | Copy |
| --- | --- |
| Write a case, look up a key, keep a case safe | `references/writing-cases.md` |
| See a whole run and what it found | `references/worked-example-jq.md` |
| Cases for a subcommand, an input file and a `--` | `cases/git.cases`, `cases/jq.cases` |
| The case format, the scores and the guards in full | `docs/cases.md`, `docs/scores.md`, `docs/safety.md` |
| Turn a bad message into a hint row for [throwline](https://github.com/ravistakumar/throwline), which prints tested hints for failed commands | `rows.draft` in the results folder: drafts whose `cause` and `write` a person fills in |
