# AGENTS.md

Instructions for coding agents, and the people working with them, who change **this repository**.
People should also read [CONTRIBUTING.md](CONTRIBUTING.md). To use slipcatch on your own tool
instead, see the [README](README.md#for-your-own-tool) and the
[test-cli-error-messages](skills/test-cli-error-messages/SKILL.md) skill.

slipcatch plants small slips in a tool's known-good input, runs the tool, and scores the error
message for coding agents. Its value is that the figures can be trusted and rechecked, and that it
never does harm while it runs other people's programs. Every rule below protects one of those. The
method is in [docs/method.md](docs/method.md), the scores in [docs/scores.md](docs/scores.md), the
case format in [docs/cases.md](docs/cases.md), and the guards in [docs/safety.md](docs/safety.md).

## Commands

```sh
make check        # gofmt check, go vet, tests, build, lint of cases/, table-check. Run before finishing.
make build        # bin/slipcatch
make test         # Go tests only
make lint         # bin/slipcatch lint cases
make fmt          # gofmt -w .
make table        # write docs/table.md, docs/table.json and docs/tools/ from results/
make table-check  # exit 3 if those pages are stale; run after any change to results/ or internal/table
make links        # check every link in the Markdown files and llms.txt; must report 0 broken
make e2e          # build and run the program end to end on the jq cases
make dist         # release archives in dist/; takes VERSION from the environment
make vulncheck    # govulncheck; downloads it, so it needs the network
make demo         # the demo in examples/demo, in a temporary folder
make demo-check   # fail if the demo's output differs from examples/demo/transcript.txt

bin/slipcatch lint cases/jq.cases                       # one case file
bin/slipcatch slips cases/jq.cases                      # the slips a run would make; runs nothing
bin/slipcatch run cases/jq.cases --out out/jq           # run one file; out/ is ignored by git
bin/slipcatch score out/jq                              # rescore stored runs; runs nothing
bin/slipcatch score out/jq --rerun cases/jq.cases       # also judge S5 again, for these cases only
```

`make check` does not include `links`, `e2e` or `demo-check`; CI runs them after it. `score DIR`
runs nothing and leaves a fix the message proposed "could not tell" ("not rerun"); `--rerun
CASES...` works only for cases found byte for byte in the case files you name: it builds each slip
again from them, runs it again, and takes fixes only from that fresh message. `score`
rewrites the folder's `scores.jsonl`, so never run it on `results/` itself; rescore a copy.

## The trust model

A case file is code, and its author is trusted: slipcatch runs what it names, and a case that runs
`sh -c`, a git alias or awk's `system()` does what those do. The never-run list is a denylist of
known hazards, not a sandbox. Read every case, and its fixture, before you run it, and never run a
case you did not read. A results folder is data: nothing in it is ever run. Keep it that way: never
make `score` run a case, fixture, slip, edit or fix taken from `runs.jsonl`.

The Makefile runs Go with `GOTOOLCHAIN=local`, so it never downloads a toolchain, and with Go's own
per-user build cache. In a sandbox that cannot write that cache, set `GOCACHE` to a folder only you
can write, such as one under a per-user `TMPDIR`; never a shared path like `/tmp/gocache`. Run Go by
hand the same way: `GOTOOLCHAIN=local go test ./...`.

Inside some sandboxes, Apple's `/usr/bin` shims (git, python3, clang, make, perl, ruby) print
"couldn't create cache file" on stderr. The control rule then makes their cases "could not tell".
That is correct. Do not weaken the control rule, and do not mark those cases `control-stderr: any`
to get past it.

## Layout

| Path | What it is |
| --- | --- |
| `cmd/slipcatch` | the program's entry point |
| `internal/cases` | reading and linting case files; the never-run list and the protected tokens (`safety.go`) |
| `internal/slip` | enumerating, sampling and fingerprinting slips; `Verify`, the second check on every slip |
| `internal/runner` | the safe runner: fresh roots, fixed environment, limits, captures, network namespace, the control gate, and the guarded reruns for S5 |
| `internal/score` | S1 to S8 and J1; the rule files in `internal/score/rules/` |
| `internal/report` | scorecard, worst messages, draft throwline rows, compare |
| `internal/table` | the table and the per-tool pages |
| `internal/cli` | the commands, their flags and exit statuses |
| `cases/` | the cases of the public table, and their fixtures in `cases/files/` |
| `results/<os>/` | committed run folders the table is made from: `results/darwin/` from a maintainer's run, Linux from a CI artifact. Never edit them; replace a folder with a new run |
| `docs/tools/`, `docs/table.md`, `docs/table.json` | generated from `results/`; never edit by hand |
| `testdata/must-fail/` | cases every guard must refuse |
| `skills/` | the Agent Skill |
| `action.yml`, `scripts/action.sh` | the composite GitHub Action; CI runs the cases through it |

## Adding or changing a case

1. Run the command by hand in a copy of its fixture. It must only read, or write only inside its
   working folder, and need no network. `argv[0]` must be the case's `tool`, and no argv token
   may be a wrapper program (`env`, `xargs`, `time`, `timeout` and others), not even as a bare
   word. No argv token may be an absolute path (not even `/dev/null`, nor after a short option or
   after `=`, `@`, `:` or `,`), start with `~`, hold `..` or be a URL; a `file:` URL must be
   `file://$ROOT/work/...`. Without `care: yes`, no token may look like a network address, and
   that includes `file.txt:3`. No fixture may hold `.git`, `.hg`, `.svn`, `.npmrc`, `.gitconfig`,
   `.netrc`, `.ssh` or `.env` in any letter case, or a folder with both `HEAD` and `config`.
2. Write the case in `cases/<tool>.cases` and its fixture in `cases/files/<name>/`
   ([docs/cases.md](docs/cases.md)). Take `takes-value`, `subcommand` and `may-try` from the tool's
   own help or manual, never from memory.
3. `bin/slipcatch lint FILE`, then `bin/slipcatch slips FILE`. Read every slip and ask what the
   tool would do with it. `protect` a token, or narrow `slips`, if a slip could write outside
   `work/`, delete something or reach the network.
4. `bin/slipcatch run FILE --out out/NAME`. The control must pass. If it does not, find out why;
   never loosen the case to get a pass.
5. A case that runs docker, podman, npm, npx, yarn, pnpm or gh must say `care: yes` (lint
   refuses it otherwise), and so should any other tool with network, daemon or account hazards.
   Never run a care case without the user's yes. CI never runs care cases, and they are not in the
   committed table. A docker or gh case that needs an environment variable to stay local gets an
   `env` line; only `DOCKER_HOST`, `DOCKER_CONFIG`, `DOCKER_CONTEXT`, `GH_HOST`, `GH_CONFIG_DIR`
   and an empty `GH_TOKEN` are allowed, and `DOCKER_CONFIG` and `GH_CONFIG_DIR` must be under
   `$ROOT` ([docs/cases.md](docs/cases.md#the-env-key)).
6. `make check`.

## Adding or changing a score

1. Read [docs/scores.md](docs/scores.md) and the code in `internal/score`. A score is mechanical
   (M) or rule-judged (R); never mix the two, and never put an R score in the headline.
2. Write the test first, from a real message: copy it from a `runs.jsonl` line, never type it from
   memory. Add a message the score must fail as well as one it must pass.
3. Patterns and word lists live in `internal/score/rules/*.txt`. Any change to a pattern changes
   that file's version line, so old results are not mixed with new ones.
4. `slipcatch score` must stay able to recompute every figure but S5 from `runs.jsonl` alone, and
   without `--rerun` it must run nothing. S5 of a fix the message proposed is "could not tell"
   until `--rerun CASES` judges it from a fresh run of the slip; a message that proposes nothing
   stays a fail. Never build a fix from a message stored in `runs.jsonl`.
5. Break it on purpose: change the code the test guards and check that the test fails. Restore it.
6. Update [docs/scores.md](docs/scores.md), then `make check`.

## Definition of done

- `make check` exits 0. Paste its last line in your report or pull request.
- For a change to Go code: a test that failed before the change and passes after it.
- For a change to a guard: a test or a must-fail fixture that fails when the guard is removed.
- Generated files are current (`make check` runs `table-check`), `make links` reports 0 broken,
  `make demo-check` passes if you changed printed output, and docs and
  `CHANGELOG.md` (under `## [Unreleased]`) say what changed.

## Never

- Run a case you have not read, a case or command taken from a results folder, or anything with
  the real `HOME`. Never edit the never-run list, the care list, the `env` allowlist or the
  built-in protected tokens to let a case through.
- Add a slip kind that truncates an option, or that removes, edits or moves a protected token.
- Weaken the control rule, a limit (20 seconds, the `ulimit` values, the 1 MiB capture cap, the
  64 MiB root limit, `HeadBytes` = 200), or a test, to get a pass.
- Score a slip whose control did not pass. It is "could not tell".
- Put J1, or any judged score, into the headline, or drop the words "not yet checked against human
  labels" before a labelled sample exists.
- Paste an output into a doc, a test or the skill that did not come from a real run.
- Edit generated files by hand: `docs/tools/`, `docs/table.md` and `docs/table.json`.
- Add a module. slipcatch uses the Go standard library only, and `go.sum` must not exist.
- Add network code, telemetry, or a run of `claude` or any other coding agent.
- Put a home path, a user name, an e-mail address or a secret in a case, a result, a test or a doc.
- Push, tag, release, or change repository settings or CI secrets.

## Commits

One change per commit, and each commit builds. The subject is `area: lower-case sentence`, where
the area is a folder or a tool, for example:

```text
cases: add a jq case with --arg
score: count a caret under a gutter line as a place
```

Commits carry no assistant attribution lines: no trailer that names a coding agent as co-author, and
no line saying that a tool wrote the change. The person who submits a change answers for it.

## Where things stand

v0.1 is not released. The committed table is macOS only (`results/darwin/`, 17 tools, 495
slips). CI runs the checks, the cases and the Action (as `uses: ./`) on Linux and macOS, and checks
the Linux network sandbox; its Linux results are an artifact of the run and are not committed. The
Action has not been used from another repository.
J1 is not yet checked against human labels, and the skill's trigger evals have not been run in an
agent. On macOS a child that calls `setsid` outlives its run; nothing catches it there.
