# Safety

slipcatch runs other people's programs with input that is wrong on purpose. A slip can turn a
harmless command into a harmful one: a typo can land on a real option, a swap can turn a value into
an operand, a dropped operand can make a tool work on the current folder. This page states the
trust model, lists every guard, what it protects, the test that checks it, and what is not
protected.

## The trust model

- **A case file is code, and its author is trusted.** A case names a program and its arguments,
  and slipcatch runs them. A case that runs `sh -c "..."`, a git alias, awk's `system()`, perl's
  `unlink` or sqlite3's `.shell` does what those do, and lint cannot see it. Read a case, and its
  fixture, before you run it, as you would read a script.
- **The never-run list is a denylist of known hazards, not a sandbox.** It stops the hazards it
  names (guard 3) and nothing else. Tools also start programs the case never named, as a matter of
  course: git and npm run `sh`, go runs its compiler, clang runs `cc1`, the `/usr/bin` shims on
  macOS run the Command Line Tools copy.
- **A results folder is data.** It holds a case text, its fixture and the captures, all written by
  whoever made the folder. `score`, `report`, `compare` and `table` run nothing from it. `score
  DIR --rerun CASES...` builds each slip again from the case files you name, for cases matched
  byte for byte, with the fixture from your own case folder, runs it again, and takes fixes only
  from that fresh message (guard 15). No edit, argv or fix text stored in the folder is run.
- **On Linux, with a network namespace, a run has no network and leaves no process behind. On
  macOS there is no sandbox at all.** The guards on macOS are the never-run list, the argv rules,
  the protected tokens, the throwaway root, the fixed environment and the limits. Nothing has run
  on Linux yet: the first CI run will be the first, so until it passes, read each line about Linux
  on this page as what the code is written to do.

## The guards

