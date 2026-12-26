# What the first table found

Each line comes from `results/darwin`, the committed run on macOS. "Accepted" means the slipped
run exited as the clean run did, and did not both write an error to stderr and change stdout.

- **BWK awk** (`awk version 20200816`) reports most file slips 4 lines early: a dropped `]` on
  line 12 of `report.awk` gives `syntax error at source line 8`. 11 of its 15 refused slips that
  can be named or placed are placed far, 10 of them exactly 4 lines early (2/15 near).
- **LibreSSL 3.3.6 `openssl`** exits 0 on an unknown command: `openssl gdst -sha256 release.txt`
  prints `openssl:Error: 'gdst' is an invalid command.` and a list of commands, then exits 0, as
  the clean run does. 9 of its 12 slips exit 0. slipcatch counts 8 of them as refused only because
  they write an error to stderr, where the clean run writes nothing, and change stdout; 1 is accepted.
- **`bash -n`** (GNU bash 3.2.57) accepts 14 of 20 file slips, and **curl 8.7.1's `--config`
  reader** accepts 14 of 19. A few of those land in comments (2 for bash, 3 for curl); most turn
  the file into other valid input.
- **`git apply --stat`** (git 2.54.0, Apple Git-157) accepts 7 of 10 swapped-token slips in a
  patch. The 5 in the `diff --git` and `index` header lines print the clean patch's output byte
  for byte.
- **jq 1.7.1** names or places the slip near it in 57/67 refused slips, but no fix it suggests
  passes (0/67): 64 messages suggest none, and the 3 that do (`expecting '}'`, `expecting ';' or
  ')'`) fail when slipcatch applies them and runs jq again.
