# Install

Every way to install slipcatch and its skill. The short version is in the [README](../README.md#start).

## The program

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
([docs/releasing.md](releasing.md)).

## The skill

The Agent Skill [test-cli-error-messages](../skills/test-cli-error-messages/SKILL.md) teaches a coding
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