| # | Guard | What it protects | Checked by |
| --- | --- | --- | --- |
| 1 | **The case's programs, resolved once.** `argv[0]` and the `needs` programs are found on this process's `PATH` once, before anything runs. The child's `PATH` is their folders, then `/usr/bin:/bin`, and before any run slipcatch checks that this `PATH` finds exactly the files it resolved. The program is then started by name, so it sees its own name, not a path. Every file name on the way from each of these programs to its real file, link by link, is checked against the never-run list (guard 3) and the care list (guard 13), and for `argv[0]` and the first item of `version` also against the wrapper programs (guard 4) | a different program with the same name taking over; a link named `erase` that points to `rm`, also where `rm` is itself a link to a file with another name, as on Ubuntu 26.04 | `TestProgramRunsByItsResolvedPath`, `TestRealProgramIsChecked`, `TestEveryNameOfAProgramIsChecked`, `TestLinkChain` |
| 2 | **A missing program is "could not tell"**, never a pass and never exit 0 (`E-RUN-NOT-FOUND`) | a run that looks clean because nothing ran | `TestNotFoundIsCouldNotTell`, must-fail `missing-program.cases` |
| 3 | **The never-run list**, a denylist of known hazards ([cases.md](cases.md#the-never-run-list)): programs (`rm`, `sudo`, `brew`, `ssh`, `wget`, `npx`, `yarn`, `pnpm`, `pipx`, `pip3`, `gem` and others) wherever they appear in argv, and as any name on the way to the real file of the program (guard 1), in any letter case and behind the prefixes `gnu` and `uu-` under which packages install the same programs a second time (`gnurm`, `uu-rm`), and where the name is a program's (`argv[0]`, `needs`, the first item of `version`, a file on that way) behind Homebrew's `g` too (`grm`; among other arguments `gcp` is also a word); tokens such as `push`, `install` and `publish` for git, npm, cargo, pip, uv, docker and gh; npm's install, remove, link and exec aliases (`i`, `isntall`, `ci`, `x` and more); `python3 -m pip`. These token rules go by the name in `argv[0]`, in any letter case, and do not follow links. Checked by `lint` (`E-CASE-NEVER-RUN`), again before the case runs, and on every slipped argv and every fix before it runs (`E-RUN-NEVER-RUN`). Cases cannot override it | the hazards it names: deleting files with the listed programs, package installs, remote shells, network copies, `git push` and the like. Not `sh -c`, a git alias or a script's own calls (see the trust model) | `TestNeverRun`, `TestNeverRunUnderAnotherName`, `TestNeverRunRedTeam`, `TestSlipGuardsAtRunTime`, `TestRealProgramIsChecked`, `TestEveryNameOfAProgramIsChecked`, must-fail `never-run-program.cases` and `never-run-token.cases` |
| 4 | **argv names only the tool, and no argv token reaches outside the run.** `argv[0]` must be the case's `tool` (`E-CASE-PROGRAM`), and no token anywhere in argv may name a wrapper program that runs another (`env`, `xargs`, `nice`, `nohup`, `timeout`, `sudo`, `doas`, `command`, `exec`, `time`, `stdbuf`, `chroot`, and the same under the other names guard 3 counts: `ENV`, `gnuenv`, `uu-env`, and `genv` as `argv[0]`), so a bare word `env` or `time` is refused even as data. Where `argv[0]` or the first item of `version` is a link to one of them, it is refused when the run starts (guard 1); another `needs` program may be one, since the tool, not slipcatch, starts it. An `argv` or `version` token, or the value of a `--name=value` token, may not be an absolute path (`/dev/null` included, and also after a short option, as in `-o/x`, or after `=`, `@`, `:` or `,`, as in `@/etc/passwd`), start with `~`, hold a `..` path element, or be a URL (`scheme://`, `//host`, `http:` and the like). A `file:` URL is allowed only under `$ROOT/`, which the runner replaces with the run's root when it runs; the record keeps `$ROOT`. Without `care: yes`, no token may look like a network address: `user@host:path`, `host:path` with a dotted host (so `file.txt:3` is refused too), an IP address, `localhost`, a dotted name ending in a known top-level domain, `--url`, `--proxy` and the like, or curl's `-x`. The same rules apply to every slip, rerun and fix (`E-CASE-ARGV` in lint, `E-RUN-NEVER-RUN` at run time) | a case or a slip that names a file outside the root, a program it did not declare, or a network address | `TestNeverRunRedTeam`, `TestNeverRunUnderAnotherName`, `TestReviewArgvForms`, `TestArgvZeroIsTheTool`, `TestReviewReprosFailLint`, `TestRootArgvIsExpanded`, `TestSlipGuardsAtRunTime`, `TestEveryNameOfAProgramIsChecked` |
| 5 | **Protected tokens** (`-n`, `--dry-run`, `--check`, `--offline`, `--`, `-i`, every `--no-*`, and the case's `protect`) are never removed, edited or moved, and a protected option's value is never dropped. `lint` refuses a `subcommand` or `takes-value` that points at one (`E-CASE-PROTECTED`). `slip.Verify` checks every slipped argv again before it runs (`E-RUN-PROTECTED`) | a slip that turns a dry run or a check into the real thing | `TestNeverTouchProtected`, `TestMissingValueNeverFeedsTheNextToken`, `TestVerifyRefusesBadSlips`, `TestSlipGuardsAtRunTime`, must-fail `protected-subcommand.cases` and `protected-takes-value.cases` |
| 6 | **No truncation.** A typo keeps the token's length; no slip kind cuts an option short | git and Python's argparse take a unique prefix as the full option, so `--forc` could act as `--force` | `TestNeverTruncate`, `TestArgKinds` |
| 7 | **A fresh root for every execution**: `work/` (a copy of the fixture), `home/` and `tmp/` in a new temporary folder, removed afterwards even when the run took away permissions inside it. The program runs in `work/` with stdin from `/dev/null`. The control, each slip, each of its two captures and the version command get a root of their own | runs that see each other's files; a slip that changes the fixture | `TestFreshRootAndToolRecord`, `TestFileSlipIsAppliedInTheCopyOnly` |
| 8 | **Fixtures hold only folders and plain files, and no settings a tool reads on its own.** `lint` refuses a link, a special file, or a file or folder named `.git`, `.hg`, `.svn`, `.npmrc`, `.gitconfig`, `.netrc`, `.ssh` or `.env` in any letter case at any depth, or a folder that holds both `HEAD` and `config` in any letter case, which git reads as a bare repository (`E-CASE-FILES`), and the copy refuses a link or special file again. A file slip is written only to a plain file inside `work/` | a link that points outside the root; a repository config whose alias runs a command when a slip types it; credentials in a fixture | `TestLint`, `TestFixtureDotFiles`, `TestFixtureHeadOrConfigAlone` |
| 9 | **A fixed environment, nothing inherited**: `PATH` as in guard 1, `HOME` and `TMPDIR` in the root, `LC_ALL=C`, `LANG=C`, `TERM=dumb`, `NO_COLOR=1`, `GIT_CONFIG_GLOBAL=/dev/null`, `GIT_CONFIG_NOSYSTEM=1`, `GIT_CEILING_DIRECTORIES=$ROOT/..` (git never looks for a repository above the root), `GOTOOLCHAIN=local`, `GOPROXY=off`, `CARGO_NET_OFFLINE=true`, `npm_config_offline=true`, `PIP_NO_INDEX=1`, and telemetry, update checks and npm's notices off: `DO_NOT_TRACK=1`, `GH_TELEMETRY=false`, `GH_NO_UPDATE_NOTIFIER=1`, `NO_UPDATE_NOTIFIER=1`, `npm_config_update_notifier=false`, `npm_config_fund=false`, `npm_config_audit=false`, `NEXT_TELEMETRY_DISABLED=1`, `DOTNET_CLI_TELEMETRY_OPTOUT=1`, `HOMEBREW_NO_ANALYTICS=1`; and `GIT_CONFIG_COUNT=1`, `GIT_CONFIG_KEY_0=safe.bareRepository`, `GIT_CONFIG_VALUE_0=explicit`, so git never reads a bare repository it finds in `work/`. A case's `env` lines may add only `DOCKER_HOST`, `DOCKER_CONFIG`, `DOCKER_CONTEXT`, `GH_HOST`, `GH_CONFIG_DIR` and an empty `GH_TOKEN`, with values that hold no shell text and reach no home folder, temporary folder or network host, and `DOCKER_CONFIG` and `GH_CONFIG_DIR` only under `$ROOT` ([cases.md](cases.md#the-env-key)); `lint` refuses any other line (`E-CASE-ENV`, `E-CASE-ENV-VALUE`) and the runner drops it. The wrapper shell never gets `SHELLOPTS`, `BASHOPTS`, `ENV`, `BASH_ENV`, `CDPATH`, `IFS` or `PS4`. The record keeps the environment, with the root written as `$ROOT`, and its SHA-256 | tokens and settings in your environment and your real home folder; a case that makes the wrapper shell run a command; tools that download a toolchain or packages, or report usage | `TestEnvIsFixedAndNotInherited`, `TestCaseEnvIsAddedAndRecorded`, `TestEnvDropsLinesThatReachOut`, `TestEnvAllowlist`, `TestShellStartVarsNeverReachTheWrapper`, `TestParseEnv`, `TestEnvValuesThatStayOffline`, `TestOfflineHostNeedsAPlainHostName`, `TestGitReadsNoBareRepository` |
| 10 | **Limits**: 20 seconds of wall time per run; the program's own process group is killed on time-out and after every run, and its pipes may stay open 1 second more (`WaitDelay`). `/bin/sh -c 'ulimit -t 20 && ulimit -f 20480 && exec "$@"'` limits CPU time to 20 seconds and each written file to 20480 blocks, as that shell counts them: 1024 bytes each in the `/bin/sh` of macOS (20 MiB per file), 512 bytes each in dash, the `/bin/sh` of Debian and Ubuntu (10 MiB). Each limit has its own `ulimit` call, because dash takes one limit per call, and a limit that cannot be set ends the wrapper before the program starts. slipcatch tries the limits once before it starts anything: where they cannot be set, because the shell it was started from already has a lower hard limit, nothing runs and every slip is "could not tell" (`E-RUN-SETUP`). After each run the plain files under the root may hold at most 64 MiB in all; more makes the run "could not tell" (`E-RUN-LIMIT`), and a control that goes over makes its case's slips "could not tell" (`E-RUN-CONTROL`). On Linux, with the namespace, each run also gets a process namespace, so the kernel ends every process the program left behind; without it, slipcatch kills any process whose environment holds the run's `HOME` | a tool that hangs or spins; a tool that writes a large file or many files; on Linux, a child left behind | `TestLimitsAreApplied`, `TestLimitScriptInEveryShell`, `TestLimitsThatCannotBeSet`, `TestTimeoutKillsTheProcessGroup`, `TestWorkFolderLimit`, `TestLeftoversAreKilled` (Linux only; skipped on macOS) |
| 11 | **Captures are capped** at 1 MiB per stream. Bytes past the cap are counted and dropped, and the cut is recorded | a tool that prints without end | `TestCaptureCap` |
| 12 | **The control runs first** and must give the expected exit status and, by default, an empty stderr; its two runs must agree in byte count and stay under the cap. Otherwise no slip of the case runs, and each is "could not tell" (`E-RUN-CONTROL`) | scores of a tool that was broken, or noisy, before any slip | `TestControlRunsFirstAndGatesSlips` |
| 13 | **Care cases.** A case that runs docker, podman, npm, npx, yarn, pnpm or gh, as `argv[0]` or in `needs`, in any letter case, must say `care: yes` (`E-CASE-CARE`). Lint reads the names the case declares; when a run starts, the runner also checks every file name on the way to each program's real file, and refuses a case without `care: yes` whose program is one of these under another name (`E-RUN-CARE`). Care cases run only with `--allow-care` (`E-RUN-CARE`). On Linux they also need the network namespace; where the kernel refuses one, `run` refuses them (`E-RUN-NETNS`). `doctor` does not run their version command. CI never runs them, and the committed table has none | tools with network, daemon or account hazards running by accident | `TestCareNeedsAllowCare`, `TestCareProgramsNeedCare`, `TestRealProgramIsChecked`, `TestEveryNameOfAProgramIsChecked`, must-fail `care-without-allow.cases` |
| 14 | **A network namespace on Linux, when the kernel allows it**: each run gets a new user namespace (this user mapped to itself), a new network namespace, which has only a loopback interface, and a new process namespace. `doctor` says whether the kernel allows it | anything a tool would send or fetch over the network | `TestProbeNetns`; must-fail `netns-probe.cases` checks that `/proc/net/dev` lists only `lo` (that run is Linux only and happens in CI; on macOS the test checks only that the probe case passes lint) |
| 15 | **Fix reruns only for cases you name.** `score DIR` runs nothing. `score DIR --rerun CASES...` judges S5 again only for a case whose text in the named case files is byte for byte the stored case text, with the same argv, the fixture from the named case's folder (its slip-file must have the SHA-256 the run recorded), the tool binary the run recorded, and a control that passes again. It builds the case's slips again from the named case files; a stored slip that is not the same slip gets S5 `?` ("not rerun: the slip differs from the case files") and nothing runs. Each slip then runs again through the same guards, and the fixes are built only from that fresh message; if it differs from the stored message, no fix runs and S5 is `?`. Each fix goes through the same runner and guards (a `care` case only with `--allow-care`) and may change one argv token that is not `argv[0]` and not protected, or only the slip-file; an argument fix runs only when it restores the original token or is in the case's `may-try`. A fix not rerun is "could not tell", and the last line counts it | a results folder made by someone else choosing what runs; a tool's free-text suggestion naming an unsafe option | `TestCheckFixRefuses`, `TestRerunRunsFixesAgainstAFreshControl`, `TestFixesOnlyAsAllowed`, `TestRerunOnlyTheNamedCase`, `TestNoRerunRunsNothing`, `TestScoreNoRerunRunsNothing`, `TestScoreRerunsOnlyNamedCases`, `TestScoreRerunRunsNoStoredCode`, `TestRerunNeverRunsStoredText` |
| 16 | **Results privacy.** Everything written to a results folder has your temporary folder (and any other `/var/folders/...`) replaced by `$TMPDIR`, the run root by `$ROOT` and your home folder by `~`, at path boundaries, in captures stored as base64 too. `report` and `table` refuse a results folder that still holds your home path, `/Users/<name>/`, `/home/<name>/` or `/var/folders/`, in any letter case and inside base64 captures (`E-RESULT-PRIVATE`, exit 3). `/Users/Shared/` and `/home/linuxbrew/` hold no user name and pass | local paths and user names in published results | `TestScrubber`, `TestScrubberTemp`, `TestCallerScrubberReadsTMPDIR`, `TestRunScrubsTMPDIRInBase64`, `TestCheckPrivate`, `TestCheckPrivateLooksInsideBase64`, `TestReportRefusesPrivatePaths`, `TestTableRefusesPrivatePaths`, must-fail `results-private/` |
| 17 | **A results folder is read strictly.** `score` checks every record of `runs.jsonl` as it reads it: status and role, captures, one control per case before its slips, each slip of its own case, places and file edits in range of the stored slip-file. A bad record is an error that names its line, exit 3, never a crash | a crafted or damaged folder that makes `score` fail in the middle or misread a slip | `TestCraftedRunsAreErrors`, `FuzzReadAndScore` |
| 18 | **A new results folder per run.** `run` refuses an `--out` folder that already holds `runs.jsonl` | two runs mixed in one folder | `TestRunWritesRunsAndLastLine` |

The first guards were broken on purpose, one at a time, in a copy of the code (31 breaks in all),
and the tests above caught every one. Three breaks survived at first; the tests were made stronger
until they were caught. The rerun and privacy guards were broken the same way, and each break was
caught: a fix that may change the program, an argument fix run without `may-try`, a rerun that
skips the tool's SHA-256 check, `score` that reruns without being asked; a privacy check that
misses `/home/<name>/`, a scrubber that ignores path boundaries, and a writer that leaves the
temporary folder, its `/private` alias, `/var/folders`, the run root or base64 captures unscrubbed.
A red-team pass then tried to get past the guards; each way it found is now a test named above
(`TestNeverRunRedTeam`, `TestEnvAllowlist`, `TestShellStartVarsNeverReachTheWrapper`,
`TestRealProgramIsChecked`, `TestFixtureDotFiles`, `TestCareProgramsNeedCare`,
`TestRerunOnlyTheNamedCase`, `TestCheckPrivateLooksInsideBase64`, `TestCraftedRunsAreErrors`,
`TestWorkFolderLimit`).

## What is not protected

Read this before running cases you did not write, and before running any `care` case on macOS.

**On macOS:**

- **There is no network sandbox.** Tools run with this machine's network. The offline variables
  in guard 9 are the only layer, and a tool may ignore them. `doctor` and `run` say so:
  `network sandbox: no; no network sandbox on darwin: tools run with this machine's network; the
  offline variables are the only guard`. `--allow-care` on macOS runs care tools with the network
  on. (`/usr/bin/sandbox-exec` exists but its manual marks it deprecated; slipcatch does not use
  it.)
- **There is no file-system sandbox.** The program runs as you. `HOME` points into the root, but a
  program that opens an absolute path (`/Users/...`, `~/.ssh` spelled out, `/etc`) reads or
  writes it with your permissions. The argv rules keep a case and its slips from naming such
  paths; they do not stop a tool, or a script in a fixture, that goes there on its own.
- **A child that calls `setsid`**, or forks twice into a new session, leaves the process group and
  outlives the run, even after its root is removed. macOS shows no other process's environment, so
  slipcatch cannot find it.
- **Daemons and sockets are reachable.** A tool that talks to a local daemon over a socket (Docker,
  a database) can reach it.
- **The recorded SHA-256 is often a shim's.** `/usr/bin/git`, `python3`, `clang` and `make` are
  shims that start the Command Line Tools copy; the hash names the shim, which does not change when
  the real tool does. The version output does change.

**On Linux too:**

- **The network namespace cuts the network, not the file system.** The same file-system exposure
  as on macOS applies, and a Unix socket reached by its path (such as a daemon's socket) is not cut
  off by a network namespace.
- **The namespace is used only when the kernel allows it.** Without one (some distributions
  restrict unprivileged user namespaces), safe cases
  still run, with the network on; only care cases are refused. A leftover process is then killed
  only if its environment still holds the run's `HOME`, and only if it exists when the run ends.
- **With the namespace, the tool is process 1 of its own process namespace.** The kernel delivers
  a signal to that process only when the process has set a handler for it; a kill from outside,
  which is how a run is ended, still works (`pid_namespaces(7)`). So a tool that goes past the
  file-size limit may get a write error instead of being ended, and a tool that signals itself may
  keep running. This is read from the kernel's documentation and has not been seen in a run.

**Everywhere:**

- **Memory and the number of processes are not limited.** `ulimit` limits CPU time and file size
  only. A tool that forks without end or allocates without end is stopped only by the wall limit.
  The 64 MiB root limit is checked after the run, so a run can go past it while it runs.
- **The `/bin/sh` wrapper sets a few variables of its own** (`PWD`, `SHLVL`, in some shells `_` or
  `OLDPWD`). The recorded environment and its hash are what slipcatch sets.
- **A case can still be unsafe.** The never-run list, the argv rules and the protected tokens
  cover the known hazards. They cannot know every option of every tool, nor what a script in a
  fixture does. Review cases as you would review scripts.
- **A results folder publishes its case and fixture.** The control record holds the case text and
  every fixture file, as written. Do not put a real token or private file in a fixture.
- **Stored captures can hold whatever a tool printed**, including paths outside the root and
  anything a tool chose to show. Guard 16 catches home paths and temporary folders, not
  everything. Read a results folder before you publish it.

## Reporting a hole

A way to make slipcatch run something from a results folder, run a never-run program or a
care program without the guard, edit a protected token, escape the root through a slip, or leak
your paths into a results folder is a security problem. Report it
privately as [SECURITY.md](../SECURITY.md) describes.
