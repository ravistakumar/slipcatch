#!/bin/sh
# The body of the composite Action in action.yml. It builds slipcatch from the Action's own
# checkout, runs the caller's cases, writes the scorecard to the job summary, and compares the run
# with a baseline results folder when one is given.
#
# Inputs come from the environment only (action.yml sets them):
#   SLIPCATCH_CASES       case files or folders, separated by spaces
#   SLIPCATCH_OUT         results folder; empty means a new folder under RUNNER_TEMP
#   SLIPCATCH_BASELINE    results folder to compare with; may be empty
#   SLIPCATCH_FAIL_ON     percentage points for compare --fail-on; may be empty
#   SLIPCATCH_MAX, SLIPCATCH_SEED          passed to run when not empty
#   SLIPCATCH_ALLOW_CARE  true or false
# GitHub sets GITHUB_ACTION_PATH, RUNNER_TEMP, GITHUB_STEP_SUMMARY and GITHUB_OUTPUT. Run outside
# GitHub, the summary goes to stdout and the outputs are not written.
#
# Exit status: 0 when run (and compare) exited 0; otherwise the first non-zero status of run,
# report and compare, so 1 means a share dropped by more than fail-on, 2 called wrongly and 3 could
# not tell. The last line says which.
set -eu

fail() {
	echo "slipcatch action: $*" >&2
	echo "slipcatch action: stopped before running anything; exit 2"
	exit 2
}

action=${GITHUB_ACTION_PATH:-$(cd "$(dirname "$0")/.." && pwd -P)}
temp=${RUNNER_TEMP:-${TMPDIR:-/tmp}}
summary=${GITHUB_STEP_SUMMARY:-/dev/stdout}

cases=${SLIPCATCH_CASES:-}
out=${SLIPCATCH_OUT:-}
baseline=${SLIPCATCH_BASELINE:-}
fail_on=${SLIPCATCH_FAIL_ON:-}
max=${SLIPCATCH_MAX:-}
seed=${SLIPCATCH_SEED:-}
allow_care=${SLIPCATCH_ALLOW_CARE:-false}

# Check the inputs before building anything.
[ -n "$(printf '%s' "$cases" | tr -d ' \t\n')" ] || fail "set the input cases to your case files or folders, as in: cases: cases"
case $allow_care in
true | false) ;;
*) fail "set allow-care to true or false; \"$allow_care\" is neither" ;;
esac
case $max in *[!0-9]*) fail "set max to a whole number; \"$max\" is not one" ;; esac
case $seed in *[!0-9]*) fail "set seed to a whole number; \"$seed\" is not one" ;; esac
case $fail_on in *[!0-9.]* | .* | *.*.*) fail "set fail-on to a number of percentage points, as in 5 or 2.5; \"$fail_on\" is not one" ;; esac
if [ -n "$fail_on" ] && [ -z "$baseline" ]; then
	fail "set baseline to an earlier results folder; fail-on compares with it"
fi
if [ -n "$baseline" ] && [ ! -f "$baseline/scores.jsonl" ]; then
	fail "set baseline to a results folder that holds scores.jsonl; $baseline does not"
fi
if [ -z "$out" ]; then
	mkdir -p "$temp"
	out=$(mktemp -d "$temp/slipcatch-results.XXXXXX")
fi
[ ! -e "$out/runs.jsonl" ] || fail "set out to a new folder; $out already holds runs.jsonl"
mkdir -p "$out"
out=$(cd "$out" && pwd -P)

# Build from the Action's own checkout, with the Go on PATH and nothing downloaded.
command -v go >/dev/null 2>&1 || fail "put Go 1.25 or later on PATH, or leave setup-go at true"
bindir=$(mktemp -d "$temp/slipcatch-bin.XXXXXX")
echo "slipcatch action: building slipcatch from $action with $(go version)"
(cd "$action" && GOTOOLCHAIN=local go build -trimpath -o "$bindir/slipcatch" ./cmd/slipcatch) ||
	fail "slipcatch did not build with $(go version); this Action needs the Go version in its go.mod or later"
slipcatch=$bindir/slipcatch
"$slipcatch" version

# set_output NAME VALUE: a step output, when GitHub reads them.
set_output() {
	if [ -n "${GITHUB_OUTPUT:-}" ]; then
		printf '%s=%s\n' "$1" "$2" >>"$GITHUB_OUTPUT"
	fi
}
set_output results "$out"

# run, with the cases split on spaces on purpose.
set -- run
set -f
# shellcheck disable=SC2086
set -- "$@" $cases
set +f
set -- "$@" --out "$out"
[ -z "$max" ] || set -- "$@" --max "$max"
[ -z "$seed" ] || set -- "$@" --seed "$seed"
[ "$allow_care" = false ] || set -- "$@" --allow-care

log=$temp/slipcatch-run.$$.txt
echo "slipcatch action: slipcatch $*"
set +e
"$slipcatch" "$@" >"$log" 2>&1
run_status=$?
set -e
cat "$log"
last=$(tail -n 1 "$log")
set_output run-status "$run_status"
set_output last-line "$last"

# report writes the scorecard into the results folder; only when run wrote runs.jsonl.
report_status=
if [ -f "$out/runs.jsonl" ]; then
	set +e
	"$slipcatch" report "$out"
	report_status=$?
	set -e
fi

compare_status=
if [ -n "$baseline" ]; then
	set -- compare "$baseline" "$out"
	[ -z "$fail_on" ] || set -- "$@" --fail-on "$fail_on"
	clog=$temp/slipcatch-compare.$$.txt
	echo "slipcatch action: slipcatch $*"
	set +e
	"$slipcatch" "$@" >"$clog" 2>&1
	compare_status=$?
	set -e
	cat "$clog"
fi
set_output compare-status "$compare_status"

# The job summary: the run's last line, the scorecard, and the comparison. GitHub keeps at most
# 1 MiB of summary per step, so the scorecard is cut at 512 KiB.
{
	echo "**slipcatch run** (exit $run_status):"
	echo
	echo '```text'
	printf '%s\n' "$last"
	echo '```'
	echo
	if [ -f "$out/scorecard.md" ]; then
		size=$(wc -c <"$out/scorecard.md" | tr -d ' ')
		head -c 524288 "$out/scorecard.md"
		echo
		if [ "$size" -gt 524288 ]; then
			echo
			echo "_The scorecard is $size bytes; the summary shows the first 524288. The whole file is $out/scorecard.md._"
		fi
	else
		echo "_No scorecard: slipcatch report did not write one (exit status ${report_status:-not run}). The output above says why._"
	fi
	if [ -n "$baseline" ]; then
		echo
		echo "## Compared with $baseline"
		echo
		echo '```text'
		cat "$clog"
		echo '```'
	fi
} >>"$summary"
rm -f "$log"
[ -z "${clog:-}" ] || rm -f "$clog"

status=0
for s in "$run_status" "${report_status:-0}" "${compare_status:-0}"; do
	if [ "$status" = 0 ] && [ "$s" != 0 ]; then
		status=$s
	fi
done
echo "slipcatch action: run exited $run_status, report ${report_status:-not run}, compare ${compare_status:-not run}; results in $out; exit $status"
exit "$status"
