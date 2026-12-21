# Writing slipcatch cases

A case is one command of the tool that works. slipcatch plants slips in it, one at a time, and
runs each slipped copy. So the case decides what can run: a safe case gives only safe slips. This
page covers the format, the slips, and the checks that keep a case safe. `docs/cases.md` in the
repository is the full reference.

## The format

A case file is `cases/<tool>.cases`. Each case starts with `== ID` and holds `key: value` lines.
Blank lines go between cases; a line that starts with `#` is a comment, inside a case too. An ID is
lowercase letters and digits in words joined by single hyphens, at most 64 bytes, and unique
across every file in one run.

```text
# jq: a filter over a JSON fixture.

== jq-args
tool: jq
argv: ["jq", "--sort-keys", "--indent", "1", ".items | map(.name)", "data.json"]
files: jq-data
takes-value: --indent
slips: flag-typo missing-value missing-operand swap
version: ["jq", "--version"]
```

| Key | How many | Value |
| --- | --- | --- |
| `tool` | 1, required | The tool's name in the table: one lowercase word, such as `jq` |
| `argv` | 1, required | The command as a JSON list of strings. `argv[0]` is the `tool`, without a folder, found on PATH. No token may reach outside the run: see "Paths and URLs in argv" |
| `version` | 1, required | The JSON argv that prints the version. It starts with `argv[0]` or a program from `needs` |
| `files` | 0-1 | A folder under `files/` beside the case file, copied into the run's `work/` folder for every run. Plain files and folders only, no links, and none of the names in "Fixtures" below |
| `slip-file` | 0-1 | A file inside that folder whose bytes get the file slips. Needs `files` |
| `expect` | 0-1 | The exit status of the unchanged command, 0 to 255. Default 0 |
| `control-stderr` | 0-1 | `empty` (default): the unchanged command must write nothing to stderr. `any`: it may |
| `subcommand` | 0-1 | The argv index of the subcommand, such as `1` for `git diff`. Enables `subcommand-typo` |
| `takes-value` | any | Options in argv that take a value, space-separated. Enables `missing-value` for them |
| `protect` | any | More tokens that no slip may edit, drop or move, besides the built-in ones below |
| `slips` | 0-1 | The slip kinds to plant, space-separated. Default: every kind that applies |
| `may-try` | any | Tokens a suggested fix may put in place of a slipped token, besides the original. See "Fix round trip" |
| `needs` | any | Other programs the command needs on PATH |
| `os` | 0-1 | `darwin`, `linux` or `any` (default) |
| `care` | 0-1 | `yes` for a tool with network, daemon or account hazards; required when `argv[0]` or `needs` is docker, podman, npm, npx, yarn, pnpm or gh. Such a case runs only with `--allow-care` |
| `env` | any | One `NAME=VALUE` to add to the run's environment, from a short allowlist, such as `DOCKER_HOST=unix://$ROOT/no-such.sock`. See "Environment" below |

Keys marked "any" may be written on several lines. A fixture folder lives at
`cases/files/<name>/`; the program runs inside the copy of it, so argv names its files with plain
relative paths such as `data.json`.

## The slips

Argument slips change argv:

| Kind | What it does | Needs |
| --- | --- | --- |
| `flag-typo` | Swaps two adjacent letters inside a `--long` option: `--sort-keys` becomes `--osrt-keys`. Never cuts a letter off | A `--long` option in argv |
| `subcommand-typo` | Swaps two adjacent letters of the subcommand: `diff` becomes `dfif` | `subcommand` |
| `missing-value` | Drops the value after an option: `--indent 1` becomes `--indent`, and `--opt=value` becomes `--opt`. Not when the token that would become the value is protected or is the last one in argv | `takes-value` |
| `missing-operand` | Drops the last operand, such as the input file | An operand |
| `swap` | Swaps two adjacent argv tokens. Never moves `argv[0]`, never crosses `--`, never moves a protected token or a care tool's subcommand | Two tokens after `argv[0]` |

