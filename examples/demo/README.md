# Demo: score a tool's error messages, fix them, score them again

![The demo in a terminal: a made-up tool scored, then a fixed copy, then the two compared](../../docs/demo.gif)

From a fresh clone, this takes a few seconds once Go has its build cache:

```sh
git clone https://github.com/ravistakumar/slipcatch
cd slipcatch
make demo        # or: bash examples/demo/run.sh
```

You need Go and bash. The script builds slipcatch from the checkout (or uses the program named in
`SLIPCATCH`). It works in a temporary directory and deletes it at the end; `KEEP=1 make demo` keeps
it, so you can read the run folders, `scorecard.md`, `worst.md` and `rows.draft`. Nothing else is
touched, and nothing uses the network.

The full output is in [transcript.txt](transcript.txt). CI runs the demo on Linux and macOS and
fails when its output differs from that file (`make demo-check`).

## The tool it scores

`greet` is a made-up tool, a shell script that uses only shell built-ins, so it prints the same on
every system:

```sh
greet hello --name Ada --lang en    # prints: Hello, Ada!
```

There are two copies. [greet/greet](greet/greet) is version 1.0: on any mistake it prints
`Error: invalid input` on stdout and exits 1. [greet-fixed/greet](greet-fixed/greet) is version
1.1: each message goes to stderr, names the word that is wrong, and says what to write, as in
`greet: unknown option '--anme'; did you mean '--name'?`. The demo puts one copy or the other first
on PATH, so the same case runs against either.

## What each step shows

**Step 1: one slip, by hand.** greet 1.0 runs the known-good command, then the same command with
two letters of `--name` swapped. The message does not say what is wrong, and it is on stdout.

**Step 2: the case and its slips.** The case is the known-good command, which argument is the
subcommand, and which options take a value. `slipcatch slips` lists the 15 slips it plants (typos
in the options and the subcommand, dropped values, swapped neighbours) and runs nothing.

**Step 3: score greet 1.0.** `slipcatch run` runs the case unchanged first (the control), then each
slip in a fresh folder with an empty HOME. greet 1.0 refuses every slip, but its message never names
the slip, and nothing it says can be tried as a fix. `slipcatch report` writes the scorecard and the
worst messages; the demo prints the first entry of `worst.md`.

**Step 4: greet 1.1, scored again.** The same slip by hand, then the same run. Every slip is now
named on stderr, and for every typo greet's own "did you mean" text, put back into the command and
run again, gives the control's output. The first entry of `worst.md` is now a swap: greet names
the word, but J1, which is judged by rule, finds no text that says what to write.

**Step 5: compare the two runs.** `slipcatch compare before after` prints each headline share
before and after, and exits 0. With the folders swapped and `--fail-on 5`, as if 1.1 were the old
version and 1.0 the new one, three shares drop by more than 5 points and it exits 1. That is how a
CI job can stop a release that makes the messages worse.

Every step runs live. The only line left out is the one `slipcatch run` prints about the network
sandbox on macOS (and on Linux when the kernel refuses a network namespace), because it differs
between systems.

## Next

- Write cases for your own tool: [docs/cases.md](../../docs/cases.md)
- What each score means: [docs/scores.md](../../docs/scores.md)
- How a run is kept apart from your machine: [docs/safety.md](../../docs/safety.md)
