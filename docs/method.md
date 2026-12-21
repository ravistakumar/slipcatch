# Method: what slipcatch measures, and how

slipcatch asks one question of a tool: when its input has a small mistake in it, does the message
that comes back tell a coding agent what went wrong, where, and what to write instead? An agent
reads the first part of a message, acts on it, and tries again. A message that names the bad
token, points at the right line and offers a fix that works saves a retry. A message that prints a
page of usage, points two lines late, or exits 0 costs one.

This page says what is measured, how a run goes, how the figures are made, and where the method
stops. [scores.md](scores.md) defines each score; [cases.md](cases.md) the input;
[safety.md](safety.md) the guards.

## What is new here, and what is not

Not new: the advice that a message should say what, where and what to do; probing a tool with bad
input (fuzzers, conformance kits, MCP linters); snapshot tests that pin a tool's own messages.

What slipcatch adds, as far as we found when we started:

1. **One slip at a known place** in a known-good command or file, for any tool, without a
   description of the tool's options.
2. **The distance** from the place a tool reports to the place the slip was planted.
3. **The fix round trip**: apply the tool's own suggestion, run again, and see whether it passes.
4. **Quoted input checked byte for byte** against the input.
5. **Accepted slips** as a finding: a slip the tool runs without complaint.
6. **The first 200 bytes** scored apart from the whole message.
7. **Mechanical and rule-judged scores kept apart**, with the raw runs stored so anyone can rescore
   them (all but S5 without running anything).

## A run, step by step

