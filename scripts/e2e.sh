#!/bin/sh
# End-to-end check of slipcatch as a maintainer uses it: a freshly built binary, the cases in
# cases/, and the jq cases run for real. CI runs it on Linux and macOS (`sh scripts/e2e.sh`).
#
#   1. called wrongly: exit 2
#   2. lint: the cases pass; a must-fail fixture is refused with its code
#   3. slips: the same list and fingerprint twice, another with another seed, no files written
#   4. run the jq cases: last line, one record per control and slip, nothing private, no reuse
#   5. run a case whose program is missing: could not tell, exit 3
#   6. score: without --rerun nothing runs and the fixes found are counted as not judged; with
#      --rerun and the case file, twice: the same scores.jsonl as run wrote, runs.jsonl untouched;
#      a folder whose stored case was changed is not rerun
#   7. report: the four files, J1 marked, a folder with a home path refused
#   8. compare: no drop against itself; a jq that accepts everything drops the shares, and
#      --fail-on turns that into exit 1; a bad --fail-on is exit 2; --fail-on with nothing in
#      common is exit 3
#
# Every command's exit status is checked, and its last line against it (SPEC P5). The script
# stops at the first check that fails and says why. It needs jq on PATH, both as a tool to score
# and to read the JSON. It writes only under a temporary folder, which it removes.
set -eu

fail() {
	echo "e2e: FAIL: $*" >&2
	exit 1
}
step() { printf '\n== %s ==\n' "$*"; }

root=$(cd "$(dirname "$0")/.." && pwd -P)
tmp=$(mktemp -d "${TMPDIR:-/tmp}/slipcatch-e2e.XXXXXX")
tmp=$(cd "$tmp" && pwd -P)
trap 'rm -rf "$tmp"' EXIT
trap 'exit 1' INT TERM

command -v jq >/dev/null 2>&1 || fail "install jq; the jq cases score it and this script reads JSON with it"

step "build"
(cd "$root" && GOTOOLCHAIN="${GOTOOLCHAIN:-local}" go build -o "$tmp/bin/slipcatch" ./cmd/slipcatch)
bin=$tmp/bin/slipcatch
"$bin" version
"$bin" version | grep -Eqx 'slipcatch [0-9][0-9A-Za-z.+-]*' || fail "slipcatch version printed: $("$bin" version)"

LC_ALL=C
LANG=C
export LC_ALL LANG

# sc ARGS...: run slipcatch with ARGS. Sets rc, and out (stdout and stderr together) and last
# (its last line) from $tmp/out.
sc() {
	set +e
	"$bin" "$@" >"$tmp/out" 2>&1
	rc=$?
	set -e
	last=$(tail -n 1 "$tmp/out")
}

# want RC WHAT: the last sc must have exited RC; WHAT names the command in the failure.
want() {
	[ "$rc" = "$1" ] || fail "$2: exit $rc, want $1; output:
$(cat "$tmp/out")"
	printf '%s: exit %s: %s\n' "$2" "$rc" "$last"
}

# last_is ERE WHAT: the last line of the last sc must match the extended regular expression ERE.
last_is() {
	printf '%s\n' "$last" | grep -Eqx -- "$1" || fail "$2: the last line does not agree with exit $rc: $last"
}

# private DIR: fail if any file in DIR holds this machine's home folder, the checkout's path, the
# temporary folder, or a home or temporary path of any user (SPEC A5).
private() {
	for pat in "$HOME/" "$root/" "$tmp/"; do
		if grep -rFl -- "$pat" "$1" >/dev/null 2>&1; then
			fail "$1 holds the private path $pat in: $(grep -rFl -- "$pat" "$1" | head -n 3)"
		fi
	done
	for pat in '/Users/[^/$"]+/' '/home/[^/$"]+/' '/var/folders/'; do
		if grep -rEl -- "$pat" "$1" >/dev/null 2>&1; then
			fail "$1 holds a home or temporary path: $(grep -rEho -- "$pat" "$1" | sort -u | head -n 3)"
		fi
	done
}

step "1. called wrongly: exit 2"
sc
want 2 "slipcatch with no command"
sc nosuchcommand
want 2 "slipcatch nosuchcommand"
sc run "$root/cases/jq.cases"
want 2 "run without --out"
last_is 'slipcatch run: .*--out.*' "run without --out"

step "2. lint"
sc lint "$root/cases"
want 0 "lint cases"
last_is 'slipcatch: [0-9]+ cases? in [0-9]+ files?, no problems' "lint cases"
sc lint "$root/testdata/must-fail/never-run-program.cases"
want 3 "lint never-run-program.cases"
grep -q '\[E-CASE-NEVER-RUN\]' "$tmp/out" || fail "lint of never-run-program.cases did not name E-CASE-NEVER-RUN"