File slips change the bytes of `slip-file`, at a place recorded as line and column:

| Kind | Deletes or changes |
| --- | --- |
| `drop-close` | One `)`, `]` or `}` |
| `drop-open` | One `(`, `[` or `{` |
| `drop-separator` | One `,` or `;` |
| `drop-quote` | One `"` or `'` |
| `swap-tokens` | Two adjacent words of a line change places: `"items": [` becomes `[ "items":` |

A case gets at most `--max` slips (default 20), picked with `--seed` (default 1) from all the
places. The same seed and max give the same slips on every machine; `slipcatch slips` prints them
and a fingerprint.

## Keeping a case safe

A case file is code. slipcatch runs what it says, and runs every slip of it, and its checks are a
list of known hazards, not a sandbox: a case can still run a script in its fixture, a git alias,
awk's `system()` or perl's `unlink`, and lint will not stop it. So the person who writes a case is trusted, and a
case file from someone else is shown to the user before it runs. Check the case, not only the
command you meant:

1. The command must work offline and change nothing outside its own folder. Prefer commands that
   only read and check: a dry run, `--check`, `lint`, `fmt --check`, `--stat`, a parse of a fixture.
2. Never a command that deploys, publishes, pushes, installs, deletes, sends or logs in, even as a
   dry run, since a slip can drop the option that made it dry. If a slip could turn the command
   into one of these, the case is wrong.
3. Protect what keeps it safe. `--dry-run`, `--check`, `--offline`, `-n`, `-i`, `--` and every
   `--no-*` option are protected already: no slip edits, drops or moves them, and no slip drops
   their value. Add your own with `protect`, for example `protect: --local` for an option without
   which the command would reach a server.
4. Name every program it runs: `argv[0]` and `needs`. The child's PATH holds only their folders
   and `/usr/bin:/bin`.
5. Mark `care: yes` for any tool that can reach a network, a daemon or an account. Lint requires
   it for docker, podman, npm, npx, yarn, pnpm and gh. Care cases run only with `--allow-care`,
   which the user gives, not you.
6. Run `slipcatch lint` and read `slipcatch slips` before the first `run`. Read every slipped
   argv as a command that will really run.
7. On macOS there is no network sandbox. A fake HOME and a fresh folder do not stop a tool that
   opens an absolute path it builds itself or a connection; only the choice of command does.

What slipcatch refuses, whatever a case says. It checks the name in argv in any letter case, also
as `gnurm` or `uu-rm` (and as `grm` where it is the program itself), and it checks every file name
on the way to the real file behind it, so a link named `erase` that points to `rm` is refused too:

- Programs it never runs: `rm mv cp chmod chown dd sudo su doas brew apt apt-get yum dnf pacman
  kubectl terraform tofu ssh scp sftp rsync wget nc ncat telnet npx yarn pnpm pipx pip3 gem`.
  Such a name anywhere in argv, `needs` or `version` rejects the case, and so does `python -m pip`.
- Tokens it never runs with git, npm, cargo, pip, uv, docker and gh: `push fetch pull clone
  publish install exec`; for docker also `run build rm`; for npm also every command that installs,
  removes, links or runs a package, with the short forms npm accepts (`i`, `ci`, `x`, `rm`,
  `update` and others).

### Paths and URLs in argv

`argv[0]` must be the case's `tool`, and no argv token may name a program that runs another
program: `env xargs nice nohup timeout sudo doas command exec time stdbuf chroot`.

An argv or version token may not reach outside the run: no absolute path (`/dev/null` included),
no leading `~`, no `..` path element, and no URL. That holds for a path attached to an option or
a separator too: the value of `--opt=value`, of a short option such as `-L/etc`, and text after
`=`, `@`, `:` or `,` (`@/etc/passwd`, `-Wl,-rpath,/x`). The one exception is a `file:` URL under
the run's root, written with `$ROOT`, which the runner replaces at run time; `cases/curl.cases`
uses `file://$ROOT/work/page.html`. Lint said, for four cases:

