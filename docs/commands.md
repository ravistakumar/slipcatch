# Commands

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
[docs/method.md](method.md#a-run-step-by-step) follows one run through it, and
[CONTRIBUTING.md](../CONTRIBUTING.md#finding-your-way-around) maps the folders.