step "3. slips"
slips_line='slipcatch: [0-9]+ slips? in [0-9]+ cases? \(seed [0-9]+, max [0-9]+\), fingerprint sha256:[0-9a-f]{64}'
quiet=$tmp/quiet
mkdir "$quiet"
(cd "$quiet" && "$bin" slips "$root/cases" >"$tmp/slips1" 2>&1) || fail "slips cases exited non-zero: $(tail -n 1 "$tmp/slips1")"
(cd "$quiet" && "$bin" slips "$root/cases" >"$tmp/slips2" 2>&1) || fail "slips cases exited non-zero the second time"
cmp -s "$tmp/slips1" "$tmp/slips2" || fail "slips printed two different lists for the same cases"
last=$(tail -n 1 "$tmp/slips1")
rc=0
last_is "$slips_line" "slips cases"
echo "slips cases, twice: exit 0: $last"
fp1=${last##* }
sc slips "$root/cases" --seed 2
want 0 "slips cases --seed 2"
last_is "$slips_line" "slips cases --seed 2"
[ "${last##* }" != "$fp1" ] || fail "seed 2 gave the same fingerprint as seed 1: $fp1"
[ -z "$(ls -A "$quiet")" ] || fail "slips wrote files: $(ls -A "$quiet")"
echo "no files written: ok"

step "4. run the jq cases"
sc slips "$root/cases/jq.cases"
want 0 "slips jq.cases"
nslips=$(printf '%s\n' "$last" | sed -E 's/^slipcatch: ([0-9]+) slips? in ([0-9]+) cases? .*/\1/')
ncases=$(printf '%s\n' "$last" | sed -E 's/^slipcatch: ([0-9]+) slips? in ([0-9]+) cases? .*/\2/')
run_line='slipcatch: [0-9]+ slips? on [0-9]+ tools?, [0-9]+ refused, [0-9]+ placed near the slip, (1 fix passes|[0-9]+ fixes pass), [0-9]+ could not tell(; [0-9]+ fix(es)? not judged: .*)?'
a=$tmp/jq
sc run "$root/cases/jq.cases" --out "$a"
want 0 "run jq.cases"
last_is "slipcatch: $nslips slips? on 1 tool, [0-9]+ refused, [0-9]+ placed near the slip, (1 fix passes|[0-9]+ fixes pass), 0 could not tell" "run jq.cases"
[ -f "$a/runs.jsonl" ] || fail "run wrote no runs.jsonl"
jq -e . "$a/runs.jsonl" >/dev/null || fail "runs.jsonl is not one JSON value per line"
got=$(jq -s '[.[] | select(.role == "slip")] | length' "$a/runs.jsonl")
[ "$got" = "$nslips" ] || fail "runs.jsonl has $got slip records; slips listed $nslips"
got=$(jq -s '[.[] | select(.role == "control")] | length' "$a/runs.jsonl")
[ "$got" = "$ncases" ] || fail "runs.jsonl has $got control records for $ncases cases"
got=$(jq -s '[.[] | select(.status != "ran")] | length' "$a/runs.jsonl")
[ "$got" = 0 ] || fail "$got records in runs.jsonl did not run"
private "$a"
echo "runs.jsonl: $nslips slips and $ncases controls, nothing private: ok"
sc run "$root/cases/jq.cases" --out "$a"
want 2 "run into a folder that holds runs.jsonl"

step "5. a missing program: could not tell"
sc run "$root/testdata/must-fail/missing-program.cases" --out "$tmp/missing"
want 3 "run missing-program.cases"
last_is "$run_line" "run missing-program.cases"
case $last in *" 0 could not tell") fail "run missing-program.cases: exit 3 but the last line counts 0 could not tell" ;; esac
grep -q '\[E-RUN-NOT-FOUND\]' "$tmp/out" || fail "run missing-program.cases did not name E-RUN-NOT-FOUND"

step "6. score"
runs_sum=$(cksum <"$a/runs.jsonl")
cp "$a/scores.jsonl" "$tmp/scores-run.jsonl"
notjudged='(; [0-9]+ fix(es)? not judged: not rerun \(score DIR --rerun CASES reruns them\))?'
sc score "$a"
want 0 "score without --rerun"
last_is "slipcatch: $nslips slips? on 1 tool, [0-9]+ refused, [0-9]+ placed near the slip, (1 fix passes|[0-9]+ fixes pass), 0 could not tell$notjudged" "score without --rerun"
sc score "$a" --rerun "$root/cases/jq.cases"
want 0 "score --rerun (first)"
last_is "slipcatch: $nslips slips? on 1 tool, [0-9]+ refused, [0-9]+ placed near the slip, (1 fix passes|[0-9]+ fixes pass), 0 could not tell" "score --rerun"
[ -s "$a/scores.jsonl" ] || fail "score wrote no scores.jsonl"
jq -e . "$a/scores.jsonl" >/dev/null || fail "scores.jsonl is not one JSON value per line"
cmp -s "$a/scores.jsonl" "$tmp/scores-run.jsonl" || fail "score --rerun gave another scores.jsonl than run wrote"
sc score "$a" --rerun "$root/cases/jq.cases"
want 0 "score --rerun (second)"
cmp -s "$a/scores.jsonl" "$tmp/scores-run.jsonl" || fail "score --rerun gave two different scores.jsonl from the same runs.jsonl"
[ "$(cksum <"$a/runs.jsonl")" = "$runs_sum" ] || fail "score changed runs.jsonl"
echo "scores.jsonl byte-identical to run's, runs.jsonl untouched: ok"
changed=$tmp/changed
mkdir "$changed"
jq -c 'if .role == "control" then .case_text += "may-try: --evil\n" else . end' "$a/runs.jsonl" >"$changed/runs.jsonl"
sc score "$changed" --rerun "$root/cases/jq.cases"
want 0 "score --rerun of a folder whose stored case was changed"
case $last in *" not judged: not rerun"*) ;; *) fail "a changed stored case was rerun: $last" ;; esac

