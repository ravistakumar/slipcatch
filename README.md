# slipcatch

**Find out whether your command-line tool's error messages help a coding agent fix its mistake.** slipcatch makes one small mistake at a time in a command that works, runs your tool, and scores what it says back.

<p align="center"><a href="docs/film.mp4"><img src="docs/film.gif" alt="A robot fielder on a cricket field. A command that works gets one small slip at a time, such as --name turned into --anme. The tool answers only Error: invalid input, and 0 of 15 messages point at the slip. With a better message, 15 of 15 do, and 9 of 14 suggest a fix that works." width="800"></a></p>

<p align="center"><sub>34 seconds, no sound. <a href="docs/film.mp4">Sharper video</a>. greet is a made-up tool from the demo; the commands, output and scores are real.</sub></p>

## Start

You need Go 1.25 or later, git and make. See the whole story from the film in a few seconds:

```sh
git clone https://github.com/ravistakumar/slipcatch
cd slipcatch
make demo
```

Then try a real tool. With jq installed:

```sh
make build
bin/slipcatch run cases/jq.cases --out out/jq
bin/slipcatch report out/jq
```

The run ends with one line, and `out/jq/worst.md` holds the least helpful messages first:

```text
73 slips on 1 tool, 67 refused, 57 placed near the slip, 0 fixes pass, 0 could not tell
```

## How it works

```mermaid
flowchart TD
    A[A command that works] --> B[Make one small slip<br/>--name becomes --anme]
    B --> C[Run the tool]
    C --> D[Score the message]
    D --> E[Improve it, run again, compare]
```

The slips are the ones people and agents make: two letters swapped, a missing value, a dropped bracket or
quote, two words the wrong way round. For each one, slipcatch asks:

- **Did the tool refuse it?** A tool that carries on as if nothing were wrong is the worst case.
- **Did the error go to stderr?** Agents and scripts look there.
- **Does the start of the message name the mistake, or point near it?**
- **If it suggests a fix, does the fix work?** slipcatch applies it and runs the tool again.

[docs/how-it-works.md](docs/how-it-works.md) has every slip and score in plain words, and
[docs/scores.md](docs/scores.md) defines each one exactly.

## What it found

495 slips over 17 everyday tools, on macOS, 2026-12-19. Three of them:

| Tool | Refused the slip | Named it or pointed near it | Suggested a fix that works |
| --- | --- | --- | --- |
| [clang](docs/tools/clang.md#macos) | 17 of 20 | 17 of 17 | 3 of 17 |
| [jq](docs/tools/jq.md#macos) | 67 of 73 | 57 of 67 | 0 of 67 |
| [awk](docs/tools/awk.md#macos) | 16 of 20 | 2 of 15 | 0 of 16 |

The last two columns count only refused slips that could be judged. When macOS's awk catches a mistake in a
file, it usually points four lines too early. The `openssl` on macOS exits 0 on a command that does not exist. [More findings](docs/findings.md) · [the full table, with intervals](docs/table.md).

## For your own tool

A case is a few lines: a command that works, and which of its options take a value.

```text
== greet-hello
tool: greet
argv: ["greet", "hello", "--name", "Ada", "--lang", "en"]
subcommand: 1
takes-value: --name --lang
version: ["greet", "--version"]
```

1. Save your cases in a folder of your own, in a file that ends in `.cases`. [docs/cases.md](docs/cases.md) has every key.
2. `slipcatch slips CASES` lists the slips and runs nothing. Read them.
3. `slipcatch run CASES --out before`, then `slipcatch report before`, and read `before/worst.md`.
4. Improve your messages, run again into `after`, and `slipcatch compare before after`.

To use `slipcatch` from any folder, [install it](docs/install.md):

```sh
go install github.com/ravistakumar/slipcatch/cmd/slipcatch@latest
```

The [test-cli-error-messages](skills/test-cli-error-messages/SKILL.md) skill walks a coding agent through the
same loop, and the [GitHub Action](docs/action.md) can check every pull request.

## Before you run someone else's cases

> [!WARNING]
> **A case file is code.** Whoever wrote it decides what runs, so read a case before you run it. slipcatch blocks known
> hazards such as `rm`, `sudo` and `push`, and gives each run a fresh folder and an empty home folder, but that is
> a list of known dangers, not a sandbox. On macOS your tools run with your own network and file permissions.

A results folder is only data: `score` runs nothing from it unless you name your own case files.
[docs/safety.md](docs/safety.md) lists every guard, its test, and what is not protected.

## Status

v0.1, not released yet. The engine and scores are tested on macOS and on Ubuntu 24.04 and 26.04; most cases also run
on macOS and Ubuntu 26.04. The table is macOS only. One more score, whether a message "says what to write", is judged by rule, is **not yet checked against
people's judgment**, so the table above leaves it out. The Action has not been used from another repository, and
the skill has not been tried in a real agent.

## More

[Install](docs/install.md) · [Commands](docs/commands.md) · [How it works](docs/how-it-works.md) ·
[Method and limits](docs/method.md) · [Scores](docs/scores.md) · [Cases](docs/cases.md) · [Safety](docs/safety.md) ·
[Table](docs/table.md) · [Demo](examples/demo/README.md) · [Releasing](docs/releasing.md)

Contributions are welcome, above all cases for more tools: [CONTRIBUTING.md](CONTRIBUTING.md) has the steps, and
agents should read [AGENTS.md](AGENTS.md). [Changes](CHANGELOG.md) · [Security](SECURITY.md) ·
[Code of conduct](CODE_OF_CONDUCT.md)

[![CI](https://github.com/ravistakumar/slipcatch/actions/workflows/ci.yml/badge.svg)](https://github.com/ravistakumar/slipcatch/actions/workflows/ci.yml)
[![License: Apache-2.0](https://img.shields.io/badge/license-Apache--2.0-blue.svg)](LICENSE)
[![Go](https://img.shields.io/badge/go-1.25%2B-00ADD8.svg)](go.mod)
![Dependencies: none](https://img.shields.io/badge/dependencies-none-brightgreen.svg)

Apache-2.0. See [LICENSE](LICENSE) and [NOTICE](NOTICE).
