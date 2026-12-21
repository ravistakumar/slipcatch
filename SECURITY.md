# Security policy

slipcatch runs other people's programs with input that is wrong on purpose, and stores what they
print. A flaw in its guards can matter more than its size suggests, so thank you for reporting one
privately.

## Reporting a vulnerability

Please do not open a public issue. Report it through GitHub's private vulnerability reporting:
open the repository's **Security** tab and choose **Report a vulnerability**, or go to
<https://github.com/ravistakumar/slipcatch/security/advisories/new>.

Say what an attacker, or a bad case, can do; give the steps, a case file or a test that shows it;
and name the commit or version you tested. You should get a reply within a week. When a fix is
ready it is released and the advisory is published, crediting you unless you ask otherwise.

## Supported versions

The latest release. Fixes go to `main` and into the next release. Until the first release, `main`.

## The trust model

- **A case file is code, and its author is trusted.** slipcatch runs the program and arguments a
  case names. A case that runs `sh -c`, a git alias, awk's `system()` or a script in its fixture
  does what those do, and no lint rule can see it. Read a case before you run it, as you would
  read a script, and in particular cases from someone else's pull request and every case marked
  `care: yes`.
- **The never-run list is a denylist of known hazards, not a sandbox.** It refuses what it names.
- **A results folder is data.** It holds case text, fixture files and captures written by whoever
  made it. Nothing in it is ever run: `score DIR` runs nothing, and `score DIR --rerun CASES...`
  builds each slip again from the case files you name, for cases matched byte for byte, with the
  fixture from your own case folder, runs it again, and takes fixes only from that fresh message.

## What slipcatch runs

- `lint`, `slips`, `report`, `compare`, `table` and `version` run no other program.
- `doctor` runs each case's version command (not for cases marked `care: yes`).
- `run` runs each case's version command, its control, and each slip twice, then reruns the fixes
  the tools suggested, for S5.
- `score` runs nothing unless given `--rerun CASES...`. Then, for S5, it builds the slips of the
  cases it finds byte for byte in those case files again, runs each slip again, and runs the fixes
  found in that fresh message, through the same guards, only when the tool's
  binary has the SHA-256 the run recorded; for a `care` case only with `--allow-care`.

Every run goes through the guards in [docs/safety.md](docs/safety.md). In short:

- The case's programs are found once on `PATH`; the child's `PATH` must find exactly those files.
- The never-run list (`rm`, `sudo`, `brew`, `ssh`, `wget`, `npx`, `yarn`, `pnpm`, `pipx`, `pip3`,
  `gem` and others; tokens such as `push` and `install` for git, npm, cargo, pip, uv, docker and
  gh; npm's install, remove, link and exec aliases; `python3 -m pip`) refuses a case at lint time
  and again before every run, on argv and on every file name on the way from each program's name
  to its real file. Cases cannot override it.
- `argv[0]` is the case's tool, and no argv token names a wrapper program (`env`, `xargs`,
  `time`, `timeout` and others). No argv or version token may be an absolute path (`/dev/null`
  included, and also after a short option or after `=`, `@`, `:` or `,`), start with `~`, hold a
  `..` element, or be a URL other than `file://$ROOT/...`. Without `care: yes`, no token may look
  like a network address (`user@host:path`, `host.tld:path`, an IP address, `localhost`, a host
  name, `--url`, `--proxy`).
- No slip removes, edits or moves a protected token (`-n`, `--dry-run`, `--check`, `--offline`,
  `--`, `-i`, every `--no-*`, and the case's own), and no slip cuts an option short.
- Fixtures hold only folders and plain files, and nothing named `.git`, `.hg`, `.svn`, `.npmrc`,
  `.gitconfig`, `.netrc`, `.ssh` or `.env` in any letter case, and no folder that holds both
  `HEAD` and `config`; git is told to read no bare repository.
- Each run gets a fresh root (`work/`, `home/`, `tmp/`) that is removed afterwards, a fixed
  environment that inherits nothing and turns telemetry and update checks off, stdin from
  `/dev/null`, 20 seconds of wall time with its process group killed, CPU and file-size limits,
  64 MiB for the whole root, checked after the run (`E-RUN-LIMIT`), and output capped at 1 MiB per stream. A case may add
  only `DOCKER_HOST`, `DOCKER_CONFIG`, `DOCKER_CONTEXT`, `GH_HOST`, `GH_CONFIG_DIR` and an empty
  `GH_TOKEN`, with values that stay local (`DOCKER_CONFIG` and `GH_CONFIG_DIR` under `$ROOT`); the wrapper shell never gets `SHELLOPTS`, `BASHOPTS`,
  `ENV`, `BASH_ENV`, `CDPATH`, `IFS` or `PS4`.
- A case's control must pass before any of its slips run.
- A case that runs docker, podman, npm, npx, yarn, pnpm or gh must say `care: yes`. Care cases run
  only with `--allow-care`; on Linux only inside a network namespace. CI never runs them.
- On Linux each run gets a user, network and process namespace, where the kernel allows it: no
  network, and every process the program left behind ends with it.
- Everything written to a results folder has your temporary folder replaced by `$TMPDIR`, the
  run's root by `$ROOT` and your home folder by `~`; `report` and `table` refuse a folder that
  still holds a home path or a temporary folder, in any letter case and inside base64 captures.
- `score` reads a results folder strictly: a bad record is an error with its line number, never a
  crash.

slipcatch itself has no network code and no telemetry, and depends on nothing outside Go's
standard library.

## What is not protected

**On macOS there is no sandbox.** Tools run with your network and your file-system permissions. A
tool that opens an absolute path reaches it. A child process that calls `setsid` outlives the run.
The guards keep cases and slips from naming harmful arguments; they do not contain a tool, or a
script in a fixture, that does harm on its own. On Linux the network namespace cuts the network,
not the file system. [docs/safety.md](docs/safety.md#what-is-not-protected) has the full list.

## What counts as a vulnerability

Examples: a way to make slipcatch run anything from a results folder (a stored edit, argv or fix
text, with or without `--rerun`); a slip or a fix that names
a program, path or URL a case could not name; a slip that removes, edits or moves a protected
token, or truncates an option; a case that passes lint and runs a never-run program directly (by
name or through a link), or runs a care program without `care: yes`; an `env` line that passes
lint and changes how the wrapper shell runs; a run that sees the real `HOME` or inherits the
caller's environment; a slip or a fix rerun that writes outside its run's root through slipcatch
itself; a care case that runs without `--allow-care`, or on Linux without a namespace; a results
folder that keeps a home path after `report` accepts it; a results folder that makes `score` crash;
output from a tool that makes slipcatch hang or use memory out of proportion to the capture cap.

Not a vulnerability: a case that does harm through `sh -c`, a tool's own scripting, an alias, or a
script in its fixture. The case author is trusted; such a case is a bad case.

A score that is wrong is a bug, not a vulnerability: report it with the "Bad score" issue form. A
case that is unsafe as written is a bug in the case; report it the same way, or privately if it
has been merged and could do harm.