```text
cases/r3.cases:3: case jq-tilde: change argv: the argv token "~/notes.json" starts with ~; the run's HOME is $ROOT/home [E-CASE-ARGV]
cases/r3.cases:8: case jq-up: change argv: the argv token "../up.json" has a .. path element; keep paths inside the run's work folder [E-CASE-ARGV]
cases/r3.cases:13: case jq-url: change argv: the argv token "https://example.com/a.json" is a URL; a case may not name a network address [E-CASE-ARGV]
cases/r3.cases:18: case jq-devnull: change argv: the argv token "/dev/null" is an absolute path; use a path inside the run's work folder [E-CASE-ARGV]
slipcatch: 4 problems in 5 cases; each line says what to write instead
```

The fifth case in that file, `curl --silent file://$ROOT/work/a.txt`, passed.

A token that looks like a network address needs `care: yes`: `user@host:path`, `host:path` with
a dotted host, an IP address, `localhost`, a dotted name that ends in a known top-level domain
(`example.com`, but not `run.sh` or `notes.md`), and `--url`, `--proxy`, `--connect-to`,
`--resolve` or curl's `-x`. Another case file gave:

```text
cases/r4.cases:3: case jq-tool: make argv[0] the case's tool "jq"; it is "gojq" [E-CASE-PROGRAM]
cases/r4.cases:9: case jq-wrap: change argv: the argv token "timeout" names a program that runs another program [E-CASE-ARGV]
cases/r4.cases:15: case jq-attached: change argv: the argv token "-L/etc" is an absolute path; use a path inside the run's work folder [E-CASE-ARGV]
cases/r4.cases:20: case jq-at: change argv: the argv token "@/etc/passwd" holds an absolute or ~ path after "@"; use a path inside the run's work folder [E-CASE-ARGV]
cases/r4.cases:25: case jq-host: change argv or add "care: yes": the argv token "example.com" looks like a host name; a case without "care: yes" may not name a network address [E-CASE-ARGV]
cases/r4.cases:30: case jq-scp: change argv or add "care: yes": the argv token "me@build:repo" looks like user@host:path; a case without "care: yes" may not name a network address [E-CASE-ARGV]
cases/r4.cases:35: case jq-ip: change argv or add "care: yes": the argv token "10.0.0.1" looks like an IP address; a case without "care: yes" may not name a network address [E-CASE-ARGV]
```

The runner checks each slipped argv, and each fix it tries, by the same rules before it runs;
one that breaks them is `E-RUN-NEVER-RUN`.

### Fixtures

A fixture may not hold a file or folder named `.git`, `.hg`, `.svn`, `.npmrc`, `.gitconfig`,
`.netrc`, `.ssh` or `.env`, in any letter case and at any depth, nor a folder that holds both
`HEAD` and `config`, which git reads as a bare repository. Tools read these as settings,
credentials or a repository, so a fixture could run code through them. The same file gave:

```text
cases/r4.cases:41: case jq-bare: remove HEAD or config from repo: a folder that holds both is read as a bare git repository [E-CASE-FILES]
cases/r4.cases:47: case jq-dotgit: remove .GIT from the fixture: a fixture may not hold .git, .hg, .svn, .npmrc, .gitconfig, .netrc, .ssh, .env, in any letter case, which tools read as settings, credentials or a repository [E-CASE-FILES]
```

A script in the fixture is allowed, and the tool may run it. Read it as part of the case.

