# Contributing to slipcatch

Thank you for helping. This guide is for people and for coding agents alike; agents should also
read [AGENTS.md](AGENTS.md), which holds the rules in short form. Everyone taking part follows the
[code of conduct](CODE_OF_CONDUCT.md). Security problems go through private reporting, not
issues: see [SECURITY.md](SECURITY.md).

The most useful contributions are a case for a tool the table lacks, a report of a score that
looks wrong, and a place or suggestion form the patterns miss.

## Getting set up

You need Go 1.25 or later, on macOS or Linux. There are no modules to download and no services to
start.

```sh
git clone https://github.com/ravistakumar/slipcatch
cd slipcatch
make check
```

`make check` checks formatting, vets the code, runs the tests, builds `bin/slipcatch`, lints
every case in `cases/` and checks that the table pages match `results/`. It does not run the
cases; that takes the tools themselves and a few
minutes. To run the cases of one tool:

```sh
bin/slipcatch doctor cases/jq.cases
bin/slipcatch run cases/jq.cases --out out/jq
```

Other targets: `make links` checks every link in the Markdown files (it must report 0 broken),
`make e2e` runs the program end to end on the jq cases, `make table` writes the table pages from
`results/` and `make table-check` says whether they are stale, `make dist` builds release archives,
`make vulncheck` runs govulncheck (it downloads it, so it needs the network), `make demo` runs the
demo in `examples/demo/`, and `make demo-check` fails when the demo's output differs from its
transcript (CI runs it on macOS and Linux).

A case file is code, and slipcatch trusts its author: read a case, and its fixture, before you run
it, especially one from someone else's pull request. A results folder is data, and `score` runs
nothing from it. With `--rerun CASES...` it builds the slips again from the case files you name
and runs those, never what the folder stores.

The table pages (`docs/table.md`, `docs/table.json`, `docs/tools/`) are generated; never edit them
by hand. `results/darwin/` was made by a maintainer on macOS; Linux results come from CI. A pull
request does not need to change `results/`: CI runs your case on its own runners and uploads the
results, and a maintainer updates the committed folders.

`out/` is ignored by git. `run` refuses a folder that already holds a run, so pick a new one each
time.

On Linux, `doctor` says whether the kernel allows the network namespace slipcatch puts each run
in. On macOS there is none; read [docs/safety.md](docs/safety.md) before you run a case you did
not write.

## Finding your way around

| Path | What it is |
| --- | --- |
| `cases/*.cases` | the cases of the table ([docs/cases.md](docs/cases.md)) |
| `cases/files/` | their fixtures, copied into each run's working folder |
| `cmd/slipcatch` | the program's entry point |
| `internal/cases` | parsing and linting case files; the never-run list and the protected tokens |
| `internal/slip` | the slip kinds, sampling, fingerprints, and `Verify` |
| `internal/runner` | the safe runner and its guards |
| `internal/score` | the scores and their rule files in `internal/score/rules/` |
| `internal/report` | scorecard, worst messages, draft rows, compare |
| `internal/table` | the table and the per-tool pages |
| `internal/cli` | the commands, their flags and exit statuses |
| `results/<os>/` | committed run folders the table is made from; never edit them by hand |
| `testdata/must-fail/` | cases that every guard must refuse |
| `skills/` | the Agent Skill |

## Adding a case

1. **Find a command worth a case.** It should be a common, known-good use of the tool that only
   reads, or writes only inside its working folder, with no network. Run it by hand first.
2. **Write the case** in `cases/<tool>.cases` (a new file for a new tool) and its input files in
   `cases/files/<name>/`. Keep fixtures small and real: 5 to 30 lines with real structure.
   [docs/cases.md](docs/cases.md) has every key.
3. **Declare what the tool takes.** Read the tool's `--help` or manual for `takes-value`,
   `subcommand` and `may-try`. A guess makes slips land on the wrong word.
4. **Lint and list:** `bin/slipcatch lint cases/<tool>.cases`, then
   `bin/slipcatch slips cases/<tool>.cases`. Read every slip and ask what the tool would do with
   it. If one could write outside the working folder, delete something or reach the network,
   `protect` the token or narrow `slips`.
5. **Run it:** `bin/slipcatch run cases/<tool>.cases --out out/<tool>`. The control must pass.
   If it does not, find out why. Do not loosen the case to get a pass.
6. **Check:** `make check`, and `make links` if you changed any Markdown.

In the pull request, say which system and which version of the tool you ran it with. A case for
`os: any` that you could run on one system only is fine: CI runs it on the other.

A tool with network, daemon or account hazards gets `care: yes` and needs a reviewer's close
look: say in the pull request what each slip could reach. Lint requires it for docker, podman, npm,
npx, yarn, pnpm and gh. CI never runs care cases, and they are not in the committed table. A docker
or gh case that needs an environment variable to stay local gets an `env` line; only a few names
are allowed ([docs/cases.md](docs/cases.md#the-env-key)). `argv[0]` must be the case's tool, and
arguments may not name a wrapper program (`env`, `time` and others), absolute paths, `~`, `..`,
URLs or, without `care: yes`, network addresses (`file.txt:3` counts as one). Fixtures may not hold
`.git`, `.npmrc` and similar files in any letter case, or a folder with both `HEAD` and `config`
([docs/cases.md](docs/cases.md#argv-tokens)).

## Reporting a bad score

Use the "Bad score" issue form. Include the case and slip ID, the head or the whole message from
`runs.jsonl`, the score you got, the score you expected and why, your system and the tool's
version. A score that is wrong because a pattern misses a form (a place written in a way
`places.txt` does not know, a suggestion `suggestions.txt` does not know) is fixed by adding the
form, with a new version of the rule file.

## Changing the program

1. For anything larger than a small fix, open an issue first and describe the problem. slipcatch
   is small on purpose; agreeing on the approach first saves work.
2. Write the test first and watch it fail. Tests for scores use real messages copied from runs.
3. Keep the promises: nothing from a results folder ever runs; the never-run list, the argv rules
   and the protected tokens hold; never the real `HOME`; a failed control gives "could not tell",
   never a score; mechanical and judged scores stay apart; every figure but S5 can be recomputed
   with `slipcatch score` and nothing run; exit statuses 0, 1, 2 and 3 with a
   last line that agrees; standard library only, no network, no telemetry. A change that needs one
   of them weakened will not be merged.
4. A change to a guard needs a test or a must-fail fixture that fails without the guard.
5. Run `make check` (it includes `table-check`); after a change to printed output, also
   `make demo-check`.
6. Update the docs and `CHANGELOG.md` (under `## [Unreleased]`) in the same pull request.

slipcatch uses the Go standard library only. Do not add a module; `go.sum` must not exist.

## Commits

One change per commit, and each commit builds. The subject is `area: lower-case sentence`, where
the area is a folder or a tool:

```text
cases: add a case for sqlite3 -init
runner: kill the process group after every run
```

The body says why, when that is not plain from the subject.

## Using coding agents

You are welcome to use coding agents. You answer for what you submit: read it, run it, and be ready
to explain it. Commits carry no assistant attribution lines (no trailer that names an agent as
co-author, no line saying that a tool wrote the change). Pull requests that are plainly unread
agent output may be closed.

## License

By contributing you agree that your contribution is licensed under the Apache License 2.0, the
project's license.