1. **Read and check the cases.** `run` refuses case files with any lint problem before it runs
   anything. Lint is not a review: a case file is code, its author is trusted, and you should read
   it before you run it ([safety.md](safety.md#the-trust-model)).
2. **List the slips.** For each case, enumerate every slip its keys allow, in a fixed order, and
   keep at most `--max` (default 20) by a seeded rank ([cases.md](cases.md#ids-places-and-sampling)).
   The seed and the fingerprint of the list are stored with every record, so a run can be
   repeated.
3. **Set up.** Find the case's programs on `PATH` once, hash the binary, and run the version
   command. Their path, hash and version output are stored.
4. **The control.** Run the case unchanged. It must give the case's expected exit status and, by
   default, nothing on stderr; its two runs must agree in byte count and stay under the capture
   cap. If not, no slip of the case runs, and each is "could not tell". Noise from the environment
   (a shim that complains about a cache, a warning about a language version) would otherwise push
   the tool's real message out of the head and be scored as the tool's fault.
5. **Each slip, twice.** Once with stdout and stderr on separate pipes (for the stream score), once
   with both on one pipe: the **agent view**, what a harness that merges the streams shows an
   agent. If the two runs differ in byte count, the slip is marked nondeterministic.
6. **The head.** The first 200 bytes of the agent view, after removing ANSI escapes and replacing
   the run's root folder with `$ROOT`. Nothing else is removed. 200 is a named constant
   (`HeadBytes`).
7. **Score.** Each slip gets S1 to S8 and J1 ([scores.md](scores.md)). Rule data (place patterns,
   suggestion grammar, lexicons) is embedded in the binary with a version, and every score records
   the version it used.
8. **Report.** Per tool: the headline shares with 95% Wilson intervals, J1 beside them, the worst
   messages, the accepted slips, and draft rows in throwline's format for a person to finish.

Every run is stored as one JSON line in `runs.jsonl`: the case, the slip, the argv, both captures,
exit status, signal, time-out, cut flags, durations, the environment and its hash, the tool's path,
version output and SHA-256, and the sandbox used. The control record also holds the case text and
every fixture file, so a results folder publishes them. Captures are stored as JSON strings when
they are UTF-8, and as base64 otherwise, so no byte is lost.

`slipcatch score DIR` recomputes S1 to S4, S6 to S8 and J1 from these lines and runs nothing, so a
new version of a rule can rescore old runs. S5 is the exception: a fix the message proposed is
judged only by running it. Plain `score DIR` leaves such a fix "could not tell" ("not rerun") and
says how many on its last line; a message that proposes nothing stays a fail ("none").
`score DIR --rerun CASES...` judges them again, but only for cases found byte for byte in the case
files you name, with the fixture from your case folder and the tool binary the run recorded. It
builds each slip again from those case files, runs it again, and builds the fixes only from that
fresh message; a stored slip that differs from the rebuilt one, or a fresh message that differs
from the stored one, stays "could not tell" ([safety.md](safety.md), guard 15). Nothing in a
results folder is ever run.

## The headline

One number per tool would hide too much, so the headline is four mechanical shares, each over the
slips that could be scored:

- **refused** (S1): the slipped run's exit status differs from the control's, or it is the same
  but the slip wrote an error to stderr where the control wrote nothing, and its stdout differs
  from the control's;
- **on stderr** (S2): the error went to stderr, not stdout;
- **named or placed near the slip** (S3 or S4): for an argument slip, the first 200 bytes name the
  slipped token (S3); for a file slip, they give a place within 1 line of the planted line (S4). A
  file slip whose reported place is further away is not counted as placed; it is counted apart
  as **placed far**, beside the share;
- **fix passes** (S5): the tool's own suggestion, applied, gives the control's result.

Each share has one fixed rule for its n, the same in every results folder, and a slip that could
not tell is in no n: refused is over the slips that ran and could tell; on stderr over the refused
slips; named or placed over the refused slips that can be named or placed (every file slip, and
argument slips with a word to name); fix passes over the refused slips whose fix was judged.
`compare` prints these bases, and says when an n changed between two folders.

Each share is shown as a count over n with a 95% Wilson score interval. The Wilson interval is used
because n per tool is small (often 20 to 60 slips) and shares near 0 or 1 are common; the plain
normal interval goes below 0 or above 1 there.

J1, the rule-judged score, sits beside the headline, never inside it, with its rule version and
the words "not yet checked against human labels". Its label is "rule v1, any distance": J1's
"places the slip" part counts a place in the head at any distance, not only near the slip as the
headline does.

## Could not tell

A slip is "could not tell" (`?`), never a pass or a fail, when slipcatch cannot trust the run. A
slip that did not run at all carries a stable reason code: the program is missing
(`E-RUN-NOT-FOUND`), the control failed (`E-RUN-CONTROL`), a guard refused the slip
(`E-RUN-PROTECTED`, `E-RUN-NEVER-RUN`), the case is `care` without `--allow-care` (`E-RUN-CARE`)
or needs a network namespace the kernel refused (`E-RUN-NETNS`), or the root or the run's limits
could not be set up (`E-RUN-SETUP`), or the run's root folder held more than 64 MiB after the run
(`E-RUN-LIMIT`).
`run` exits 3 when any slip did not run, and its last line counts them. A slip that ran but timed
out or was killed is `?` for each score that needs its exit status. A tool with many `?` is a tool
whose cases need work, not a tool that scored badly.

## J1 has not been checked against people

J1 asks whether the head says what kind of error it is (K), where it is (W), and what to write (T).
It is judged by fixed rules over words: a lexicon of error words and a grammar of suggestions.
Rules over words can be wrong about meaning. A message can use an error word for something else,
or suggest something the grammar does not recognise. The demo shows a real case: greet 1.1's
`greet: missing value for --name; write it right after the option, as in: --name Ada` gives a
fix that works, and j1 v1 judges that it does not say what to write
([scores.md](scores.md#j1-head-says-what-to-write)).

**Status: J1 is not yet checked against human labels.** No labelled sample exists yet. Until one
does, every J1 figure carries those words, and J1 is never part of the headline.

How a labelled sample would be run:

1. Draw a stratified sample of about 200 heads across the tools in the table, spread over slip
   kinds and over J1's own pass and fail.
2. Two people label each head for K, W and T, on their own, without seeing J1's answer or each
   other's labels. The labelling guide gives the same definitions as [scores.md](scores.md#j1-head-says-what-to-write).
3. Publish the labels, Cohen's kappa between the two people for each part, and J1's precision and
   recall for each part against the labels where the two people agree.
4. Per tool, show J1 beside the rule's measured error on that tool's labelled heads. A tool with
   fewer than 10 labelled heads gets "rule not checked on this tool".
5. List borderline heads (an error word only after the first line, a suggestion that matches the
   grammar but not the original token) in the report; never fold them silently into pass or fail.

This needs two people, and is planned before the table is presented as more than a first look.

## Limits

- **The premise is plausible, not measured.** Giving models a compiler's feedback raises how
  often their code compiles (one study: 16 models, 699 C tasks), but that study does not separate
  the wording of the messages from having feedback at all. We found no controlled study that
  changes only the wording and measures agents. slipcatch measures the messages, not the agents.
  It runs no model.
- **Planted slips are not real mistakes.** They are small, generic and one at a time. Real
  mistakes come in clusters and in kinds no generic slip makes. A tool that scores well here can
  still mislead an agent on its real failures.
- **The cases decide what is measured.** A tool is scored on the commands and files its cases
  use, with the options they declare. Another invocation of the same tool can score differently.
  The pages name the cases.
- **Versions and systems differ.** Each figure is for one tool version on one system, both
  recorded. jq on macOS is not jq on Linux.
- **The head is a model of what an agent reads.** 200 bytes is a choice; agents differ. The whole
  agent view is stored, so other cut-offs can be computed.
- **S4 and S5 depend on pattern lists.** A tool that reports a place or a fix in a form the lists do
  not know scores as if it gave none. The lists are versioned; a missed form is a bug to report.
- **Not in v0.1:** running the commands a message tells the reader to run (S6 part a), running the
  control under smaller limits (a limit ladder), MCP servers, structured diagnostics (SARIF, rustc
  JSON), a model judge.

## Where the figures come from

The table ([table.md](table.md), [table.json](table.json)) and the tool pages
([tools/](tools/)) are written by `slipcatch table` (`make table`) from the run folders committed
under `results/<os>/`. They are never edited by hand; `make table-check` exits 3 when they are
stale.

**`results/darwin/`** was made on 2026-12-19 (the `date` in its `scorecard.json`) with
`slipcatch run` on the 17 case files in `cases/` that have no `care: yes` case, with the default
seed 1 and max 20: 29 cases, 495 slips on 17 tools. It ran on macOS on arm64, outside any sandbox,
with the tools that ship with macOS in `/usr/bin` and `/bin`, Go 1.27.0 from Homebrew and Node
22.22.3 from the home folder (each tool's path, version and SHA-256 are in `runs.jsonl`). The slip list
fingerprint is `sha256:92cd472a0fd0586fd4f534398b6c679b80d96147b4d41cbd3b6cb6ddd9db0a9e`.
Result, after `score results/darwin --rerun cases`: 391 refused, 323 named or placed near the
slip, 34 placed far, 25 fixes pass, 0 could not tell, 104 accepted.

**Linux results** come from CI. CI runs the same case files on Linux and macOS runners, through
the repository's own Action, and uploads each fresh results folder as an artifact laid out like
`results/<os>/`; a Linux folder is committed from such an artifact. Tool versions on the runners
change, so CI shows the comparison with the committed folder and never enforces it.

**Care cases** (npm, docker, gh) are never run by CI and are not in the committed table. They need
`--allow-care`, and a person decides that ([safety.md](safety.md)).

Anyone can run `slipcatch score` on a copy of a committed folder and get the same S1 to S4, S6 to
S8 and J1, with nothing run. On a copy of `results/darwin/` the last line reads:

```text
slipcatch: 495 slips on 17 tools, 391 refused, 323 placed near the slip, 0 fixes pass, 0 could not tell; 75 fixes not judged: not rerun (score DIR --rerun CASES reruns them)
```

The 75 are the refused slips whose message proposed a fix; the other 316 refused slips proposed
none. `score DIR --rerun cases/` judges those 75 again, which needs the same tools, of the same build,
as the run recorded. Score only a copy: `score` rewrites the folder's `scores.jsonl`.