What every run gets: a fresh root with `work/` (the copy of `files`), `home/` and `tmp/`, removed
afterwards; HOME and TMPDIR inside it; standard input from `/dev/null`; a fixed environment with
`LC_ALL=C`, `TERM=dumb`, `NO_COLOR=1`, no global or system git configuration, no git search
above the root and no bare repository unless named, offline settings for Go, Cargo, npm and pip, and telemetry, update checks and
npm's fund and audit calls turned off (`DO_NOT_TRACK=1` and others); 20 seconds of wall time and
of CPU time, a limit on the size of each file it writes, 64 MiB for the whole root (over it, the
run is `E-RUN-LIMIT`), and 1 MiB of output kept per stream. On Linux, when the kernel allows it,
runs get no network and their own process space, so nothing they start outlives them. On macOS a
process that leaves its session can outlive the run. `docs/safety.md` lists every guard and its
test.

## Environment

Nothing from your shell reaches a run. When a tool needs a variable to stay offline, add it with
`env`, one `NAME=VALUE` per line. `env` adds; it never changes a variable slipcatch sets. Only
these names are allowed: `DOCKER_HOST`, `DOCKER_CONFIG`, `DOCKER_CONTEXT`, `GH_HOST`,
`GH_CONFIG_DIR`, and `GH_TOKEN` with an empty value. The docker cases point docker at a socket
that does not exist, so no daemon is reached:

```text
env: DOCKER_HOST=unix://$ROOT/no-such.sock
```

The rules for values, which lint checks and the runner checks again:

- `$ROOT`, the run's root folder, is the only `$` a value may hold. No backtick, `$(`, `;`, `|`,
  `&` or line break: a value is data, never shell text.
- No path under a home or temp folder (`/Users/`, `/home/`, `/var/folders/`, `/private/`, in any
  letter case) unless it is under `$ROOT`, and no leading `~`.
- `DOCKER_CONFIG` and `GH_CONFIG_DIR` are empty, `$ROOT`, or a folder under `$ROOT` with no `..`.
- No URL other than `unix://`, unless its host ends in `.invalid`. `GH_HOST` holds `localhost` or a
  name that ends in `.invalid`, which never resolves, as in `GH_HOST=no-such-host.invalid`. It
  must be a plain host name (letters, digits, dots and inner hyphens, with an optional `:port`):
  `evil.example/x.invalid` is refused.

A case with six wrong lines gave:

```text
cases/r3.cases:5: case jq-env: remove env HOME: slipcatch already sets it for every run (or the shell does), and a case may add variables but never change those [E-CASE-ENV]
cases/r3.cases:6: case jq-env: remove env NODE_OPTIONS: a case may set only DOCKER_HOST, DOCKER_CONFIG, DOCKER_CONTEXT, GH_HOST, GH_CONFIG_DIR, GH_TOKEN [E-CASE-ENV]
cases/r3.cases:7: case jq-env: write env GH_TOKEN= with an empty value; a case never holds a real token [E-CASE-ENV-VALUE]
cases/r3.cases:8: case jq-env: give env GH_HOST a host that ends in .invalid, or localhost; "github.com" could resolve [E-CASE-ENV-VALUE]
cases/r3.cases:9: case jq-env: write env DOCKER_CONFIG without ";"; a value is data, never shell text [E-CASE-ENV-VALUE]
cases/r3.cases:10: case jq-env: write env DOCKER_CONTEXT without the path "/Users/"; a case must not reach this machine's home or temp folders, so use $ROOT [E-CASE-ENV-VALUE]
slipcatch: 6 problems in 1 case; each line says what to write instead
```

## The control

Before any slip, slipcatch runs the unchanged command twice: once with stdout and stderr apart,
once merged, as an agent sees it. The control passes when its exit status equals `expect`, its
stderr is empty (unless `control-stderr: any`), both runs give the same number of bytes, and the
output stays under the cap. Otherwise every slip of the case is "could not tell"
(`E-RUN-CONTROL`) and nothing else runs.

When a control fails, run the argv by hand in an empty folder with the fixture copied in. Common
causes: the command needs a file that is not in the fixture; it exits non-zero on success (set
`expect`, as `git diff --no-index` needs `expect: 1`); it prints a warning on every run (set
`control-stderr: any`); its output holds a time or a random name (choose another command).

## Fix round trip (S5)

