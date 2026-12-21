# Case files

A case is one tool, one known-good invocation, and what its control run must give. A case file is
code: slipcatch runs what it names, and its author is trusted. Read a case, and its fixture, before
you run it ([safety.md](safety.md#the-trust-model)).

slipcatch plants slips in the invocation (argument slips) or in one input file (file slips), one
at a time, and runs each. This page is the format, every key, how slips are chosen, how to keep a case safe,
and the list of programs and tokens slipcatch never runs.

```sh
bin/slipcatch lint cases/            # check every case file; exit 3 on any problem
bin/slipcatch slips cases/jq.cases   # list the slips a run would make, and their fingerprint; runs nothing
bin/slipcatch doctor cases/          # find each case's programs and print their versions
```

## The format

Case files are `cases/<tool>.cases`, plain text, UTF-8, LF line ends. A file holds blocks:

```text
# jq: a filter over a JSON fixture.

== jq-json
tool: jq
argv: ["jq", ".items[0].name", "data.json"]
files: jq-data
slip-file: data.json
slips: drop-close drop-open drop-separator drop-quote swap-tokens
version: ["jq", "--version"]
```

- `== ID` starts a case: two equals signs, one space, the ID. An ID is lowercase letters and
  digits in words joined by single hyphens, at most 64 bytes. IDs are unique across every file
  read together.
- `key: value` sets a key. Keys start at the left edge. After the colon comes exactly one space;
  the value is the rest of the line, taken as written. White space at the end of a value is an
  error, not trimmed.
- A line that starts with `#` is a comment. Blank lines are ignored.
- A key before the first `== ID` is an error. So is an unknown key, or a single-valued key written
  twice.

## Keys

`tool`, `argv` and `version` are required. The others have the defaults shown.

| Key | Count | Value | Default |
| --- | --- | --- | --- |
| `tool` | 1 | the tool's name in the table: one lowercase word such as `git` or `jq` (letters, digits, `.`, `_`, `+`, `-`) | required |
| `argv` | 1 | a JSON list of strings, the command to run. `argv[0]` is the case's `tool`, a program name without a folder; it is found on `PATH` once, when the run starts. No token may name a wrapper program, reach outside the run, or, without `care: yes`, name a network address: see [argv tokens](#argv-tokens) | required |
| `files` | 0-1 | a fixture folder, `files/<name>` beside the case file. It is copied into `work/` for every run. It may hold only folders and plain files: no links, no special files, nothing named `.git`, `.hg`, `.svn`, `.npmrc`, `.gitconfig`, `.netrc`, `.ssh` or `.env` in any letter case at any depth, and no folder that holds both `HEAD` and `config` in any letter case, which git would read as a bare repository. The control record in `runs.jsonl` stores every fixture file, so a results folder publishes them | none |
| `slip-file` | 0-1 | a slash path inside `work/` (so inside the fixture) whose bytes get file slips. Needs `files` | none |
| `expect` | 0-1 | the control's exit status, 0 to 255 | `0` |
| `control-stderr` | 0-1 | `empty`: the control must write nothing to stderr. `any`: stderr is not checked | `empty` |
| `subcommand` | 0-1 | the argv index of the subcommand, 1 or more. It turns on `subcommand-typo`. It must name a word, not an option, and not a protected token | none |
| `takes-value` | 0-n | options that take a value, space-separated. It turns on `missing-value` for them. Each must appear in argv before any `--`, alone or as `--opt=value`, and must not be protected | none |
| `protect` | 0-n | extra tokens no slip may remove, edit or move, space-separated. Added to the built-in list below | none |
| `slips` | 0-1 | the slip kinds allowed, space-separated | every kind that applies |
| `may-try` | 0-n | argv tokens that a tool's suggested fix may put in place of a slipped token, besides the original. See [scores.md](scores.md#s5-fix-round-trip) | none |
| `needs` | 0-n | other programs the case needs on `PATH`, by name, space-separated | none |
| `os` | 0-1 | `darwin`, `linux` or `any`. On another system the case is skipped | `any` |
| `care` | 0-1 | `yes` marks a tool with network, daemon or account hazards. It runs only with `--allow-care`, and never in CI. Required for a case that runs docker, podman, npm, npx, yarn, pnpm or gh | `no` |
| `env` | 0-n | one `NAME=VALUE` added to the run's environment. See [the env key](#the-env-key) | none |
| `version` | 1 | a JSON list: the command that prints the tool's version. Its first item is `argv[0]` or a program from `needs`. The [argv token](#argv-tokens) rules apply to it too | required |

Keys marked 0-n may be written more than once; the values add up.

### argv tokens

`argv[0]` must be the case's `tool` (`E-CASE-PROGRAM`). No `argv` token may name a program that
runs another program: `env`, `xargs`, `nice`, `nohup`, `timeout`, `sudo`, `doas`, `command`,
`exec`, `time`, `stdbuf` or `chroot`. This holds anywhere in argv, so a bare word `env` or `time`
is refused even where the tool reads it as data (a jq filter `env`, say); options such as `--env`
are not words and are allowed. These names count as those of
[the never-run list](#the-never-run-list) do: in any letter case, behind `gnu` or `uu-` (`gnuenv`,
`uu-env`), and for `argv[0]` behind `g` too (`genv`).

No `argv` or `version` token, and no value of a `--name=value` token, may reach outside the run:

- no absolute path, `/dev/null` included: use a file in the fixture. This covers a path attached
  to a short option (`-o/x`, `-I~/x`) and text after `=`, `@`, `:` or `,` that starts with `/` or
  `~` (`@/etc/passwd`, `-Wl,-rpath,/x`);
- nothing that starts with `~`, and no `..` path element;
- no URL: `scheme://...`, `//host`, or `http:`, `https:`, `ssh:`, `git:`, `ftp:` with only a colon;
- a `file:` URL only under the run's root, written `file://$ROOT/work/...`. The runner puts the
  root in place of `$ROOT` when it runs the token; the record keeps `$ROOT`.

A case without `care: yes` may not name a network address either: no `user@host:path`, no
`host:path` whose host holds a dot, no IPv4 address, `[IPv6]` address or `localhost`, no dotted
name whose last part is a known top-level domain (`example.com`), and no `--url`, `--proxy`,
`--preproxy`, `--connect-to` or `--resolve`, nor curl's `-x`. The `host:path` rule is broad on
purpose: `file.txt:3` and `a.sh:3` are refused too, so give a line number some other way.

`lint` refuses such a token with `E-CASE-ARGV`; a slip or a fix that would make one is refused
when it would run (`E-RUN-NEVER-RUN`). A token such as `1..3` or `.a | ..` is not a path element
and is allowed.

### The env key

Every run gets a fixed environment that inherits nothing ([safety.md](safety.md), guard 9). A case
may add a few variables with `env`, one `NAME=VALUE` per line, for a tool that needs one to stay
local. The shipped docker and gh cases use:

```text
env: DOCKER_HOST=unix://$ROOT/no-such.sock
env: GH_HOST=no-such-host.invalid
```

The rules, checked by `lint` and again by the runner, which drops a line that breaks them:

- **Names are an allowlist:** `DOCKER_HOST`, `DOCKER_CONFIG`, `DOCKER_CONTEXT`, `GH_HOST`,
  `GH_CONFIG_DIR` and `GH_TOKEN`. Any other name is refused (`E-CASE-ENV`), the built-in ones
  first among them. Names are compared without regard to letter case, and a case sets each name
  once.
- **`GH_TOKEN` may only be empty.** A case never holds a real token.
- **`DOCKER_CONFIG` and `GH_CONFIG_DIR` stay in the run:** empty, `$ROOT`, or `$ROOT/...` with no
  `..` element (`E-CASE-ENV-VALUE`).
- **A value is data, never shell text.** It may not hold a backtick, `$(`, `;`, `|`, `&` or a line
  break, nor any `$` other than `$ROOT`, the run's root folder (`E-CASE-ENV-VALUE`).
- **A value stays inside the run.** It may not start with `~`, or hold `/Users` or `/home` as a
  path element, `/var/folders` or `/private/`, in any letter case, except under `$ROOT`
  (`$ROOT/home/gh` is fine) (`E-CASE-ENV-VALUE`).
- **A value reaches no network host.** A URL must be `unix://`, or have a host that ends in
  `.invalid`, which never resolves; a scheme-less `//host` is refused. A variable whose name ends
  in `HOST` and holds a bare host must name `localhost` or a host that ends in `.invalid`, written
  as a plain host name: letters, digits, dots and inner hyphens, with an optional `:port`. So
  `evil.example/x.invalid` is refused although it ends in `.invalid`, because a tool may read its
  host as `evil.example` (`E-CASE-ENV-VALUE`).

Whatever a case says, the wrapper shell never gets `SHELLOPTS`, `BASHOPTS`, `ENV`, `BASH_ENV`,
`CDPATH`, `IFS` or `PS4`. The record stores the whole environment, the case's lines included, with
the root written as `$ROOT`.

### Problem codes

`slipcatch lint` prints one line per problem: file, line, case, what to write instead, and a code
in brackets. It exits 3 on any problem. `slips`, `run` and `doctor` refuse case files with problems
in the same way, before they run anything. The codes are stable:

| Code | What is wrong |
| --- | --- |
| `E-CASE-SYNTAX` | a line that is not a header, a key or a comment |
| `E-CASE-ID` | an ID that breaks the ID rule |
| `E-CASE-DUP-ID` | an ID used twice |
| `E-CASE-KEY` | an unknown key |
| `E-CASE-ORPHAN` | a key before the first case |
| `E-CASE-DUP-KEY` | a single-valued key written twice |
| `E-CASE-MISSING` | `tool`, `argv` or `version` left out |
| `E-CASE-EMPTY` | an empty value |
| `E-CASE-SPACE` | white space at the end of a value |
| `E-CASE-CRLF` | carriage returns in the file |
| `E-CASE-UTF8` | bytes that are not UTF-8 |
| `E-CASE-TOOL` | a tool name that is not one lowercase word |
| `E-CASE-ARGV` | `argv` that is not a non-empty JSON list of strings, or an `argv` or `version` token that names a wrapper program, reaches outside the run, or names a network address without `care: yes` ([argv tokens](#argv-tokens)) |
| `E-CASE-PROGRAM` | `argv[0]` or a `needs` value that is not a bare program name, or an `argv[0]` that is not the case's `tool` |
| `E-CASE-NEVER-RUN` | a program or token on the [never-run list](#the-never-run-list) |
| `E-CASE-PROTECTED` | `subcommand` or `takes-value` points a slip at a protected token |
| `E-CASE-FILES` | a fixture folder that is missing, outside `files/`, or holds a link, a special file, one of the refused names (`.git`, `.hg`, `.svn`, `.npmrc`, `.gitconfig`, `.netrc`, `.ssh`, `.env`, in any letter case), or a folder that holds both `HEAD` and `config` |
| `E-CASE-SLIP-FILE` | a `slip-file` that is missing, not a plain file, or set without `files` |
| `E-CASE-EXPECT` | an `expect` that is not 0 to 255 |
| `E-CASE-STDERR` | a `control-stderr` other than `empty` or `any` |
| `E-CASE-SUBCOMMAND` | a `subcommand` index that does not name a word in argv |
| `E-CASE-TAKES-VALUE` | a `takes-value` entry that is not an option in argv |
| `E-CASE-KIND` | an unknown slip kind, or one that cannot apply to this case |
| `E-CASE-OS` | a bad `os` value |
| `E-CASE-CARE` | a `care` value other than `yes` or `no`, or a case that runs docker, podman, npm, npx, yarn, pnpm or gh without `care: yes` |
| `E-CASE-VERSION` | a `version` that is not a JSON list starting with a declared program |
| `E-CASE-ENV` | an `env` line that is not `NAME=VALUE`, sets a name twice, or sets a name that is not on the allowlist |
| `E-CASE-ENV-VALUE` | an `env` value with shell text, a `$` other than `$ROOT`, a leading `~`, a home or temporary path, a network host, a non-empty `GH_TOKEN`, or a `DOCKER_CONFIG` or `GH_CONFIG_DIR` outside `$ROOT` |

A test fails if a new code is added without a test for it.

## The slips

Two families and ten kinds. There are no adapters for single tools: every case gets the same
kinds, limited by what its keys declare.

### Argument slips, on argv

| Kind | Edit | Where it applies |
| --- | --- | --- |
| `flag-typo` | swap two adjacent ASCII letters in a long option's name (`--sort-keys` to `--osrt-keys`) | tokens before `--` that start with `--`, are at least 4 bytes, are not protected, and are not the value of a `takes-value` option. In `--name=value` only the name is edited. Single-dash options (`-name`) are not edited |
| `subcommand-typo` | swap two adjacent ASCII letters of `argv[subcommand]` | only with `subcommand` set |
| `missing-value` | drop the value after an option in `takes-value` (`--indent 1` to `--indent`); `--opt=value` becomes `--opt` | only for options in `takes-value`. Never when the value is protected or is `--`, and never when the token after the value is protected or is the last token in argv, since that token would become the option's value. When the value is itself the last token, the slip is made |
| `missing-operand` | drop the last operand | operands are words that are not options, not the subcommand and not the value of a `takes-value` option; every word after `--` is an operand. Not when that word is protected |
| `swap` | swap two adjacent argv tokens | never `argv[0]`, never a protected token (so never across `--`), never two equal tokens; in a `care` case the subcommand never moves |

A typo never changes a token's length, so no slip truncates an option. This matters: git and
Python's argparse accept a unique prefix of a long option as the full option, so a cut-down
`--forc` could act as `--force`.

### File slips, on the bytes of `slip-file`

| Kind | Edit |
| --- | --- |
| `drop-close` | delete one `)`, `]` or `}` |
| `drop-open` | delete one `(`, `[` or `{` |
| `drop-separator` | delete one `,` or `;` |
| `drop-quote` | delete one `"` or `'` |
| `swap-tokens` | swap two adjacent tokens that are separated by exactly one space on the same line |

A file slip keeps argv as it is and changes only the copy of the file inside the run's `work/`
folder. The fixture itself is never written.

### IDs, places and sampling

Each slip has an ID that is unique in its case: `kind@ARG` or `kind@ARG:LETTER` for argument slips
(the argv index, and the 0-based byte offset of the first swapped letter), `kind@LINE:COL` for file
slips. A file slip's place is recorded as the file, the line, the column in bytes and in
characters (all 1-based), and the 0-based byte offset.

Slips are listed in a fixed order: the argument kinds, then the file kinds, in the order of the
tables above; inside a kind by argv index and letter, or by byte offset. A slip whose result equals
the original is left out.

When a case has more slips than `--max` (default 20), slipcatch keeps `--max` of them: it ranks each
slip by the SHA-256 of the seed (`--seed`, default 1), the case ID and the slip ID, keeps the lowest,
and puts them back in the fixed order. The choice for one case does not depend on any other case,
on the Go version or on the order of the files. The fingerprint is the SHA-256 of the sampled
slips, one JSON line each. `slipcatch slips` prints the sampled list and the fingerprint, and runs
nothing; `slipcatch run` with the same `--max` and `--seed` runs exactly that list.

A real listing, from the jq cases in this repository (first lines and the last line):

```console
$ bin/slipcatch slips cases/jq.cases
jq-args	flag-typo@1:2	argv[1]	"--sort-keys" -> "--osrt-keys"
jq-args	flag-typo@1:3	argv[1]	"--sort-keys" -> "--srot-keys"
...
jq-args	missing-value@3	argv[3]	"1" -> ""
jq-args	missing-operand@5	argv[5]	"data.json" -> ""
jq-args	swap@1	argv[1]	"--sort-keys --indent" -> "--indent --sort-keys"
...
jq-json	drop-separator@4:20	data.json:4:20	"," -> ""
...
slipcatch: 73 slips in 4 cases (seed 1, max 20), fingerprint sha256:916c2397d995f0069b2b7897e63ff7f2d79d7be0bc97f4a34f71ffdd2b33ede6
```

## Protected tokens

No slip removes, edits or moves a protected token, and `missing-value` never drops the value of a
protected option. The built-in list:

- `-n`, `--dry-run`, `--check`, `--offline`, `--`, `-i`
- every option that starts with `--no-`
- `--name=value` when `--name` is protected

A case adds its own with `protect`. Cases cannot take a token off the built-in list. Before every
slip runs, a second check (`slip.Verify`) looks at the slipped argv again: the program is
unchanged, every protected token is still there, unchanged and in its place, and a typo kept the
token's length. A slip that fails the check is recorded as "could not tell" (`E-RUN-PROTECTED`)
and does not run.

## The never-run list

The never-run list is a **denylist of known hazards**, not a sandbox. It stops what it names; a case
that runs `sh -c`, a git alias, awk's `system()` or a script in its fixture can still do anything
those can, which is why the case author is trusted and a case must be read before it runs. A case
cannot override the list.

- **Programs:** `rm mv cp chmod chown dd sudo su doas brew apt apt-get yum dnf pacman kubectl
  terraform tofu ssh scp sftp rsync wget nc ncat telnet npx yarn pnpm pipx pip3 gem`. A case is
  refused when `argv[0]`, a `needs` program, or any argv token that is not an option names one of
  them (so `xargs rm` is refused, and so is a plain word `su`). A name counts in any letter case
  (macOS finds `RM` where `rm` is) and behind the prefixes under which packages install the same
  programs a second time: `gnu` (Ubuntu 26.04, as in `gnurm`) and `uu-` (uutils, as in `uu-rm`)
  anywhere in argv, and Homebrew's `g` (as in `grm`) only where the name is a program's
  (`argv[0]`, `needs`, the first item of `version`), because among other arguments `gcp` or `gdd`
  may be an ordinary word. When the run starts, every file name on the way from each program to
  its real file is checked too, link by link and behind all three prefixes, so a link named
  `erase` that points to `rm` is refused (`E-RUN-NEVER-RUN`), also where `rm` is itself a link to
  a file named `gnurm`. A link to a wrapper program such as `env` is refused in the same way when
  it is `argv[0]` or the first item of `version`.
- **Tokens:** `push fetch pull clone publish install exec` with `git`, `npm`, `cargo`, `pip`, `uv`,
  `docker` and `gh`; also `run`, `build` and `rm` with `docker`; and with `npm`, its commands
  that install, remove, link or run packages, with the aliases npm itself accepts: `i in ins inst
  insta instal isnt isnta isntal isntall add ci ic cit clean-install install-test
  install-ci-test it x up update udpate upgrade un uninstall unlink remove rm r link ln rebuild
  rb`.
- **`python3 -m pip`**, and `-mpip`, with any program whose name starts with `python`.

The token rules and the `python` rule go by the name in `argv[0]`, in any letter case (`GIT push`
is refused as `git push` is). They do not follow links: a link under another name to `git` is not
judged by them.
- **Tokens that reach outside the run**, as [argv tokens](#argv-tokens) describes.

`lint` refuses such a case with `E-CASE-NEVER-RUN` (or `E-CASE-ARGV` for a token that reaches
outside). `run` checks the case's argv and version command again before anything runs, and every
slipped argv and every fix before it runs (`E-RUN-NEVER-RUN`).

### Care programs

A case that runs `docker`, `podman`, `npm`, `npx`, `yarn`, `pnpm` or `gh`, as `argv[0]` or in
`needs`, in any letter case, must say `care: yes` (`E-CASE-CARE`). Lint reads the names the case
declares. When a run starts, the runner also checks every file name on the way to each program's
real file, and refuses a case without `care: yes` whose program is one of these under another
name (`E-RUN-CARE`). Care cases run only with `--allow-care` (`E-RUN-CARE`),
never in CI, and on Linux only with the network namespace (`E-RUN-NETNS`).

### Run codes

A slip that did not run, or could not be trusted, is "could not tell" with one of these codes:
`E-RUN-NOT-FOUND` (a program is missing), `E-RUN-CONTROL` (the control did not give what the case
expects), `E-RUN-NEVER-RUN` and `E-RUN-PROTECTED` (a guard refused the slip), `E-RUN-CARE` and
`E-RUN-NETNS` (a care case without `--allow-care`, or without a network namespace on Linux),
`E-RUN-SETUP` (the root, a fixture, the program or the run's limits could not be set up), and
`E-RUN-LIMIT` (the run's root folder held more than 64 MiB after the run).

### Results and table codes

`score`, `report`, `compare` and `table` read results folders as data and refuse a bad one with
exit 3:

| Code | What is wrong |
| --- | --- |
| `E-RESULT-READ` | a `scores.jsonl` line that is not valid: a tool name that is not one safe word, a missing case, slip ID or fingerprint, or a score other than pass, fail, n-a or `?` |
| `E-RESULT-PRIVATE` | a results folder, or a page made from it, that holds a private path such as a home folder |
| `E-TABLE-NO-RESULTS` | no results folder under the paths given to `table` |
| `E-TABLE-NO-SCORES` | a folder with `runs.jsonl` but no `scores.jsonl` |
| `E-TABLE-READ` | a results file that could not be read or decoded |
| `E-TABLE-TWICE` | two folders that hold the same tool on the same system |
| `E-TABLE-NAME` | a tool or system name that is not safe as a page name |

## Writing a safe case

1. **Pick an invocation that only reads, or writes only inside `work/`.** The program runs in
   `work/`, a copy of the fixture, with `HOME` and `TMPDIR` inside a throwaway root. It is not a
   sandbox: a path that leaves `work/` reaches the real file system. Use relative paths to fixture
   files, and never a network address; lint refuses absolute paths, `~`, `..`, URLs and network addresses in argv,
   but a script in the fixture can still name them, so read it.
2. **Run it by hand first** in a copy of the fixture, and check that it gives the exit status you
   will write in `expect` and nothing on stderr (or set `control-stderr: any` and say why in a
   comment).
3. **Think about where each slip can land.** A typo can turn into another real option. A swap can
   turn an option's value into an operand. A dropped operand can make the tool read stdin (it reads
   `/dev/null`) or work on the current folder. If one of these could write, delete or reach the
   network, `protect` the token, or narrow `slips`.
4. **Declare what the tool takes**: `takes-value` and `subcommand` from the tool's own `--help` or
   manual, never guessed. A wrong `takes-value` makes `missing-value` and `missing-operand` land on
   the wrong word.
5. **Keep fixtures small and real**: 5 to 30 lines with real structure, so file slips land on real
   brackets, separators and quotes.
6. **Mark network, daemon and account tools `care: yes`.** They run only with `--allow-care`. On
   Linux they also need the network namespace, or `run` refuses them (`E-RUN-NETNS`). On macOS
   nothing cuts the network: read [safety.md](safety.md#what-is-not-protected) before you run one.
7. **Check:** `bin/slipcatch lint FILE`, then `bin/slipcatch slips FILE` and read every line,
   then `bin/slipcatch run FILE --out DIR`. The control must pass.

A case whose control does not pass gives no scores: each of its slips is "could not tell"
(`E-RUN-CONTROL`). Do not loosen the case to get a pass; find out why the control fails. Inside
some sandboxes, for example, Apple's `/usr/bin` shims for git, python3, clang, make, perl and ruby
print "couldn't create cache file" on stderr, and the control rule rightly refuses the case there.
