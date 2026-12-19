#!/usr/bin/env bash
# Adapted from throwline's examples/demo/run.sh (Apache-2.0); see NOTICE.
#
# slipcatch demo: score a tool's error messages, make them better, and score them again.
#
# Run from anywhere inside the slipcatch checkout:
#
#     bash examples/demo/run.sh      (or: make demo)
#
# Needs Go and bash. It builds slipcatch from this checkout (or uses $SLIPCATCH if set), works in a
# temporary directory, and deletes it at the end unless KEEP=1. Nothing outside that directory is
# touched, and nothing uses the network. The output must stay the same as transcript.txt on macOS
# and Linux; scripts/demo-check.sh checks that, so run it after any change here and copy the new
# output into transcript.txt.
#
# The tool it scores is greet, a made-up shell script: greet/greet is version 1.0, with a poor
# error message; greet-fixed/greet is version 1.1, with better ones. Every step runs live.
set -euo pipefail

here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../.." && pwd)
work=$(mktemp -d "${TMPDIR:-/tmp}/slipcatch-demo.XXXXXX")
if [[ "${KEEP:-}" == 1 ]]; then
	trap 'echo; echo "Demo directory kept at: $work"' EXIT
else
	trap 'rm -rf "$work"' EXIT
fi

if [[ -t 1 ]]; then
	say() { printf '\n\033[1m%s\033[0m\n' "$*"; }
else
	say() { printf '\n%s\n' "$*"; }
fi
note() { printf '%s\n' "$*"; }
show() { printf '\n$ %s\n' "$*"; }

# Plain, untranslated messages; the local Go toolchain only.
export LC_ALL=C LANG=C
export GOTOOLCHAIN=local GOFLAGS=

if [[ -n "${SLIPCATCH:-}" ]]; then
	sc=$SLIPCATCH
else
	say "Building slipcatch from this checkout"
	(cd "$root" && go build -trimpath -o "$work/bin/slipcatch" ./cmd/slipcatch)
	sc="$work/bin/slipcatch"
fi
slipcatch() { "$sc" "$@"; }

# status CMD...: run a command that may fail, then print its exit status.
status() {
	set +e
	"$@"
	local code=$?
	set -e
	note "(exit $code)"
}

# run_cases OUT: slipcatch run on the case. On macOS, and on Linux when the kernel refuses a
# network namespace, run first prints a line about that; it differs between systems, so the demo
# leaves it out.
run_cases() {
	set +e
	slipcatch run greet.cases --out "$1" >run-output.txt 2>&1
	local code=$?
	set -e
	sed -e '/^slipcatch: no network sandbox /d' -e '/^slipcatch: the kernel refused /d' run-output.txt
	note "(exit $code)"
}

# first_worst DIR: the first entry of DIR/worst.md, the message that helps an agent least,
# without the blank line after it.
first_worst() {
	awk '/^### /{n++} n==1 && NF {if (b) print ""; b=0; print; next} n==1 {b=1}' "$1/worst.md"
}

# The two versions of greet, each in a folder of its own, and the one case.
cd "$work"
mkdir greet-1.0 greet-1.1
cp "$here/greet/greet" greet-1.0/greet
cp "$here/greet-fixed/greet" greet-1.1/greet
chmod 755 greet-1.0/greet greet-1.1/greet
cat >greet.cases <<'EOF'
# greet: the known-good command, and which words take a value.
== greet-hello
tool: greet
argv: ["greet", "hello", "--name", "Ada", "--lang", "en"]
subcommand: 1
takes-value: --name --lang
version: ["greet", "--version"]
EOF
base_path=$PATH

say "Step 1: one slip, by hand (live)"
note "greet is a made-up tool, a shell script. Version 1.0 goes first on PATH."
show 'PATH="$PWD/greet-1.0:$PATH"'
PATH="$work/greet-1.0:$base_path"
show "greet hello --name Ada --lang en"
greet hello --name Ada --lang en
note "(exit 0)"
note "An agent swaps two letters of an option:"
show "greet hello --anme Ada --lang en"
status greet hello --anme Ada --lang en 2>&1
note "The message does not say what is wrong or what to write, and it is on stdout."

say "Step 2: the case and its slips (live)"
note "A case is one known-good command. slipcatch plants one slip at a time in it."
show "cat greet.cases"
cat greet.cases
show "slipcatch slips greet.cases"
slipcatch slips greet.cases
note "slips prints every slip that run would plant, and runs nothing."

say "Step 3: score greet 1.0 (live)"
show "slipcatch run greet.cases --out before"
run_cases before
show "slipcatch report before"
slipcatch report before
note "The first entry of before/worst.md, the message that helps an agent least:"
echo
first_worst before

say "Step 4: better messages in greet 1.1, scored again (live)"
note "greet 1.1 writes to stderr, names the wrong word, and says what to write."
show 'PATH="$PWD/greet-1.1:$PATH"'
PATH="$work/greet-1.1:$base_path"
show "greet hello --anme Ada --lang en"
status greet hello --anme Ada --lang en 2>&1
show "slipcatch run greet.cases --out after"
run_cases after
show "slipcatch report after"
slipcatch report after
note "The first entry of after/worst.md. J1 is judged by rule, and for a swap it looks"
note "for the two words in their first order (Ada --lang), which this message lacks:"
echo
first_worst after

say "Step 5: compare the two runs (live)"
show "slipcatch compare before after"
status slipcatch compare before after
note "In CI, compare --fail-on fails the build when a share drops. With the folders"
note "swapped, as if 1.1 were the old version and 1.0 the new one:"
show "slipcatch compare after before --fail-on 5"
status slipcatch compare after before --fail-on 5

say "What happened"
note "- slipcatch planted one slip at a time in a known-good command and ran each one,"
note "  in a fresh folder with an empty HOME."
note "- greet 1.0 refused every slip, but its message never named the slip, went to"
note "  stdout, and proposed nothing. greet 1.1 names every slip on stderr, and for each"
note "  typo its own suggestion, run again, gives the control's output."
note "- compare shows the change for each share. With --fail-on it exits 1 when a share"
note "  drops by more than the threshold, so CI can stop a release that makes messages worse."