When a message suggests a fix ("did you mean --sort-keys?"), slipcatch can try it. For a file
slip, it applies the suggestion to the file and reruns. For an argument slip, it reruns only when
the suggested token is the original one or is listed in `may-try`; any other suggestion is
recorded as "candidate not run", since running a tool's free-text advice could reach an unsafe
option. List in `may-try` only tokens that are safe in this argv.

`run` tries these fixes. `slipcatch score DIR` runs nothing, so it leaves them `?` "not rerun";
`slipcatch score DIR --rerun CASES` makes each slip again from CASES and its fixtures, runs it
again, and takes fixes only from that fresh message. A slip that differs from the one CASES makes,
or whose fresh message differs from the stored one, keeps S5 `?`. Nothing stored in a results
folder is ever run.

## Lint codes

`slipcatch lint` prints `FILE:LINE: case ID: what to write instead [CODE]` and exits 3 on any.

| Code | Means |
| --- | --- |
| `E-CASE-SYNTAX` | A line that is not `== ID`, `key: value`, a comment or blank |
| `E-CASE-ID`, `E-CASE-DUP-ID` | A bad ID, or one used twice |
| `E-CASE-KEY`, `E-CASE-ORPHAN`, `E-CASE-DUP-KEY` | An unknown key, a key before the first case, a single key written twice |
| `E-CASE-MISSING`, `E-CASE-EMPTY`, `E-CASE-SPACE` | A required key left out, an empty value, white space at a value's end |
| `E-CASE-CRLF`, `E-CASE-UTF8` | A carriage return, or bytes that are not UTF-8 |
| `E-CASE-TOOL`, `E-CASE-PROGRAM`, `E-CASE-VERSION` | A bad tool name, an `argv[0]` that is not the tool, or a bad version command |
| `E-CASE-ARGV` | An argv that is not a JSON list of strings, a wrapper program, a token that reaches outside the run, or one that looks like a network address in a case without `care: yes` (see "Paths and URLs in argv") |
| `E-CASE-NEVER-RUN` | A program or token on the never-run list. Remove the case; no key overrides the list |
| `E-CASE-PROTECTED` | `subcommand` or `takes-value` points at a protected token |
| `E-CASE-FILES`, `E-CASE-SLIP-FILE` | A fixture folder or slip file that is missing, outside its folder, holds a link, or holds a refused name or a bare repository (see "Fixtures") |
| `E-CASE-EXPECT`, `E-CASE-STDERR`, `E-CASE-OS` | A value out of range for that key |
| `E-CASE-CARE` | A `care` value other than `yes` or `no`, or a case for docker, podman, npm, npx, yarn, pnpm or gh without `care: yes` |
| `E-CASE-SUBCOMMAND`, `E-CASE-TAKES-VALUE` | An index or option that is not in argv, or not a word or option |
| `E-CASE-KIND` | An unknown slip kind, or one the case cannot apply (a file slip without `slip-file`) |
| `E-CASE-ENV`, `E-CASE-ENV-VALUE` | An `env` line that is not `NAME=VALUE`, sets a name twice, sets a name that is not on the allowlist, or holds a value that is not allowed (see "Environment") |

## Examples to copy

| For | Case |
| --- | --- |
| Argument slips with an option value | `jq-args` in `cases/jq.cases` |
| File slips in a JSON fixture | `jq-json` in `cases/jq.cases` |
| A subcommand and a control that exits 1 | `git-diff-stat` in `cases/git.cases` |
| File slips in a patch, with a subcommand | `git-apply-stat` in `cases/git.cases` |
| Protected `--no-index` and `--` | `git-grep-no-index` in `cases/git.cases` |
| A care case with `env` that keeps it offline | `cases/docker.cases`, `cases/gh.cases` |
| A `file:` URL inside the run, with `$ROOT` | `curl-file-url` in `cases/curl.cases` |
| A tool under work in the project | "A tool you can change" in `worked-example-jq.md` |
