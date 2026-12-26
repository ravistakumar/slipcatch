# slipcatch

[![CI](https://github.com/ravistakumar/slipcatch/actions/workflows/ci.yml/badge.svg)](https://github.com/ravistakumar/slipcatch/actions/workflows/ci.yml)
[![License: Apache-2.0](https://img.shields.io/badge/license-Apache--2.0-blue.svg)](LICENSE)
[![Go](https://img.shields.io/badge/go-1.25%2B-00ADD8.svg)](go.mod)
![Dependencies: none](https://img.shields.io/badge/dependencies-none-brightgreen.svg)

**slipcatch plants one small slip at a time in a command-line tool's input, runs the tool, and scores the error message for coding agents. It is for people who maintain a CLI, compiler, linter or SDK, and for skill authors.**

![slipcatch scores a made-up tool's error messages, then a fixed copy, then compares the two runs](docs/demo.gif)

Try it on jq from a clone (it needs Go 1.25 or later, make and jq):

```sh
git clone https://github.com/ravistakumar/slipcatch && cd slipcatch && make build && bin/slipcatch run cases/jq.cases --out out/jq
```

On macOS with jq 1.7.1, the run step prints:

```text
slipcatch: no network sandbox on darwin: tools run with this machine's network; the offline variables are the only guard
case jq-args: control passed; 17 of 17 slips ran, 14 refused
case jq-json: control passed; 20 of 20 slips ran, 20 refused
case jq-from-file: control passed; 20 of 20 slips ran, 18 refused
case jq-arg: control passed; 16 of 16 slips ran, 15 refused
slipcatch: 73 slips on 1 tool, 67 refused, 57 placed near the slip, 0 fixes pass, 0 could not tell
```

Then `bin/slipcatch report out/jq` writes the scorecard, the worst messages and draft rows into
`out/jq`. To put the program on your PATH, or to give a coding agent (Claude Code, Codex, Copilot
CLI and others) the skill that teaches the loop, see [Install](#install).

Three rows of the table, from the committed run on macOS (495 slips over 17 tools, 2026-12-19):

| Tool | System | Slips | ? | S1 Refused | S2 Error on stderr | S3/S4 Named or placed near the slip | S5 Fix passes | J1 Says what to write (rule) | Accepted |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| [clang](docs/tools/clang.md#macos) | macOS | 20 | 0 | 17/20, 85.0% (64.0–94.8) | 17/17, 100.0% (81.6–100.0) | 17/17, 100.0% (81.6–100.0) | 3/17, 17.6% (6.2–41.0) | 10/17, 58.8% (36.0–78.4) | 3 |
| [jq](docs/tools/jq.md#macos) | macOS | 73 | 0 | 67/73, 91.8% (83.2–96.2) | 67/67, 100.0% (94.6–100.0) | 57/67, 85.1% (74.7–91.7) | 0/67, 0.0% (0.0–5.4) | 3/67, 4.5% (1.5–12.4) | 6 |
| [awk](docs/tools/awk.md#macos) | macOS | 20 | 0 | 16/20, 80.0% (58.4–91.9) | 16/16, 100.0% (80.6–100.0) | 2/15, 13.3% (3.7–37.9) | 0/16, 0.0% (0.0–19.4) | 0/16, 0.0% (0.0–19.4) | 4 |

Each share is k/n, the percent and a 95% Wilson interval. The other 14 tools (bash, curl, dash,
git, go, gofmt, make, node, openssl, perl, python3, ruby, sqlite3, tar) are in
[docs/table.md](docs/table.md), with one page per tool in [docs/tools/](docs/tools/).

> Status: v0.1, not released. The engine, the scores and the cases work and are tested on
> macOS and, in CI, on Ubuntu 24.04 and 26.04, with the Linux network sandbox
> ([first green run](https://github.com/ravistakumar/slipcatch/actions/runs/50915918552), 2026-12-21). The committed table is macOS only. J1, the one rule-judged score, is not yet
> checked against human labels. The GitHub Action has run in this repository's own CI, not yet from another
> repository. Of the install lines below only `go install` has been run, and the skill's trigger evals have not been run in an agent.
>
> **Trust model.** A case file is code: whoever wrote it decides what runs, so read a case before
> you run it. The never-run list is a denylist of known hazards, not a sandbox. A results folder is
> data: `score` runs nothing from it unless you name your own case files with `--rerun CASES...`.

## Install

### The program

slipcatch runs on macOS and Linux, and needs Go 1.25 or later to build. Nothing is released yet,
so this builds the newest commit on `main`:

```sh
go install github.com/ravistakumar/slipcatch/cmd/slipcatch@latest
slipcatch version
```

It goes into `$(go env GOPATH)/bin`, or `$GOBIN` when that is set; that folder must be on your
PATH. Before the first release it prints a pseudo-version such as
`slipcatch 0.0.0-<date>-<commit>`. From a clone, `make build` writes `bin/slipcatch` instead.
Release archives with `SHA256SUMS` will come with the first release
([docs/releasing.md](docs/releasing.md)).

### The skill

The Agent Skill [test-cli-error-messages](skills/test-cli-error-messages/SKILL.md) teaches a coding
agent the loop: write cases, run them, read the worst messages, change them, compare. It needs the
program on PATH.

| Way | Command |
| --- | --- |
| [skills CLI](https://skills.sh/) (Node.js) | `npx skills add ravistakumar/slipcatch` |
| GitHub CLI (`gh skill` is in preview) | `gh skill install ravistakumar/slipcatch test-cli-error-messages` |
| Claude Code plugin | `/plugin install ravistakumar/slipcatch` |
| By hand, from a clone | `mkdir -p ~/.agents/skills && cp -R skills/test-cli-error-messages ~/.agents/skills/` (`~/.claude/skills/` for Claude Code) |

Use one way only, or the skill is loaded twice. The `go install` line above was run on
2026-12-25. None of the lines in this table has been run against this repository yet: each is the
form its tool documents.

## What the first table found

Each line comes from `results/darwin`, the committed run on macOS. "Accepted" means the slipped
run exited as the clean run did, and did not both write an error to stderr and change stdout.

- **BWK awk** (`awk version 20200816`) reports most file slips 4 lines early: a dropped `]` on
  line 12 of `report.awk` gives `syntax error at source line 8`. 11 of its 15 refused slips that
  can be named or placed are placed far, 10 of them exactly 4 lines early (2/15 near).
- **LibreSSL 3.3.6 `openssl`** exits 0 on an unknown command: `openssl gdst -sha256 release.txt`
  prints `openssl:Error: 'gdst' is an invalid command.` and a list of commands, then exits 0, as
  the clean run does. 9 of its 12 slips exit 0. slipcatch counts 8 of them as refused only because
  they write an error to stderr, where the clean run writes nothing, and change stdout; 1 is accepted.
- **`bash -n`** (GNU bash 3.2.57) accepts 14 of 20 file slips, and **curl 8.7.1's `--config`
  reader** accepts 14 of 19. A few of those land in comments (2 for bash, 3 for curl); most turn
  the file into other valid input.
- **`git apply --stat`** (git 2.54.0, Apple Git-157) accepts 7 of 10 swapped-token slips in a
  patch. The 5 in the `diff --git` and `index` header lines print the clean patch's output byte
  for byte.
- **jq 1.7.1** names or places the slip near it in 57/67 refused slips, but no fix it suggests
  passes (0/67): 64 messages suggest none, and the 3 that do (`expecting '}'`, `expecting ';' or
  ')'`) fail when slipcatch applies them and runs jq again.

## Demo

`make demo` scores greet, a made-up tool whose every mistake prints `Error: invalid input`, then
greet 1.1, whose messages name the word and say what to write, then compares the two runs. It runs
in a temporary folder in a few seconds, with no network. The steps are explained in
[examples/demo](examples/demo/README.md), the full output is in
[transcript.txt](examples/demo/transcript.txt), and `make demo-check` (run in CI) fails when the
output changes.

## Why

A coding agent reads the start of an error message, acts on it, and tries again. A message that
names the bad token, points at the right line and offers a fix that works saves a retry. A message
that prints a page of usage, points two lines late, or exits 0 costs one, or sends the agent the
wrong way.

You can read your tool's messages and guess. slipcatch measures them instead, the same way for
every tool, and keeps the runs so anyone can check the figures. Run it before and after you change
your messages, and `slipcatch compare` says whether they got better.

## What a slip is

A slip is one small, realistic mistake in a command that works. A case names the command and, if
it reads a file, the file. slipcatch makes ten kinds of slip:

- **in the arguments:** a swapped pair of letters in a long option (`--sort-keys` to
  `--osrt-keys`) or in the subcommand, a dropped option value, a dropped operand, two arguments
  swapped;
- **in an input file:** a dropped `)`, `]` or `}`, a dropped `(`, `[` or `{`, a dropped `,` or
  `;`, a dropped quote, two words swapped.

It never cuts an option short (git and Python's argparse take `--forc` as `--force`), never touches
`--dry-run`, `-n`, `--` and other protected tokens, and checks every slipped command again against
the never-run list. Each slip is listed, with its place, before anything runs:

```console
$ bin/slipcatch slips cases/jq.cases
jq-args	flag-typo@1:2	argv[1]	"--sort-keys" -> "--osrt-keys"
...
slipcatch: 73 slips in 4 cases (seed 1, max 20), fingerprint sha256:916c2397d995f0069b2b7897e63ff7f2d79d7be0bc97f4a34f71ffdd2b33ede6
```

and what jq said back, in a real run on macOS:

```text
jq: Unknown option --osrt-keys
Use jq --help for help with command-line options,
or see the jq manpage, or online docs  at https://jqlang.github.io/jq
```

It refused the slip, on stderr, and named the bad option in the first line. It did not say
`--sort-keys`. That is what the scores below pick apart.

## The scores, in plain words

Each slip runs twice, once with stdout and stderr apart and once together, as an agent sees them.
The **head** is the first 200 bytes of the combined output.

**Mechanical scores** are fixed procedures over bytes, exit statuses and patterns. Anyone can
recompute S1 to S4 and S6 to S8 from the stored runs without running anything. S5 needs the tool:
`score DIR --rerun CASES` builds each slip again from your own case files, runs it again with the
same tool binary, and tests only the fixes in that fresh message.

| | Score | Asks |
| --- | --- | --- |
| S1 | Refused | Did the exit status differ from the clean run's? At the same status, a slip that writes an error to stderr where the clean run wrote nothing, and changes stdout, also counts as refused. A slip that runs as if nothing were wrong is an **accepted slip**, a finding of its own |
| S2 | Error on stderr | Did the error go to stderr and leave stdout alone? |
| S3 | Names the slip | Does the head name the bad token, or the file? |
| S4 | Place distance | How far is the line and column the tool reports from where the slip was planted? |
| S5 | Fix round trip | Does the tool suggest a fix, and does the fix work when slipcatch applies it and runs again? |
| S6 | Quoted input | When the message quotes a line of the input, is it the input byte for byte? |
| S7 | Last line agrees | Does the last line agree with the exit status (no "done" after a failure)? |
| S8 | Noise first | How many bytes come before the message itself? |

**One judged score**, kept apart:

| | Score | Asks |
| --- | --- | --- |
| J1 | Says what to write | Does the head name the error, its place and the text to put there? Judged by fixed word lists and patterns, with a version. **Not yet checked against human labels**, and never part of the headline |

J1 can be wrong. In the demo, greet 1.1 answers a swapped pair with
`greet: missing value for --name; write it right after the option, as in: --name Ada`, a fix that
works, and J1 v1 still judges that it "does not say what to write", because for a swap it looks for
the two words in their first order (`Ada --lang`).

The **headline** per tool is four mechanical shares with 95% intervals: refused, on stderr, named
or placed near the slip, and fix passes. "Near" means the head names the bad token (an argument
slip) or gives a place within 1 line of the planted one (a file slip); a place further away is
counted apart as **placed far**. Refused means the exit status differs from the clean run's, or
it is the same but the slip wrote an error to stderr where the clean run wrote nothing and changed
stdout. J1 sits beside the headline as "rule v1, any distance": its "places the slip" part counts a place in
the head at any distance.
[docs/scores.md](docs/scores.md) defines each score with a real example;
[docs/method.md](docs/method.md) says how runs are made and where the method stops.

## Commands

```sh
slipcatch doctor [CASES]                  # this machine: programs found, versions, network sandbox
slipcatch lint CASES                      # check case files
slipcatch slips CASES [--max N] [--seed N]   # list the slips a run would make; runs nothing
slipcatch run CASES --out DIR [--max N] [--seed N] [--allow-care]   # controls, then slips; scores them
slipcatch score DIR [--rerun CASES...] [--allow-care]   # recompute the scores from DIR/runs.jsonl
slipcatch report DIR [--out DIR]          # scorecard, worst messages, draft throwline rows
slipcatch compare DIR_A DIR_B [--fail-on PCT]   # before and after
slipcatch table RESULTS... --out DIR [--check]   # the table pages from results folders
slipcatch version
```

`score DIR` runs nothing. A fix the tool suggested is left "could not tell" ("not rerun"), and the
last line says how many: `; 3 fixes not judged: not rerun (score DIR --rerun CASES reruns them)`.
`score DIR --rerun CASES...` judges them again, only for cases whose text in the case files you
name is byte for byte the case that ran, with the fixture from your case folder, and only when the
tool's binary has the SHA-256 the run recorded. It builds each slip again from your case files,
runs it through every guard, and builds the fixes only from that fresh message. A stored slip that
differs from the one your case files make, or a fresh message that differs from the stored one,
stays "could not tell". Nothing in a results folder is ever run. (`--no-rerun` is still accepted and changes nothing.)

`table` writes `docs/table.md`, `docs/table.json` and `docs/tools/*.md` from the folders under
`results/`; with `--check` it writes nothing and exits 3 if those pages are stale.

Exit status: 0 done; 1 a threshold failed (only `compare --fail-on`); 2 called wrongly; 3 could not
tell (a case or guard problem, a slip that could not tell, a `run` where every case is skipped by
`os:`, a results folder that holds a private path, or a bad `scores.jsonl` line, E-RESULT-READ). The last line of every command agrees with its exit status. The last line of `run` and
`score` reads `slipcatch: N slips on T tools, R refused, P placed near the slip, F fixes pass, Q could not
tell`, followed by `; K fixes not judged: not rerun (...)` when some were not rerun. `compare
--fail-on` exits 1 when a share drops more than PCT or a tool is in one folder only, and 3 when it
had no share to compare.

A run folder holds `runs.jsonl` (every run, with both captures, the environment, the tool's path,
version and SHA-256, and in the control record the case text and every fixture file),
`scores.jsonl`, `scorecard.json`, `scorecard.md`, `worst.md` (the worst messages and the accepted
slips) and `rows.draft`: rows in
[throwline](https://github.com/ravistakumar/throwline)'s format, with the failing and working
commands filled in and the cause and the fix left for a person.

slipcatch is one Go binary, standard library only. It has no network code of its own and no
telemetry. The code is a pipeline: read the cases, list the slips, run them, score, report.
[docs/method.md](docs/method.md#a-run-step-by-step) follows one run through it, and
[CONTRIBUTING.md](CONTRIBUTING.md#finding-your-way-around) maps the folders.

## Safety

slipcatch runs your tools with input that is wrong on purpose. **A case file is code, and its
author is trusted**: a case that runs `sh -c`, a git alias or awk's `system()` can do what those
can do. Read a case before you run it. Around that, slipcatch keeps known hazards out:

- a denylist of known hazards, the never-run list (`rm`, `sudo`, `brew`, `ssh`, `wget`, `npx`,
  `pip3` and others; `push`, `install`, `publish` and npm's install aliases), checked against
  argv and against every file name on the way from a program's name to its real file;
- argv[0] is the case's tool, and no wrapper program (`env`, `xargs`, `time`, `timeout`, `nohup`
  and others) appears anywhere in argv;
- no argv token that reaches outside the run: no absolute path (`/dev/null` included, and after a
  short option or after `=`, `@`, `:` or `,`), no `~`, no `..`, no URL except `file://$ROOT/...`;
- no network-looking token (`user@host:path`, `host.tld:path`, an IP address, `localhost`, a host
  name, `--url`, `--proxy`) unless the case says `care: yes`;
- no fixture file named `.git`, `.npmrc`, `.env` and the like, in any letter case, and no fixture
  folder that holds both `HEAD` and `config`; git reads no bare repository;
- a fresh folder per run, with an empty `HOME`, a fixed environment that inherits nothing and
  turns off telemetry and update checks, stdin from `/dev/null`, 20 seconds, capped output and
  64 MiB for the whole folder (checked after the run);
- a control run first: if the unchanged case does not give what it should, none of its slips run;
- tools with network, daemon or account hazards (docker, podman, npm, npx, yarn, pnpm, gh) must say
  `care: yes` and run only with `--allow-care`. CI never runs them, and they are not in the
  committed table;
- on Linux, each run in a network namespace with no network, when the kernel allows it
  (`slipcatch doctor` says whether it does).

**A results folder is data.** `score`, `report`, `compare` and `table` run nothing from it;
`score --rerun CASES...` reruns only slips it builds again from the case files you name.

**On macOS there is no sandbox**: no network sandbox, and tools run with your file permissions. A
child process that calls `setsid` outlives the run. [docs/safety.md](docs/safety.md) lists every
guard, its test, and what is not protected.

## Add a case

A case is a few lines in `cases/<tool>.cases`:

```text
== jq-json
tool: jq
argv: ["jq", ".items[0].name", "data.json"]
files: jq-data
slip-file: data.json
slips: drop-close drop-open drop-separator drop-quote swap-tokens
version: ["jq", "--version"]
```

1. Pick a command that only reads, or writes only inside its working folder, and run it by hand.
2. Write the case; put its input files in `cases/files/<name>/`. [docs/cases.md](docs/cases.md)
   has every key and the rules for a safe case.
3. `bin/slipcatch lint cases/<tool>.cases`, then `bin/slipcatch slips cases/<tool>.cases`, and
   read every slip.
4. `bin/slipcatch run cases/<tool>.cases --out out/<tool>`. The control must pass.
5. `make check` (it includes `table-check`), and `make links` if you changed any Markdown.

[CONTRIBUTING.md](CONTRIBUTING.md) has the whole loop.

## For your own tool

Write cases for your tool in a folder of your own, run them, read `worst.md`, change the messages,
run again and `compare`. The [test-cli-error-messages](skills/test-cli-error-messages/SKILL.md)
skill walks a coding agent through that loop.

[action.yml](action.yml) runs your cases in GitHub Actions and writes the scorecard to the job
summary. This repository's CI runs it on Linux and macOS as `uses: ./`; it has not been used from
another repository yet. In your tool's
repository, with its cases in `cases/`:

```yaml
name: Error messages
on: [pull_request]
permissions:
  contents: read
jobs:
  slipcatch:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v7
      # Build your tool and put its folder on PATH; this line is an example.
      - run: make build && echo "$PWD/bin" >>"$GITHUB_PATH"
      # Lets slipcatch cut the network off from each run (docs/safety.md, guard 14).
      - run: sudo sysctl -w kernel.apparmor_restrict_unprivileged_userns=0
      # No release yet: put a full commit SHA in place of main, so that the code cannot change.
      - uses: ravistakumar/slipcatch@main
        with:
          cases: cases
          # Once you have committed the results folder of an earlier run on the same system:
          # baseline: slipcatch-baseline
          # fail-on: '5'
```

With `baseline` and `fail-on: '5'` the job fails (exit 1) when a headline share drops by more than
5 points, or a tool is in one of the two folders only. It also fails (exit 3) when a slip could not
tell, for example because a control failed, or because a case says `care: yes` and `allow-care` is
not `'true'`. The step's outputs are `results`, `run-status`, `compare-status` and `last-line`.

## Documentation

- [docs/method.md](docs/method.md): what is measured, how, and the limits
- [docs/scores.md](docs/scores.md): each score, with a real example
- [docs/cases.md](docs/cases.md): the case format and how to write a safe case
- [docs/safety.md](docs/safety.md): every guard, its test, and what is not protected
- [docs/table.md](docs/table.md): the table; one page per tool in [docs/tools/](docs/tools/);
  generated by `make table` from `results/`, never edited by hand
- [docs/releasing.md](docs/releasing.md): how a release is made

## Contributing

Contributions are welcome, from people and from people working with coding agents. Start with
[CONTRIBUTING.md](CONTRIBUTING.md); agents should also read [AGENTS.md](AGENTS.md). Please follow
the [code of conduct](CODE_OF_CONDUCT.md), and report security problems privately as
[SECURITY.md](SECURITY.md) describes. Changes are listed in [CHANGELOG.md](CHANGELOG.md).

## License

Apache-2.0. See [LICENSE](LICENSE) and [NOTICE](NOTICE).
