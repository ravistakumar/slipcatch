# Changelog

Notable changes to slipcatch are listed here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and versions follow
[Semantic Versioning](https://semver.org/).

## [Unreleased]

The first version, not released yet. slipcatch plants one small slip at a time in a command-line
tool's input, runs the tool safely, and scores the error message for coding agents. One Go binary,
standard library only, for macOS and Linux.

### Added

- **A 34 second film** of the whole flow at the top of a shorter README (`docs/film.gif`,
  `docs/film.mp4`); the details moved to pages in `docs/`.
- **Case files** in `cases/<tool>.cases`: one known-good invocation per case, with its fixture,
  the options that take a value, the subcommand, extra protected tokens, the slip kinds allowed,
  a few allowed environment variables (`env`: `DOCKER_HOST`, `DOCKER_CONFIG`, `DOCKER_CONTEXT`,
  `GH_HOST`, `GH_CONFIG_DIR`, an empty `GH_TOKEN`) and the version command. `slipcatch lint` checks
  them, with stable `E-CASE-*` codes: `argv[0]` is the case's tool; no argv token may name a
  wrapper program (`env`, `xargs`, `time` and others), be an absolute path (also after a short
  option or after `=`, `@`, `:` or `,`), start with `~`, hold `..` or be a URL other than
  `file://$ROOT/...`, or, without `care: yes`, look like a network address; fixtures may not hold
  `.git`, `.npmrc` and other settings or credential files in any letter case, or a folder that
  holds both `HEAD` and `config`; `DOCKER_CONFIG` and `GH_CONFIG_DIR` stay under `$ROOT`; docker, podman, npm, npx, yarn, pnpm and gh need `care: yes`.
  A case file is code and its author is trusted; the docs say so.
- **Ten slip kinds** in two families: `flag-typo`, `subcommand-typo`, `missing-value`,
  `missing-operand` and `swap` on argv; `drop-close`, `drop-open`, `drop-separator`, `drop-quote`
  and `swap-tokens` in an input file. No slip truncates an option, touches a protected token, or
  drops an option's value where the next token would take its place. Slips are listed in a fixed
  order, sampled with a seed and fingerprinted; `slipcatch slips` prints them and runs nothing.
- **A guarded runner** (`slipcatch run`): the case's programs, run by name from the folder they
  were found in, with the never-run list (a denylist of known hazards) checked on argv and on
  every file name from each program to its real file, in any letter case and behind the `gnu` and
  `uu-` prefixes under which packages install the same programs again (Homebrew's `g` too, for a
  program's own name); a fresh root per run; a fixed environment with telemetry and update
  checks off and git told to read no bare repository, where the wrapper shell never gets `SHELLOPTS`, `PS4` and the like; stdin from
  `/dev/null`; 20 seconds with a process-group kill, CPU and file-size limits (no run starts
  where they cannot be set), 64 MiB for the whole root, checked after the run (`E-RUN-LIMIT`) and 1 MiB captures; a control run that must pass first; `care` cases only
  with `--allow-care`; and on Linux a user, network and process namespace where the kernel allows it. Every run is stored in `runs.jsonl` with both captures, the
  environment and the tool's path, version and SHA-256, with local paths replaced by `$ROOT`,
  `$TMPDIR` and `~`.
- **Must-fail fixtures** in `testdata/must-fail/` for the never-run list, protected tokens, a
  missing program, a care case without `--allow-care`, the Linux network probe, and a results
  folder that holds a private path.
- **`slipcatch doctor`**: the case's programs, their versions, and whether a network sandbox is
  available.
- **`slipcatch version`**: the tag of a release archive or of a `go install`; elsewhere the
  pseudo-version Go stamps into a build (`0.0.0-<date>-<commit>`), or `0.1.0-dev` when a build
  carries none. Every record of a run stores it as `lab`.
- **Scores**: eight mechanical scores (S1 refused relative to the control: another exit status, or the same with an error on stderr where the control wrote nothing and other stdout; S2 error on stderr, S3
  names the slip, S4 place distance, S5 fix round trip, S6 quoted input is verbatim, S7 last line
  agrees, S8 noise before the message) and one rule-judged score (J1 head says what to write),
  with versioned rule files. The headline counts a slip as named or placed only near the slip
  (within 1 line); places further away are counted as placed far. J1 is not yet checked against
  human labels.
- **`slipcatch score`, `report` and `compare`**: rescore stored runs, running nothing (a results
  folder is data); `score --rerun CASES...` judges S5 again only for cases found byte for byte in
  the case files you name, building each slip again from them, running it again and taking fixes
  only from that fresh message. `score` reads a results folder strictly and never crashes on a bad one; `report` and `compare`
  refuse a bad `scores.jsonl` line (`E-RESULT-READ`).
  `report` writes the scorecard with 95% Wilson intervals, the worst messages, the accepted slips
  and draft throwline rows, and refuses a folder that holds a private path, also inside base64
  captures. `compare` compares two results folders on the same bases with a threshold (exit 3 when
  nothing could be compared; with `--fail-on`, exit 1 when a tool is in one folder only). A `run`
  in which every case is skipped by `os:` exits 3.
- **`slipcatch table`**: writes `docs/table.md`, `docs/table.json` and one page per tool in
  `docs/tools/` from the folders under `results/`; `--check` exits 3 when they are stale.
- **The table**: 20 case files for 20 tools. The 17 without care cases (awk, bash, clang, curl,
  dash, git, go, gofmt, jq, make, node, openssl, perl, python3, ruby, sqlite3, tar) were run on
  macOS into `results/darwin/`: 495 slips, 391 refused, 323 named or placed near the slip, 25
  fixes pass, 0 could not tell. The care cases (npm, docker, gh) are not in the table
  and never run in CI.
- **Docs**: `docs/method.md`, `docs/scores.md`, `docs/cases.md`, `docs/safety.md` and
  `docs/releasing.md`.
- **One Agent Skill**, `test-cli-error-messages`, with trigger evals in `evals/` (not yet run in
  an agent), and a composite GitHub Action in `action.yml`.
- A demo (make demo): scores a made-up tool, a fixed copy, and compares them; CI checks its
  transcript on macOS and Linux.
- **Make targets**: `build`, `test`, `check` (with `table-check`), `table`, `table-check`, `e2e`,
  `links`, `dist`, `vulncheck`, `demo` and `demo-check`.
- **CI** on macOS and on Ubuntu 24.04 and 26.04: `make check`, the Linux network-namespace test, an
  end-to-end run, the demo transcript, the links, the release archives, race tests, govulncheck,
  and a run of every case without `care: yes` through the Action, uploaded as an artifact. A
  release workflow that makes a draft release only.