step "7. report"
sc report "$a"
want 0 "report"
last_is "slipcatch: report on $nslips slips? on 1 tool written to .*" "report"
for f in scorecard.json scorecard.md worst.md rows.draft; do
	[ -s "$a/$f" ] || fail "report wrote no $f"
done
jq -e . "$a/scorecard.json" >/dev/null || fail "scorecard.json is not JSON"
grep -q 'not yet checked against human labels' "$a/scorecard.md" ||
	fail "scorecard.md does not mark J1 as not yet checked against human labels (SPEC P3)"
private "$a"
echo "scorecard.json, scorecard.md, worst.md, rows.draft: ok"
leak=$tmp/leak
mkdir "$leak"
jq -c '.detail = "seen at /home/e2e-user/project"' "$a/runs.jsonl" >"$leak/runs.jsonl"
cp "$a/scores.jsonl" "$leak/scores.jsonl"
sc report "$leak"
want 3 "report of a folder that holds a home path"
grep -q '\[E-RESULT-PRIVATE\]' "$tmp/out" || fail "report of a folder with a home path did not name E-RESULT-PRIVATE"

step "8. compare"
sc compare "$a" "$a"
want 0 "compare a run with itself"
last_is 'slipcatch: compared [0-9]+ shares? on 1 tool; no --fail-on threshold set' "compare without --fail-on"
sc compare "$a" "$a" --fail-on 0
want 0 "compare a run with itself --fail-on 0"
last_is 'slipcatch: compared [1-9][0-9]* shares? on 1 tool, none dropped by more than 0 points' "compare --fail-on 0"
# A jq that exits 0 and prints nothing, whatever it is given: its control passes and it refuses
# no slip, so every refused share drops to 0.
mkdir "$tmp/fake"
printf '#!/bin/sh\nexit 0\n' >"$tmp/fake/jq"
chmod 0755 "$tmp/fake/jq"
b=$tmp/fake-jq
set +e
PATH="$tmp/fake:$PATH" "$bin" run "$root/cases/jq.cases" --out "$b" >"$tmp/out" 2>&1
rc=$?
set -e
last=$(tail -n 1 "$tmp/out")
want 0 "run jq.cases with a jq that accepts everything"
last_is "slipcatch: $nslips slips? on 1 tool, 0 refused, [0-9]+ placed near the slip, (1 fix passes|[0-9]+ fixes pass), 0 could not tell" "run with the fake jq"
sc compare "$a" "$b"
want 0 "compare real jq with the fake, no --fail-on"
sc compare "$a" "$b" --fail-on 5
want 1 "compare real jq with the fake --fail-on 5"
last_is 'slipcatch: FAILED: [1-9][0-9]* of [0-9]+ shares? dropped by more than 5 points' "compare --fail-on 5, a drop"
sc compare "$b" "$a" --fail-on 5
want 0 "compare the fake with real jq --fail-on 5"
last_is 'slipcatch: compared [1-9][0-9]* shares? on 1 tool, none dropped by more than 5 points' "compare --fail-on 5, no drop"
other=$tmp/other
mkdir "$other"
jq -c '.tool = "jx"' "$a/runs.jsonl" >"$other/runs.jsonl"
sc score "$other"
want 0 "score a folder of another tool"
sc compare "$a" "$other" --fail-on 5
want 3 "compare --fail-on 5 with no tool in common"
last_is 'slipcatch: could not tell: compared 0 shares, .*' "compare --fail-on with nothing compared"
sc compare "$a" "$b" --fail-on lots
want 2 "compare --fail-on lots"
sc compare "$a" "$tmp/quiet"
[ "$rc" != 0 ] && [ "$rc" != 1 ] || fail "compare with a folder that holds no runs: exit $rc, want 2 or 3; $last"
echo "compare with a folder that holds no runs: exit $rc: $last"

printf '\ne2e: all checks passed\n'
