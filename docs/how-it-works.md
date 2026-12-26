# How it works

## What a slip is

A slip is one small, realistic mistake in a command that works. A case names the command and, if
it reads a file, the file. slipcatch makes ten kinds of slip:

- **in the arguments:** a swapped pair of letters in a long option (`--sort-keys` to
  `--osrt-keys`) or in the subcommand, a dropped option value, a dropped operand, two arguments
  swapped;
- **in an input file:** a dropped `)`, `]` or `}`, a dropped `(`, `[` or `{`, a dropped `,` or
  `;`, a dropped quote, two words swapped.

It never cuts an option short (git and Python's argparse take `--forc` as `--force`), never touches
`--dry-run`, `-n`, `--` and other protected tokens, and checks every slipped command again against
the never-run list. Each slip is listed, with its place, before anything runs:

```console
$ bin/slipcatch slips cases/jq.cases
jq-args	flag-typo@1:2	argv[1]	"--sort-keys" -> "--osrt-keys"
...
slipcatch: 73 slips in 4 cases (seed 1, max 20), fingerprint sha256:916c2397d995f0069b2b7897e63ff7f2d79d7be0bc97f4a34f71ffdd2b33ede6
```

and what jq said back, in a real run on macOS:

```text
jq: Unknown option --osrt-keys
Use jq --help for help with command-line options,
or see the jq manpage, or online docs  at https://jqlang.github.io/jq
```

It refused the slip, on stderr, and named the bad option in the first line. It did not say
`--sort-keys`. That is what the scores below pick apart.

## The scores, in plain words

Each slip runs twice, once with stdout and stderr apart and once together, as an agent sees them.
The **head** is the first 200 bytes of the combined output.

**Mechanical scores** are fixed procedures over bytes, exit statuses and patterns. Anyone can
recompute S1 to S4 and S6 to S8 from the stored runs without running anything. S5 needs the tool:
`score DIR --rerun CASES` builds each slip again from your own case files, runs it again with the
same tool binary, and tests only the fixes in that fresh message.

| | Score | Asks |
| --- | --- | --- |
| S1 | Refused | Did the exit status differ from the clean run's? At the same status, a slip that writes an error to stderr where the clean run wrote nothing, and changes stdout, also counts as refused. A slip that runs as if nothing were wrong is an **accepted slip**, a finding of its own |
| S2 | Error on stderr | Did the error go to stderr and leave stdout alone? |
| S3 | Names the slip | Does the head name the bad token, or the file? |
| S4 | Place distance | How far is the line and column the tool reports from where the slip was planted? |
| S5 | Fix round trip | Does the tool suggest a fix, and does the fix work when slipcatch applies it and runs again? |
| S6 | Quoted input | When the message quotes a line of the input, is it the input byte for byte? |
| S7 | Last line agrees | Does the last line agree with the exit status (no "done" after a failure)? |
| S8 | Noise first | How many bytes come before the message itself? |

**One judged score**, kept apart:

| | Score | Asks |
| --- | --- | --- |
| J1 | Says what to write | Does the head name the error, its place and the text to put there? Judged by fixed word lists and patterns, with a version. **Not yet checked against human labels**, and never part of the headline |

J1 can be wrong. In the demo, greet 1.1 answers a swapped pair with
`greet: missing value for --name; write it right after the option, as in: --name Ada`, a fix that
works, and J1 v1 still judges that it "does not say what to write", because for a swap it looks for
the two words in their first order (`Ada --lang`).

The **headline** per tool is four mechanical shares with 95% intervals: refused, on stderr, named
or placed near the slip, and fix passes. "Near" means the head names the bad token (an argument
slip) or gives a place within 1 line of the planted one (a file slip); a place further away is
counted apart as **placed far**. Refused means the exit status differs from the clean run's, or
it is the same but the slip wrote an error to stderr where the clean run wrote nothing and changed
stdout. J1 sits beside the headline as "rule v1, any distance": its "places the slip" part counts a place in
the head at any distance.
[docs/scores.md](scores.md) defines each score with a real example;
[docs/method.md](method.md) says how runs are made and where the method stops.
