## What and why

<!-- What this changes and the problem it solves. Link the issue if there is one. -->

## How it was checked

<!-- For a case: the system and tool version you ran it on, and the control's result.
     For a score: the messages you scored by hand, and the test that fails without this change.
     For other code: the test that fails without this change. -->

## Checklist

- [ ] `make check` passes. Its last line: <!-- paste it -->
- [ ] For a case: `slipcatch lint` and `slipcatch slips` pass, and `slipcatch run` on it passed its control. The last line of the run: <!-- paste it -->
- [ ] For a case: it runs no program and no argument on the never-run list, needs no network, and is not marked `care: yes` unless it has to be (docs/cases.md).
- [ ] For a change to a score or a rule file: its version string was raised, and the results and pages were made again.
- [ ] For a change to a command's output or exit status: `sh scripts/e2e.sh` passes.
- [ ] No new module: standard library only, and no `go.sum`.
- [ ] Nothing under `results/` holds a home folder, a login name or a temporary path.
- [ ] Docs and `CHANGELOG.md` say what changed.
- [ ] A person has read and run everything here. Commits have subjects like `area: lower-case sentence` and carry no assistant attribution lines.
