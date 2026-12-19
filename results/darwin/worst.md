# slipcatch: the worst messages

Lab slipcatch 0.1.0-dev on darwin/arm64. For each tool, up to 5 refused slips whose messages help an agent least:
J1 fails first (rule j1 v1, suggestions v1, places v1, not yet checked against human labels), then not named or placed near the slip in the head, then the most bytes
before the message. The head is the first 200 bytes an agent sees.

## awk

### awk-program-file drop-separator@12:53

Slip: drop-separator, "," to "". Command: `awk -F , -f report.awk sales.csv`. Exit 2 (control 0).
J1 fail: the head has no error-kind word; neither names nor places the slip; does not say what to write (T0). Named or placed near the slip in the head: no. Before the message: ? bytes of 115.

```text
awk: not enough args in printf(%-6s %5d units %9.2f
)
 input record number 7, file sales.csv
 source line number 8
```

### awk-program-file drop-quote@12:39

Slip: drop-quote, "\"" to "". Command: `awk -F , -f report.awk sales.csv`. Exit 2 (control 0).
J1 fail: the head does not say what to write (T0). Named or placed near the slip in the head: no (placed far: line 8, -4 from the slip). Before the message: 0 bytes of 342.

```text
awk: non-terminated string %-6s %5d u... at source line 8 source file report.awk
 context is
	f("%-6s %5d units %9.2f\n, r, units[r], total[r]) >>> 
 <<<     }
awk: syntax error at source line 9 sourc
```

### awk-program-file swap-tokens@7:37

Slip: swap-tokens, "= NR;" to "NR; =". Command: `awk -F , -f report.awk sales.csv`. Exit 2 (control 0).
J1 fail: the head does not say what to write (T0). Named or placed near the slip in the head: no (placed far: line 3, -4 from the slip). Before the message: 0 bytes of 262.

```text
awk: syntax error at source line 3 source file report.awk
 context is
	    if (!($1 in first)) { first[$1] NR; >>>  = <<<  order[++n] = $1 }
awk: illegal statement at source line 3 source file report.
```

### awk-program-file drop-separator@7:41

Slip: drop-separator, ";" to "". Command: `awk -F , -f report.awk sales.csv`. Exit 2 (control 0).
J1 fail: the head does not say what to write (T0). Named or placed near the slip in the head: no (placed far: line 3, -4 from the slip). Before the message: 0 bytes of 261.

```text
awk: syntax error at source line 3 source file report.awk
 context is
	    if (!($1 in first)) { first[$1] = NR order[++n] >>>  = <<<  $1 }
awk: illegal statement at source line 3 source file report.a
```

### awk-program-file drop-open@12:15

Slip: drop-open, "(" to "". Command: `awk -F , -f report.awk sales.csv`. Exit 2 (control 0).
J1 fail: the head does not say what to write (T0). Named or placed near the slip in the head: no (placed far: line 8, -4 from the slip). Before the message: 0 bytes of 256.

```text
awk: extra ) at source line 8 source file report.awk
 context is
	f"%-6s %5d units %9.2f\n", r, units[r], >>>  total[r]) <<< 
awk: syntax error at source line 8 source file report.awk
awk: illegal sta
```

## bash

### bash-syntax swap-tokens@16:31

Slip: swap-tokens, "$host\" ;;" to ";; $host\"". Command: `bash -n deploy.sh`. Exit 2 (control 0).
J1 fail: the head does not say what to write (T0). Named or placed near the slip in the head: yes. Before the message: 0 bytes of 145.

```text
deploy.sh: line 17: syntax error near unexpected token `)'
deploy.sh: line 17: `    *)  log "deploy $build to $host on port ${ports[$host]}" ;;'
```

### bash-syntax swap-tokens@8:26

Slip: swap-tokens, "\"$(date +%H:%M:%S)\"" to "+%H:%M:%S)\" \"$(date". Command: `bash -n deploy.sh`. Exit 2 (control 0).
J1 fail: the head does not say what to write (T0). Named or placed near the slip in the head: yes. Before the message: 0 bytes of 132.

```text
deploy.sh: line 8: syntax error near unexpected token `)'
deploy.sh: line 8: `log() { printf '%s %s\n' +%H:%M:%S)" "$(date "$*"; }'
```

### bash-syntax drop-separator@12:40

Slip: drop-separator, ";" to "". Command: `bash -n deploy.sh`. Exit 2 (control 0).
J1 fail: the head does not say what to write (T0). Named or placed near the slip in the head: yes. Before the message: 0 bytes of 129.

```text
deploy.sh: line 12: syntax error near unexpected token `then'
deploy.sh: line 12: `  if [[ -z "$build" || ! -f "$build" ]] then'
```

### bash-syntax drop-close@21:24

Slip: drop-close, "}" to "". Command: `bash -n deploy.sh`. Exit 2 (control 0).
J1 fail: the head does not say what to write (T0). Named or placed near the slip in the head: yes. Before the message: 0 bytes of 123.

```text
deploy.sh: line 22: unexpected EOF while looking for matching `"'
deploy.sh: line 24: syntax error: unexpected end of file
```

### bash-syntax drop-quote@17:60

Slip: drop-quote, "\"" to "". Command: `bash -n deploy.sh`. Exit 2 (control 0).
J1 pass. Named or placed near the slip in the head: no (placed far: line 22, +5 from the slip). Before the message: 0 bytes of 123.

```text
deploy.sh: line 22: unexpected EOF while looking for matching `"'
deploy.sh: line 24: syntax error: unexpected end of file
```

## clang

### clang-syntax-only swap-tokens@24:5

Slip: swap-tokens, "struct stats" to "stats struct". Command: `clang -fsyntax-only -std=c11 -Wall stats.c`. Exit 1 (control 0).
J1 fail: the head has no error-kind word; does not say what to write (T0). Named or placed near the slip in the head: yes. Before the message: 0 bytes of 1102.

```text
stats.c:24:5: error: must use 'struct' tag to refer to type 'stats'
   24 |     stats struct s = summarise(sample, sizeof sample / sizeof sample[0]);
      |     ^
      |     struct 
stats.c:24:11: e
```

### clang-syntax-only drop-open@15:38

Slip: drop-open, "[" to "". Command: `clang -fsyntax-only -std=c11 -Wall stats.c`. Exit 1 (control 0).
J1 fail: the head has no error-kind word. Named or placed near the slip in the head: yes. Before the message: 0 bytes of 758.

```text
stats.c:15:36: error: use of undeclared identifier 'xsi'; did you mean 'xs'?
   15 |         if (xs[i] < s.min) s.min = xsi];
      |                                    ^~~
      |                    
```

### clang-syntax-only swap-tokens@1:78

Slip: swap-tokens, "built. */" to "*/ built.". Command: `clang -fsyntax-only -std=c11 -Wall stats.c`. Exit 1 (control 0).
J1 fail: the head does not say what to write (T0). Named or placed near the slip in the head: yes. Before the message: 0 bytes of 490.

```text
stats.c:1:81: error: unknown type name 'built'
    1 | /* Mean and range of a fixed sample. Checked with clang -fsyntax-only; never */ built.
      |                                                   
```

### clang-syntax-only swap-tokens@22:1

Slip: swap-tokens, "int main(void)" to "main(void) int". Command: `clang -fsyntax-only -std=c11 -Wall stats.c`. Exit 1 (control 0).
J1 fail: the head does not say what to write (T0). Named or placed near the slip in the head: yes. Before the message: 0 bytes of 420.

```text
stats.c:22:1: error: type specifier missing, defaults to 'int'; ISO C99 and later do not support implicit int [-Wimplicit-int]
   22 | main(void) int {
      | ^
      | int
stats.c:22:11: error: expe
```

### clang-syntax-only drop-close@18:21

Slip: drop-close, ")" to "". Command: `clang -fsyntax-only -std=c11 -Wall stats.c`. Exit 1 (control 0).
J1 fail: the head has no error-kind word. Named or placed near the slip in the head: yes. Before the message: 0 bytes of 183.

```text
stats.c:18:15: error: use of undeclared identifier 'doublesum'; did you mean 'double'?
   18 |     s.mean = (doublesum / (double)n;
      |               ^~~~~~~~~
1 error generated.
```

## curl

### curl-config swap-tokens@10:1

Slip: swap-tokens, "header =" to "= header". Command: `curl --proto =file --config request.cfg`. Exit 26 (control 0).
J1 fail: the head has no error-kind word; neither names nor places the slip; does not say what to write (T0p). Named or placed near the slip in the head: no. Before the message: ? bytes of 125.

```text
curl: option --config: error encountered when reading a file
curl: try 'curl --help' or 'curl --manual' for more information
```

### curl-config swap-tokens@11:1

Slip: swap-tokens, "header =" to "= header". Command: `curl --proto =file --config request.cfg`. Exit 26 (control 0).
J1 fail: the head has no error-kind word; neither names nor places the slip; does not say what to write (T0p). Named or placed near the slip in the head: no. Before the message: ? bytes of 125.

```text
curl: option --config: error encountered when reading a file
curl: try 'curl --help' or 'curl --manual' for more information
```

### curl-config swap-tokens@13:1

Slip: swap-tokens, "write-out =" to "= write-out". Command: `curl --proto =file --config request.cfg`. Exit 26 (control 0).
J1 fail: the head has no error-kind word; neither names nor places the slip; does not say what to write (T0p). Named or placed near the slip in the head: no. Before the message: ? bytes of 125.

```text
curl: option --config: error encountered when reading a file
curl: try 'curl --help' or 'curl --manual' for more information
```

### curl-file-url missing-operand@10

Slip: missing-operand, "file://$ROOT/work/page.html" to "". Command: `curl --proto =file --fail --silent --show-error --max-time 5 --output page.txt`. Exit 2 (control 0).
J1 fail: the head has no error-kind word; neither names nor places the slip; does not say what to write (T0p). Named or placed near the slip in the head: no. Before the message: ? bytes of 91.

```text
curl: (2) no URL specified
curl: try 'curl --help' or 'curl --manual' for more information
```

### curl-config drop-quote@3:7

Slip: drop-quote, "\"" to "". Command: `curl --proto =file --config request.cfg`. Exit 37 (control 0).
J1 fail: the head has no error-kind word; neither names nor places the slip; does not say what to write (T0). Named or placed near the slip in the head: no. Before the message: ? bytes of 47.

```text
curl: (37) Couldn't open file /dev/null"
000 0
```

## dash

### dash-syntax swap-tokens@8:33

Slip: swap-tokens, "$*\"; }" to "} $*\";". Command: `dash -n install.sh`. Exit 2 (control 0).
J1 fail: the head does not say what to write (T0). Named or placed near the slip in the head: no. Before the message: 0 bytes of 69.

```text
install.sh: 25: Syntax error: end of file unexpected (expecting "}")
```

### dash-syntax swap-tokens@17:10

Slip: swap-tokens, "$files; do" to "do $files;". Command: `dash -n install.sh`. Exit 2 (control 0).
J1 fail: the head does not say what to write (T0). Named or placed near the slip in the head: no. Before the message: 0 bytes of 65.

```text
install.sh: 18: Syntax error: "case" unexpected (expecting "do")
```

### dash-syntax drop-quote@20:20

Slip: drop-quote, "\"" to "". Command: `dash -n install.sh`. Exit 2 (control 0).
J1 fail: the head does not say what to write (T0). Named or placed near the slip in the head: no. Before the message: 0 bytes of 62.

```text
install.sh: 24: Syntax error: "(" unexpected (expecting ";;")
```

### dash-syntax drop-quote@23:21

Slip: drop-quote, "'" to "". Command: `dash -n install.sh`. Exit 2 (control 0).
J1 fail: the head does not say what to write (T0). Named or placed near the slip in the head: no. Before the message: 0 bytes of 57.

```text
install.sh: 25: Syntax error: Unterminated quoted string
```

### dash-syntax drop-open@10:13

Slip: drop-open, "(" to "". Command: `dash -n install.sh`. Exit 2 (control 0).
J1 fail: the head does not say what to write (T0). Named or placed near the slip in the head: no. Before the message: 0 bytes of 45.

```text
install.sh: 10: Syntax error: ")" unexpected
```

## git

### git-diff-stat missing-operand@5

Slip: missing-operand, "b.txt" to "". Command: `git diff --no-index --stat a.txt`. Exit 129 (control 1).
J1 fail: the head has no error-kind word; neither names nor places the slip; does not say what to write (T0). Named or placed near the slip in the head: no. Before the message: ? bytes of 7347.

```text
usage: git diff --no-index [<options>] <path> <path> [<pathspec>...]

Diff output format options
    -p, --patch           generate patch
    -s, --no-patch        suppress diff output
    -u         
```

### git-apply-stat missing-operand@3

Slip: missing-operand, "change.diff" to "". Command: `git apply --stat`. Exit 128 (control 0).
J1 fail: the head has no error-kind word; neither names nor places the slip; does not say what to write (T0). Named or placed near the slip in the head: no. Before the message: ? bytes of 62.

```text
error: No valid patches in input (allow with "--allow-empty")
```

### git-grep-no-index swap@3

Slip: swap, "--line-number -e" to "-e --line-number". Command: `git grep --no-index -e --line-number TODO -- notes.md`. Exit 128 (control 0).
J1 fail: the head has no error-kind word; neither names nor places the slip; does not say what to write (T0). Named or placed near the slip in the head: no. Before the message: ? bytes of 58.

```text
fatal: --no-index or --untracked cannot be used with revs
```

### git-grep-no-index swap@4

Slip: swap, "-e TODO" to "TODO -e". Command: `git grep --no-index --line-number TODO -e -- notes.md`. Exit 128 (control 0).
J1 fail: the head has no error-kind word; neither names nor places the slip; does not say what to write (T0). Named or placed near the slip in the head: no. Before the message: ? bytes of 58.

```text
fatal: --no-index or --untracked cannot be used with revs
```

### git-apply-stat swap-tokens@3:1

Slip: swap-tokens, "--- a/fruit.txt" to "a/fruit.txt ---". Command: `git apply --stat change.diff`. Exit 128 (control 0).
J1 fail: the head has no error-kind word; does not say what to write (T0). Named or placed near the slip in the head: no (placed far: line 5, +2 from the slip). Before the message: 0 bytes of 71.

```text
error: patch fragment without header at change.diff:5: @@ -1,3 +1,3 @@
```

## go

### go-list swap@1

Slip: swap, "list -f" to "-f list". Command: `go -f list '{{.ImportPath}} {{len .GoFiles}}' .`. Exit 2 (control 0).
J1 fail: the head neither names nor places the slip; does not say what to write (T0). Named or placed near the slip in the head: no. Before the message: 0 bytes of 1903.

```text
flag provided but not defined: -f
Go is a tool for managing Go source code.

Usage:

	go <command> [arguments]

The commands are:

	bug         start a bug report
	build       compile packages and dep
```

### go-vet swap-tokens@23:27

Slip: swap-tokens, "0}, Max:" to "Max: 0},". Command: `go vet .`. Exit 1 (control 0).
J1 fail: the head has no error-kind word; does not say what to write (T0). Named or placed near the slip in the head: yes. Before the message: 21 bytes of 105.

```text
# example.com/shapes
vet: ./shapes.go:23:27: mixture of field:value and value elements in struct literal
```

### go-vet swap-tokens@4:1

Slip: swap-tokens, "type Point" to "Point type". Command: `go vet .`. Exit 1 (control 0).
J1 fail: the head does not say what to write (T0). Named or placed near the slip in the head: yes. Before the message: 21 bytes of 97.

```text
# example.com/shapes
vet: ./shapes.go:4:1: expected declaration, found Point (and 1 more errors)
```

### go-vet swap-tokens@17:37

Slip: swap-tokens, "{r.Max.X, r.Min.Y}," to "r.Min.Y}, {r.Max.X,". Command: `go vet .`. Exit 1 (control 0).
J1 fail: the head does not say what to write (T0). Named or placed near the slip in the head: yes. Before the message: 21 bytes of 93.

```text
# example.com/shapes
vet: ./shapes.go:17:47: expected operand, found '{' (and 3 more errors)
```

### go-vet swap-tokens@21:11

Slip: swap-tokens, "{Max: Point{1," to "Point{1, {Max:". Command: `go vet .`. Exit 1 (control 0).
J1 fail: the head does not say what to write (T0). Named or placed near the slip in the head: yes. Before the message: 21 bytes of 79.

```text
# example.com/shapes
vet: ./shapes.go:21:20: missing type in composite literal
```

## gofmt

### gofmt-list drop-close@6:1

Slip: drop-close, "}" to "". Command: `gofmt -l -e shapes.go`. Exit 2 (control 0).
J1 pass. Named or placed near the slip in the head: no (placed far: line 8, +2 from the slip). Before the message: 0 bytes of 135.

```text
shapes.go:8:1: expected '}', found 'type'
shapes.go:8:6: expected ';', found Rect
shapes.go:13:2: expected declaration, found 'return'
```

### gofmt-list drop-separator@17:55

Slip: drop-separator, "," to "". Command: `gofmt -l -e shapes.go`. Exit 2 (control 0).
J1 pass. Named or placed near the slip in the head: yes. Before the message: 0 bytes of 307.

```text
shapes.go:17:56: missing ',' in composite literal
shapes.go:17:76: expected operand, found '{'
shapes.go:20:1: expected ';', found 'var'
shapes.go:26:6: expected '(', found Named
shapes.go:26:17: expe
```

### gofmt-list drop-open@17:16

Slip: drop-open, "{" to "". Command: `gofmt -l -e shapes.go`. Exit 2 (control 0).
J1 pass. Named or placed near the slip in the head: yes. Before the message: 0 bytes of 257.

```text
shapes.go:17:36: expected operand, found '{'
shapes.go:20:1: expected ';', found 'var'
shapes.go:26:6: expected '(', found Named
shapes.go:26:17: expected ')', found string
shapes.go:29:3: expected ';
```

### gofmt-list drop-close@17:34

Slip: drop-close, "}" to "". Command: `gofmt -l -e shapes.go`. Exit 2 (control 0).
J1 pass. Named or placed near the slip in the head: yes. Before the message: 0 bytes of 235.

```text
shapes.go:17:95: missing ',' before newline in composite literal
shapes.go:26:6: expected '(', found Named
shapes.go:26:17: expected ')', found string
shapes.go:29:3: expected ';', found 'EOF'
shapes.
```

### gofmt-list swap-tokens@8:1

Slip: swap-tokens, "type Rect" to "Rect type". Command: `gofmt -l -e shapes.go`. Exit 2 (control 0).
J1 pass. Named or placed near the slip in the head: yes. Before the message: 0 bytes of 224.

```text
shapes.go:8:1: expected declaration, found Rect
shapes.go:8:11: expected 'IDENT', found 'struct'
shapes.go:8:18: expected type, found '{'
shapes.go:9:5: expected ';', found ','
shapes.go:9:7: expected
```

## jq

### jq-from-file drop-separator@2:36

Slip: drop-separator, ";" to "". Command: `jq --raw-output --from-file report.jq orders.json`. Exit 3 (control 0).
J1 fail: the head does not say what to write (T0). Named or placed near the slip in the head: no (placed far: line 10, +8 from the slip). Before the message: 0 bytes of 219.

```text
jq: error: syntax error, unexpected end of file (Unix shell quoting issues?) at <top-level>, line 10:
| "\(.customer): \(.spent) in \(.orders) orders"                                                
j
```

### jq-from-file drop-open@10:32

Slip: drop-open, "(" to "". Command: `jq --raw-output --from-file report.jq orders.json`. Exit 3 (control 0).
J1 fail: the head does not say what to write (T0). Named or placed near the slip in the head: no (placed far: line 1, -9 from the slip). Before the message: 0 bytes of 192.

```text
jq: error: Invalid escape at line 1, column 4 (while parsing '"\."') at <top-level>, line 10:
| "\(.customer): \(.spent) in \.orders) orders"                              
jq: 1 compile error
```

### jq-from-file drop-open@10:5

Slip: drop-open, "(" to "". Command: `jq --raw-output --from-file report.jq orders.json`. Exit 3 (control 0).
J1 fail: the head does not say what to write (T0). Named or placed near the slip in the head: no (placed far: line 1, -9 from the slip). Before the message: 0 bytes of 165.

```text
jq: error: Invalid escape at line 1, column 4 (while parsing '"\."') at <top-level>, line 10:
| "\.customer): \(.spent) in \(.orders) orders"   
jq: 1 compile error
```

### jq-arg missing-value@3

Slip: missing-value, "want" to "". Command: `jq --raw-output --arg pear '.items[] | select(.name == $want) | .size' data.json`. Exit 3 (control 0).
J1 fail: the head neither names nor places the slip; does not say what to write (T0). Named or placed near the slip in the head: no. Before the message: 0 bytes of 87.

```text
jq: error: data/0 is not defined at <top-level>, line 1:
data.json
jq: 1 compile error
```

### jq-args missing-value@3

Slip: missing-value, "1" to "". Command: `jq --sort-keys --indent '.items | map(.name)' data.json`. Exit 3 (control 0).
J1 fail: the head neither names nor places the slip; does not say what to write (T0). Named or placed near the slip in the head: no. Before the message: 0 bytes of 87.

```text
jq: error: data/0 is not defined at <top-level>, line 1:
data.json
jq: 1 compile error
```

## make

### make-dry-run drop-open@10:7

Slip: drop-open, "(" to "". Command: `make -n --file build.mk all`. Exit 2 (control 0).
J1 fail: the head has no error-kind word; neither names nor places the slip; does not say what to write (T0). Named or placed near the slip in the head: no. Before the message: ? bytes of 67.

```text
make: *** No rule to make target `ARGET)', needed by `all'.  Stop.
```

### make-dry-run flag-typo@2:2

Slip: flag-typo, "--file" to "--ifle". Command: `make -n --ifle build.mk all`. Exit 2 (control 0).
J1 fail: the head does not say what to write (T0). Named or placed near the slip in the head: yes. Before the message: 0 bytes of 2600.

```text
/Applications/Xcode.app/Contents/Developer/usr/bin/make: unrecognized option `--ifle'
Usage: make [options] [target] ...
Options:
  -b, -m                      Ignored for compatibility.
  -B, --alway
```

### make-dry-run swap@2

Slip: swap, "--file build.mk" to "build.mk --file". Command: `make -n build.mk --file all`. Exit 2 (control 0).
J1 fail: the head does not say what to write (T0). Named or placed near the slip in the head: yes. Before the message: 0 bytes of 84.

```text
make: all: No such file or directory
make: *** No rule to make target `all'.  Stop.
```

### make-dry-run swap@3

Slip: swap, "build.mk all" to "all build.mk". Command: `make -n --file all build.mk`. Exit 2 (control 0).
J1 fail: the head does not say what to write (T0). Named or placed near the slip in the head: yes. Before the message: 0 bytes of 84.

```text
make: all: No such file or directory
make: *** No rule to make target `all'.  Stop.
```

## node

### node-check drop-close@16:3

Slip: drop-close, "}" to "". Command: `node --check server.js`. Exit 1 (control 0).
J1 fail: the head does not say what to write (T0). Named or placed near the slip in the head: no (placed far: line 27, +11 from the slip). Before the message: 0 bytes of 199.

```text
$ROOT/work/server.js:27



SyntaxError: Unexpected end of input
    at wrapSafe (node:internal/modules/cjs/loader:1713:18)
    at checkSyntax (node:internal/main/check_syntax:78:3)

Node.js v22.22.3
```

### node-json-parse drop-quote@10:14

Slip: drop-quote, "\"" to "". Command: `node read-config.js settings.json`. Exit 1 (control 0).
J1 fail: the head does not say what to write (T0). Named or placed near the slip in the head: yes. Before the message: 0 bytes of 740.

```text
<anonymous_script>:10
  "limits": {requests": [10, 60], "body": "1mb"},
             ^

SyntaxError: Expected property name or '}' in JSON at position 221 (line 10 column 14)
    at JSON.parse (<anony
```

### node-json-parse drop-quote@10:3

Slip: drop-quote, "\"" to "". Command: `node read-config.js settings.json`. Exit 1 (control 0).
J1 fail: the head does not say what to write (T0). Named or placed near the slip in the head: yes. Before the message: 0 bytes of 735.

```text
<anonymous_script>:10
  limits": {"requests": [10, 60], "body": "1mb"},
  ^

SyntaxError: Expected double-quoted property name in JSON at position 210 (line 10 column 3)
    at JSON.parse (<anonymous>
```

### node-json-parse swap-tokens@8:14

Slip: swap-tokens, "{\"node\": \">=18\"}," to "\">=18\"}, {\"node\":". Command: `node read-config.js settings.json`. Exit 1 (control 0).
J1 fail: the head does not say what to write (T0). Named or placed near the slip in the head: yes. Before the message: 0 bytes of 735.

```text
<anonymous_script>:8
  "engines": ">=18"}, {"node":
                    ^

SyntaxError: Unexpected non-whitespace character after JSON at position 153 (line 8 column 21)
    at JSON.parse (<anonymous>
```

### node-json-parse drop-quote@9:3

Slip: drop-quote, "\"" to "". Command: `node read-config.js settings.json`. Exit 1 (control 0).
J1 fail: the head does not say what to write (T0). Named or placed near the slip in the head: yes. Before the message: 0 bytes of 726.

```text
<anonymous_script>:9
  keywords": ["status", "health", "http"],
  ^

SyntaxError: Expected double-quoted property name in JSON at position 166 (line 9 column 3)
    at JSON.parse (<anonymous>)
    at 
```

## openssl

### openssl-base64 missing-value@3

Slip: missing-value, "release.txt" to "". Command: `openssl base64 -in`. Exit 1 (control 0).
J1 fail: the head does not say what to write (T0). Named or placed near the slip in the head: yes. Before the message: 0 bytes of 4609.

```text
missing file argument for -in
usage: enc -ciphername [-AadePp] [-base64] [-bufsize number] [-debug]
    [-in file] [-iter iterations] [-iv IV] [-K key] [-k password]
    [-kfile file] [-md digest] [-n
```

### openssl-base64 swap@2

Slip: swap, "-in release.txt" to "release.txt -in". Command: `openssl base64 release.txt -in`. Exit 1 (control 0).
J1 fail: the head does not say what to write (T0). Named or placed near the slip in the head: yes. Before the message: 0 bytes of 4608.

```text
unknown option 'release.txt'
usage: enc -ciphername [-AadePp] [-base64] [-bufsize number] [-debug]
    [-in file] [-iter iterations] [-iv IV] [-K key] [-k password]
    [-kfile file] [-md digest] [-no
```

### openssl-dgst swap@1

Slip: swap, "dgst -sha256" to "-sha256 dgst". Command: `openssl -sha256 dgst release.txt`. Exit 0 (control 0).
J1 fail: the head does not say what to write (T0). Named or placed near the slip in the head: yes. Before the message: 0 bytes of 2277.

```text
openssl:Error: '-sha256' is an invalid command.

Standard commands
asn1parse         ca                certhash          ciphers           
cms               crl               crl2pkcs7         dgst  
```

### openssl-base64 subcommand-typo@1:0

Slip: subcommand-typo, "base64" to "abse64". Command: `openssl abse64 -in release.txt`. Exit 0 (control 0).
J1 fail: the head does not say what to write (T0). Named or placed near the slip in the head: yes. Before the message: 0 bytes of 2276.

```text
openssl:Error: 'abse64' is an invalid command.

Standard commands
asn1parse         ca                certhash          ciphers           
cms               crl               crl2pkcs7         dgst   
```

### openssl-base64 subcommand-typo@1:1

Slip: subcommand-typo, "base64" to "bsae64". Command: `openssl bsae64 -in release.txt`. Exit 0 (control 0).
J1 fail: the head does not say what to write (T0). Named or placed near the slip in the head: yes. Before the message: 0 bytes of 2276.

```text
openssl:Error: 'bsae64' is an invalid command.

Standard commands
asn1parse         ca                certhash          ciphers           
cms               crl               crl2pkcs7         dgst   
```

## perl

### perl-compile-check drop-separator@16:14

Slip: drop-separator, ";" to "". Command: `perl -w -c report.pl`. Exit 255 (control 0).
J1 fail: the head does not say what to write (T0). Named or placed near the slip in the head: yes. Before the message: 0 bytes of 596.

```text
Scalar found where operator expected at report.pl line 17, near "$count"
	(Missing semicolon on previous line?)
syntax error at report.pl line 17, near "$count"
Global symbol "%count" requires explici
```

### perl-compile-check drop-open@17:11

Slip: drop-open, "{" to "". Command: `perl -w -c report.pl`. Exit 255 (control 0).
J1 fail: the head does not say what to write (T0). Named or placed near the slip in the head: yes. Before the message: 0 bytes of 594.

```text
Scalar found where operator expected at report.pl line 17, near "$count $_"
	(Missing operator before $_?)
Global symbol "$count" requires explicit package name (did you forget to declare "my $count"?
```

### perl-compile-check drop-open@11:12

Slip: drop-open, "{" to "". Command: `perl -w -c report.pl`. Exit 255 (control 0).
J1 fail: the head does not say what to write (T0). Named or placed near the slip in the head: yes. Before the message: 0 bytes of 473.

```text
Unmatched right curly bracket at report.pl line 12, at end of line
syntax error at report.pl line 12, near "}"
Can't use global @_ in "my" at report.pl line 15, near "= @_"
syntax error at report.pl l
```

### perl-compile-check swap-tokens@17:25

Slip: swap-tokens, "}++ for" to "for }++". Command: `perl -w -c report.pl`. Exit 255 (control 0).
J1 fail: the head does not say what to write (T0). Named or placed near the slip in the head: yes. Before the message: 0 bytes of 436.

```text
Array found where operator expected at report.pl line 17, near "++ @entries"
	(Missing operator before  @entries?)
syntax error at report.pl line 17, near "} for "
Global symbol "@entries" requires ex
```

### perl-compile-check swap-tokens@10:31

Slip: swap-tokens, "=~ /^(\\w+)\\s+(.*)$/" to "/^(\\w+)\\s+(.*)$/ =~". Command: `perl -w -c report.pl`. Exit 255 (control 0).
J1 fail: the head does not say what to write (T0). Named or placed near the slip in the head: yes. Before the message: 0 bytes of 419.

```text
Backslash found where operator expected at report.pl line 10, near ")\"
	(Missing operator before \?)
syntax error at report.pl line 10, near "/^"
Global symbol "@entries" requires explicit package na
```

## python3

### python3-json-tool flag-typo@3:9

Slip: flag-typo, "--sort-keys" to "--sort-kesy". Command: `python3 -m json.tool --sort-kesy config.json`. Exit 2 (control 0).
J1 fail: the head has no error-kind word; neither names nor places the slip. Named or placed near the slip in the head: no. Before the message: 233 bytes of 297.

```text
usage: python -m json.tool [-h] [--sort-keys] [--no-ensure-ascii]
                           [--json-lines]
                           [--indent INDENT | --tab | --no-indent | --compact]
             
```

### python3-json-tool missing-value@2

Slip: missing-value, "json.tool" to "". Command: `python3 -m --sort-keys config.json`. Exit 1 (control 0).
J1 fail: the head has no error-kind word; neither names nor places the slip; does not say what to write (T0). Named or placed near the slip in the head: no. Before the message: ? bytes of 88.

```text
/Applications/Xcode.app/Contents/Developer/usr/bin/python3: No module named --sort-keys
```

### python3-json-tool drop-open@12:13

Slip: drop-open, "[" to "". Command: `python3 -m json.tool --sort-keys config.json`. Exit 1 (control 0).
J1 fail: the head does not say what to write (T0). Named or placed near the slip in the head: no (placed far: line 14, +2 from the slip). Before the message: 0 bytes of 79.

```text
Expecting property name enclosed in double quotes: line 14 column 5 (char 342)
```

### python3-py-compile drop-open@20:17

Slip: drop-open, "(" to "". Command: `python3 -m py_compile inventory.py`. Exit 1 (control 0).
J1 fail: the head has no error-kind word; does not say what to write (T0). Named or placed near the slip in the head: yes. Before the message: 0 bytes of 231.

```text
  File "inventory.py", line 20
    return roundsum(PRICES.get(name, 0) * count for name, count in stock.items()), 2)
                                                                                   
```

### python3-py-compile drop-open@24:18

Slip: drop-open, "[" to "". Command: `python3 -m py_compile inventory.py`. Exit 1 (control 0).
J1 fail: the head has no error-kind word; does not say what to write (T0). Named or placed near the slip in the head: yes. Before the message: 0 bytes of 217.

```text
  File "inventory.py", line 24
    stock = load("bolt, 40", "nut, 3", "washer, 120"])
                                                    ^
SyntaxError: closing parenthesis ']' does not match opening 
```

## ruby

### ruby-syntax drop-open@18:26

Slip: drop-open, "[" to "". Command: `ruby --disable=gems -c tasks.rb`. Exit 1 (control 0).
J1 fail: the head does not say what to write (T0). Named or placed near the slip in the head: yes. Before the message: 0 bytes of 814.

```text
tasks.rb:18: syntax error, unexpected ']'
  def initialize(tasks = ])
                         ^
tasks.rb:19: warning: circular argument reference - tasks
tasks.rb:23: syntax error, unexpected tLAMBEG
```

### ruby-syntax drop-open@27:29

Slip: drop-open, "(" to "". Command: `ruby --disable=gems -c tasks.rb`. Exit 1 (control 0).
J1 fail: the head does not say what to write (T0). Named or placed near the slip in the head: yes. Before the message: 0 bytes of 541.

```text
tasks.rb:27: syntax error, unexpected ')', expecting end
...counts = @tasks.group_by&:done).transform_values(&:size)
...                              ^
tasks.rb:28: syntax error, unexpected tLAMBEG, e
```

### ruby-syntax drop-open@27:54

Slip: drop-open, "(" to "". Command: `ruby --disable=gems -c tasks.rb`. Exit 1 (control 0).
J1 fail: the head does not say what to write (T0). Named or placed near the slip in the head: yes. Before the message: 0 bytes of 411.

```text
tasks.rb:27: syntax error, unexpected ')', expecting end
...&:done).transform_values&:size)
...                              ^
tasks.rb:28: syntax error, unexpected ',', expecting end
...{ open: count
```

### ruby-syntax drop-open@28:25

Slip: drop-open, "(" to "". Command: `ruby --disable=gems -c tasks.rb`. Exit 1 (control 0).
J1 fail: the head does not say what to write (T0). Named or placed near the slip in the head: yes. Before the message: 0 bytes of 285.

```text
tasks.rb:28: syntax error, unexpected ')', expecting =>
...  { open: counts.fetchfalse, 0), done: counts.fetch(true, 0)...
...                              ^
tasks.rb:28: syntax error, unexpected '}',
```

### ruby-syntax swap-tokens@13:23

Slip: swap-tokens, "(#{tags.join(', ')})\"" to "')})\" (#{tags.join(',". Command: `ruby --disable=gems -c tasks.rb`. Exit 1 (control 0).
J1 fail: the head does not say what to write (T0). Named or placed near the slip in the head: yes. Before the message: 0 bytes of 272.

```text
tasks.rb:13: syntax error, unexpected '(', expecting end
    "#{mark} #{title} ')})" (#{tags.join(',
                            ^
tasks.rb:17: class definition in method body
class TaskList
^~~~~~~~~
```

## sqlite3

### sqlite3-init-file swap@3

Slip: swap, "-init schema.sql" to "schema.sql -init". Command: `sqlite3 -bail -safe schema.sql -init :memory:`. Exit 1 (control 0).
J1 fail: the head has no error-kind word; neither names nor places the slip; does not say what to write (T0). Named or placed near the slip in the head: no. Before the message: ? bytes of 24.

```text
cannot open: ":memory:"
```

### sqlite3-init-file swap-tokens@9:25

Slip: swap-tokens, "NULL REFERENCES" to "REFERENCES NULL". Command: `sqlite3 -bail -safe -init schema.sql :memory:`. Exit 1 (control 0).
J1 fail: the head does not say what to write (T0). Named or placed near the slip in the head: no (placed far: line 7, -2 from the slip). Before the message: 0 bytes of 206.

```text
Parse error near line 7 of schema.sql: near "REFERENCES": syntax error
    id INTEGER PRIMARY KEY,   author_id INTEGER NOT REFERENCES NULL authors(id),
                                      error here
```

### sqlite3-init-file swap-tokens@9:13

Slip: swap-tokens, "INTEGER NOT" to "NOT INTEGER". Command: `sqlite3 -bail -safe -init schema.sql :memory:`. Exit 1 (control 0).
J1 fail: the head does not say what to write (T0). Named or placed near the slip in the head: no (placed far: line 7, -2 from the slip). Before the message: 0 bytes of 203.

```text
Parse error near line 7 of schema.sql: near "INTEGER": syntax error
  books (   id INTEGER PRIMARY KEY,   author_id NOT INTEGER NULL REFERENCES auth
                                      error here --
```

### sqlite3-init-file drop-separator@9:52

Slip: drop-separator, "," to "". Command: `sqlite3 -bail -safe -init schema.sql :memory:`. Exit 1 (control 0).
J1 fail: the head does not say what to write (T0). Named or placed near the slip in the head: no (placed far: line 7, -2 from the slip). Before the message: 0 bytes of 201.

```text
Parse error near line 7 of schema.sql: near "title": syntax error
  thor_id INTEGER NOT NULL REFERENCES authors(id)   title TEXT NOT NULL,   year 
                                      error here ---^
```

### sqlite3-init-file drop-close@9:51

Slip: drop-close, ")" to "". Command: `sqlite3 -bail -safe -init schema.sql :memory:`. Exit 1 (control 0).
J1 fail: the head does not say what to write (T0). Named or placed near the slip in the head: no (placed far: line 7, -2 from the slip). Before the message: 0 bytes of 200.

```text
Parse error near line 7 of schema.sql: near "TEXT": syntax error
  d INTEGER NOT NULL REFERENCES authors(id,   title TEXT NOT NULL,   year INTEGE
                                      error here ---^
```

## tar

### tar-list swap@1

Slip: swap, "--list --file" to "--file --list". Command: `tar --file --list notes.tar`. Exit 1 (control 0).
J1 fail: the head has no error-kind word; neither names nor places the slip; does not say what to write (T0). Named or placed near the slip in the head: no. Before the message: ? bytes of 44.

```text
tar: Must specify one of -c, -r, -t, -u, -x
```

### tar-list missing-value@3

Slip: missing-value, "notes.tar" to "". Command: `tar --list --file`. Exit 1 (control 0).
J1 fail: the head does not say what to write (T0p). Named or placed near the slip in the head: yes. Before the message: 0 bytes of 198.

```text
tar: Option --file requires an argument
Usage:
  List:    tar -tf <archive-filename>
  Extract: tar -xf <archive-filename>
  Create:  tar -cf <archive-filename> [filenames...]
  Help:    tar --help
```

### tar-extract-stdout flag-typo@1:2

Slip: flag-typo, "--extract" to "--xetract". Command: `tar --xetract --to-stdout --file notes.tar notes/readme.txt`. Exit 1 (control 0).
J1 fail: the head has no error-kind word; does not say what to write (T0p). Named or placed near the slip in the head: yes. Before the message: 0 bytes of 197.

```text
tar: Option --xetract is not supported
Usage:
  List:    tar -tf <archive-filename>
  Extract: tar -xf <archive-filename>
  Create:  tar -cf <archive-filename> [filenames...]
  Help:    tar --help
```

### tar-extract-stdout flag-typo@1:3

Slip: flag-typo, "--extract" to "--etxract". Command: `tar --etxract --to-stdout --file notes.tar notes/readme.txt`. Exit 1 (control 0).
J1 fail: the head has no error-kind word; does not say what to write (T0p). Named or placed near the slip in the head: yes. Before the message: 0 bytes of 197.

```text
tar: Option --etxract is not supported
Usage:
  List:    tar -tf <archive-filename>
  Extract: tar -xf <archive-filename>
  Create:  tar -cf <archive-filename> [filenames...]
  Help:    tar --help
```

### tar-extract-stdout flag-typo@1:4

Slip: flag-typo, "--extract" to "--exrtact". Command: `tar --exrtact --to-stdout --file notes.tar notes/readme.txt`. Exit 1 (control 0).
J1 fail: the head has no error-kind word; does not say what to write (T0p). Named or placed near the slip in the head: yes. Before the message: 0 bytes of 197.

```text
tar: Option --exrtact is not supported
Usage:
  List:    tar -tf <archive-filename>
  Extract: tar -xf <archive-filename>
  Create:  tar -cf <archive-filename> [filenames...]
  Help:    tar --help
```

## Accepted slips

These slips ran and exited as the control did, and did not both write an error to stderr and
change stdout: the tool took the slipped input. They are findings. Each shows its stdout against
the control's (- control, + slip).

### awk-program-file drop-separator@1:72

Slip: drop-separator, "," to "". Command: `awk -F , -f report.awk sales.csv`. Exit 0, as the control's. Stdout equals the control's.

### awk-program-file swap-tokens@1:3

Slip: swap-tokens, "Sum sales" to "sales Sum". Command: `awk -F , -f report.awk sales.csv`. Exit 0, as the control's. Stdout equals the control's.

### awk-program-file swap-tokens@12:22

Slip: swap-tokens, "%5d units" to "units %5d". Command: `awk -F , -f report.awk sales.csv`. Exit 0, as the control's.

```text
- north    340 units     25.00
- south    120 units     12.00
- east      75 units      9.75
+ north  units   340     25.00
+ south  units   120     12.00
+ east   units    75      9.75
  skipped 1 short lines
```

### awk-program-file swap-tokens@14:33

Slip: swap-tokens, "short lines\\n\"," to "lines\\n\", short". Command: `awk -F , -f report.awk sales.csv`. Exit 0, as the control's.

```text
  north    340 units     25.00
  south    120 units     12.00
  east      75 units      9.75
- skipped 1 short lines
+ skipped 1 lines
```

### bash-syntax drop-close@15:22

Slip: drop-close, "]" to "". Command: `bash -n deploy.sh`. Exit 0, as the control's. Stdout equals the control's.

### bash-syntax drop-open@6:30

Slip: drop-open, "[" to "". Command: `bash -n deploy.sh`. Exit 0, as the control's. Stdout equals the control's.

### bash-syntax drop-open@6:43

Slip: drop-open, "[" to "". Command: `bash -n deploy.sh`. Exit 0, as the control's. Stdout equals the control's.

### bash-syntax drop-separator@17:62

Slip: drop-separator, ";" to "". Command: `bash -n deploy.sh`. Exit 0, as the control's. Stdout equals the control's.

### bash-syntax drop-quote@5:8

Slip: drop-quote, "\"" to "". Command: `bash -n deploy.sh`. Exit 0, as the control's. Stdout equals the control's.

### bash-syntax drop-quote@5:30

Slip: drop-quote, "\"" to "". Command: `bash -n deploy.sh`. Exit 0, as the control's. Stdout equals the control's.

### bash-syntax swap-tokens@2:19

Slip: swap-tokens, "each host." to "host. each". Command: `bash -n deploy.sh`. Exit 0, as the control's. Stdout equals the control's.

### bash-syntax swap-tokens@2:64

Slip: swap-tokens, "never run." to "run. never". Command: `bash -n deploy.sh`. Exit 0, as the control's. Stdout equals the control's.

### bash-syntax swap-tokens@3:1

Slip: swap-tokens, "set -euo" to "-euo set". Command: `bash -n deploy.sh`. Exit 0, as the control's. Stdout equals the control's.

### bash-syntax swap-tokens@8:9

Slip: swap-tokens, "printf '%s" to "'%s printf". Command: `bash -n deploy.sh`. Exit 0, as the control's. Stdout equals the control's.

### bash-syntax swap-tokens@8:16

Slip: swap-tokens, "'%s %s\\n'" to "%s\\n' '%s". Command: `bash -n deploy.sh`. Exit 0, as the control's. Stdout equals the control's.

### bash-syntax swap-tokens@13:9

Slip: swap-tokens, "\"no build" to "build \"no". Command: `bash -n deploy.sh`. Exit 0, as the control's. Stdout equals the control's.

### bash-syntax swap-tokens@17:13

Slip: swap-tokens, "\"deploy $build" to "$build \"deploy". Command: `bash -n deploy.sh`. Exit 0, as the control's. Stdout equals the control's.

### bash-syntax swap-tokens@17:45

Slip: swap-tokens, "${ports[$host]}\" ;;" to ";; ${ports[$host]}\"". Command: `bash -n deploy.sh`. Exit 0, as the control's. Stdout equals the control's.

### clang-syntax-only swap@3

Slip: swap, "-Wall stats.c" to "stats.c -Wall". Command: `clang -fsyntax-only -std=c11 stats.c -Wall`. Exit 0, as the control's. Stdout equals the control's.

### clang-syntax-only swap-tokens@1:4

Slip: swap-tokens, "Mean and" to "and Mean". Command: `clang -fsyntax-only -std=c11 -Wall stats.c`. Exit 0, as the control's. Stdout equals the control's.

### clang-syntax-only swap-tokens@1:22

Slip: swap-tokens, "a fixed" to "fixed a". Command: `clang -fsyntax-only -std=c11 -Wall stats.c`. Exit 0, as the control's. Stdout equals the control's.

### curl-file-url swap@4

Slip: swap, "--silent --show-error" to "--show-error --silent". Command: `curl --proto =file --fail --show-error --silent --max-time 5 --output page.txt 'file://$ROOT/work/page.html'`. Exit 0, as the control's. Stdout equals the control's.

### curl-config drop-close@12:46

Slip: drop-close, ")" to "". Command: `curl --proto =file --config request.cfg`. Exit 0, as the control's. Stdout equals the control's.

### curl-config drop-open@12:32

Slip: drop-open, "(" to "". Command: `curl --proto =file --config request.cfg`. Exit 0, as the control's. Stdout equals the control's.

### curl-config drop-separator@11:27

Slip: drop-separator, ";" to "". Command: `curl --proto =file --config request.cfg`. Exit 0, as the control's. Stdout equals the control's.

### curl-config drop-quote@10:35

Slip: drop-quote, "\"" to "". Command: `curl --proto =file --config request.cfg`. Exit 0, as the control's. Stdout equals the control's.

### curl-config drop-quote@12:14

Slip: drop-quote, "\"" to "". Command: `curl --proto =file --config request.cfg`. Exit 0, as the control's. Stdout equals the control's.

### curl-config swap-tokens@1:19

Slip: swap-tokens, "the nightly" to "nightly the". Command: `curl --proto =file --config request.cfg`. Exit 0, as the control's. Stdout equals the control's.

### curl-config swap-tokens@2:20

Slip: swap-tokens, "long option" to "option long". Command: `curl --proto =file --config request.cfg`. Exit 0, as the control's. Stdout equals the control's.

### curl-config swap-tokens@2:40

Slip: swap-tokens, "its dashes." to "dashes. its". Command: `curl --proto =file --config request.cfg`. Exit 0, as the control's. Stdout equals the control's.

### curl-config swap-tokens@10:8

Slip: swap-tokens, "= \"Accept:" to "\"Accept: =". Command: `curl --proto =file --config request.cfg`. Exit 0, as the control's. Stdout equals the control's.

### curl-config swap-tokens@10:10

Slip: swap-tokens, "\"Accept: application/json\"" to "application/json\" \"Accept:". Command: `curl --proto =file --config request.cfg`. Exit 0, as the control's. Stdout equals the control's.

### curl-config swap-tokens@11:8

Slip: swap-tokens, "= \"X-Check:" to "\"X-Check: =". Command: `curl --proto =file --config request.cfg`. Exit 0, as the control's. Stdout equals the control's.

### curl-config swap-tokens@11:20

Slip: swap-tokens, "nightly; source=cron\"" to "source=cron\" nightly;". Command: `curl --proto =file --config request.cfg`. Exit 0, as the control's. Stdout equals the control's.

### curl-config swap-tokens@12:14

Slip: swap-tokens, "\"health-check/1.2 (team," to "(team, \"health-check/1.2". Command: `curl --proto =file --config request.cfg`. Exit 0, as the control's. Stdout equals the control's.

### curl-config swap-tokens@13:11

Slip: swap-tokens, "= \"%{response_code}" to "\"%{response_code} =". Command: `curl --proto =file --config request.cfg`. Exit 0, as the control's.

```text
- 000 0
+ 000 = 0
```

### dash-syntax drop-quote@12:34

Slip: drop-quote, "'" to "". Command: `dash -n install.sh`. Exit 0, as the control's. Stdout equals the control's.

### dash-syntax swap-tokens@2:1

Slip: swap-tokens, "# Install" to "Install #". Command: `dash -n install.sh`. Exit 0, as the control's. Stdout equals the control's.

### dash-syntax swap-tokens@2:11

Slip: swap-tokens, "the config" to "config the". Command: `dash -n install.sh`. Exit 0, as the control's. Stdout equals the control's.

### dash-syntax swap-tokens@3:1

Slip: swap-tokens, "set -eu" to "-eu set". Command: `dash -n install.sh`. Exit 0, as the control's. Stdout equals the control's.

### dash-syntax swap-tokens@8:9

Slip: swap-tokens, "printf '%s\\n'" to "'%s\\n' printf". Command: `dash -n install.sh`. Exit 0, as the control's. Stdout equals the control's.

### dash-syntax swap-tokens@10:1

Slip: swap-tokens, "check_prefix() {" to "{ check_prefix()". Command: `dash -n install.sh`. Exit 0, as the control's. Stdout equals the control's.

### dash-syntax swap-tokens@11:6

Slip: swap-tokens, "[ -z" to "-z [". Command: `dash -n install.sh`. Exit 0, as the control's. Stdout equals the control's.

### dash-syntax swap-tokens@11:28

Slip: swap-tokens, "! -d" to "-d !". Command: `dash -n install.sh`. Exit 0, as the control's. Stdout equals the control's.

### dash-syntax swap-tokens@12:5

Slip: swap-tokens, "say \"no" to "\"no say". Command: `dash -n install.sh`. Exit 0, as the control's. Stdout equals the control's.

### dash-syntax swap-tokens@16:17

Slip: swap-tokens, "exit 1" to "1 exit". Command: `dash -n install.sh`. Exit 0, as the control's. Stdout equals the control's.

### git-diff-stat swap@3

Slip: swap, "--stat a.txt" to "a.txt --stat". Command: `git diff --no-index a.txt --stat b.txt`. Exit 1, as the control's. Stdout equals the control's.

### git-diff-stat swap@4

Slip: swap, "a.txt b.txt" to "b.txt a.txt". Command: `git diff --no-index --stat b.txt a.txt`. Exit 1, as the control's.

```text
-  a.txt => b.txt | 2 +-
+  b.txt => a.txt | 2 +-
   1 file changed, 1 insertion(+), 1 deletion(-)
```

### git-apply-stat swap@2

Slip: swap, "--stat change.diff" to "change.diff --stat". Command: `git apply change.diff --stat`. Exit 0, as the control's. Stdout equals the control's.

### git-apply-stat swap-tokens@1:1

Slip: swap-tokens, "diff --git" to "--git diff". Command: `git apply --stat change.diff`. Exit 0, as the control's. Stdout equals the control's.

### git-apply-stat swap-tokens@1:6

Slip: swap-tokens, "--git a/fruit.txt" to "a/fruit.txt --git". Command: `git apply --stat change.diff`. Exit 0, as the control's. Stdout equals the control's.

### git-apply-stat swap-tokens@1:12

Slip: swap-tokens, "a/fruit.txt b/fruit.txt" to "b/fruit.txt a/fruit.txt". Command: `git apply --stat change.diff`. Exit 0, as the control's. Stdout equals the control's.

### git-apply-stat swap-tokens@2:1

Slip: swap-tokens, "index 3b5c4e1..8d2f0a7" to "3b5c4e1..8d2f0a7 index". Command: `git apply --stat change.diff`. Exit 0, as the control's. Stdout equals the control's.

### git-apply-stat swap-tokens@2:7

Slip: swap-tokens, "3b5c4e1..8d2f0a7 100644" to "100644 3b5c4e1..8d2f0a7". Command: `git apply --stat change.diff`. Exit 0, as the control's. Stdout equals the control's.

### git-apply-stat swap-tokens@5:1

Slip: swap-tokens, "@@ -1,3" to "-1,3 @@". Command: `git apply --stat change.diff`. Exit 0, as the control's.

```text
-  fruit.txt |    2 +-
-  1 file changed, 1 insertion(+), 1 deletion(-)
+  fruit.txt |    0 
+  1 file changed, 0 insertions(+), 0 deletions(-)
```

### git-apply-stat swap-tokens@5:4

Slip: swap-tokens, "-1,3 +1,3" to "+1,3 -1,3". Command: `git apply --stat change.diff`. Exit 0, as the control's.

```text
-  fruit.txt |    2 +-
-  1 file changed, 1 insertion(+), 1 deletion(-)
+  fruit.txt |    0 
+  1 file changed, 0 insertions(+), 0 deletions(-)
```

### git-config-list swap-tokens@1:10

Slip: swap-tokens, "settings for" to "for settings". Command: `git config --file settings.cfg --list`. Exit 0, as the control's. Stdout equals the control's.

### git-config-list swap-tokens@1:33

Slip: swap-tokens, "copy into" to "into copy". Command: `git config --file settings.cfg --list`. Exit 0, as the control's. Stdout equals the control's.

### git-config-list swap-tokens@11:7

Slip: swap-tokens, "\"log --oneline" to "--oneline \"log". Command: `git config --file settings.cfg --list`. Exit 0, as the control's.

```text
  core.editor=vi
  core.autocrlf=input
  core.whitespace=trailing-space,space-before-tab
  user.name=Sam Example
  user.email=sam@example.com
  alias.st=status --short
- alias.lg=log --oneline --graph --decorate
+ alias.lg=--oneline log --graph --decorate
  diff.json.textconv=jq --sort-keys .
  branch.main.remote=origin
  branch.main.merge=refs/heads/main
  color.ui=auto
```

### git-config-list swap-tokens@11:12

Slip: swap-tokens, "--oneline --graph" to "--graph --oneline". Command: `git config --file settings.cfg --list`. Exit 0, as the control's.

```text
  core.editor=vi
  core.autocrlf=input
  core.whitespace=trailing-space,space-before-tab
  user.name=Sam Example
  user.email=sam@example.com
  alias.st=status --short
- alias.lg=log --oneline --graph --decorate
+ alias.lg=log --graph --oneline --decorate
  diff.json.textconv=jq --sort-keys .
  branch.main.remote=origin
  branch.main.merge=refs/heads/main
  color.ui=auto
```

### git-grep-no-index missing-operand@7

Slip: missing-operand, "notes.md" to "". Command: `git grep --no-index --line-number -e TODO --`. Exit 0, as the control's.

```text
  notes.md:6:- TODO: document the new retry flag.
  notes.md:11:- TODO: link the migration guide.
+ roadmap.md:4:- TODO: decide on the plugin format.
```

### go-vet swap-tokens@1:4

Slip: swap-tokens, "Package shapes" to "shapes Package". Command: `go vet .`. Exit 0, as the control's. Stdout equals the control's.

### go-vet swap-tokens@1:29

Slip: swap-tokens, "geometry helpers." to "helpers. geometry". Command: `go vet .`. Exit 0, as the control's. Stdout equals the control's.

### go-list missing-operand@4

Slip: missing-operand, "." to "". Command: `go list -f '{{.ImportPath}} {{len .GoFiles}}'`. Exit 0, as the control's. Stdout equals the control's.

### gofmt-list drop-separator@26:30

Slip: drop-separator, "," to "". Command: `gofmt -l -e shapes.go`. Exit 0, as the control's. Stdout equals the control's.

### gofmt-list swap-tokens@1:88

Slip: swap-tokens, "at once." to "once. at". Command: `gofmt -l -e shapes.go`. Exit 0, as the control's. Stdout equals the control's.

### gofmt-list swap-tokens@16:22

Slip: swap-tokens, "[]Point {" to "{ []Point". Command: `gofmt -l -e shapes.go`. Exit 0, as the control's.

```text
+ shapes.go
```

### gofmt-list swap-tokens@22:17

Slip: swap-tokens, "Point{4, 1}}," to "1}}, Point{4,". Command: `gofmt -l -e shapes.go`. Exit 0, as the control's.

```text
+ shapes.go
```

### jq-args missing-operand@5

Slip: missing-operand, "data.json" to "". Command: `jq --sort-keys --indent 1 '.items | map(.name)'`. Exit 0, as the control's.

```text
- [
-  "apple",
-  "pear"
- ]
```

### jq-args swap@2

Slip: swap, "--indent 1" to "1 --indent". Command: `jq --sort-keys 1 --indent '.items | map(.name)' data.json`. Exit 0, as the control's.

```text
- [
-  "apple",
-  "pear"
- ]
+ 1
```

### jq-args swap@3

Slip: swap, "1 .items | map(.name)" to ".items | map(.name) 1". Command: `jq --sort-keys --indent '.items | map(.name)' 1 data.json`. Exit 0, as the control's.

```text
- [
-  "apple",
-  "pear"
- ]
+ 1
```

### jq-from-file swap@2

Slip: swap, "--from-file report.jq" to "report.jq --from-file". Command: `jq --raw-output report.jq --from-file orders.json`. Exit 0, as the control's. Stdout equals the control's.

### jq-from-file swap-tokens@1:9

Slip: swap-tokens, "spent per" to "per spent". Command: `jq --raw-output --from-file report.jq orders.json`. Exit 0, as the control's. Stdout equals the control's.

### jq-arg missing-operand@6

Slip: missing-operand, "data.json" to "". Command: `jq --raw-output --arg want pear '.items[] | select(.name == $want) | .size'`. Exit 0, as the control's.

```text
- 5
```

### make-dry-run drop-open@12:2

Slip: drop-open, "(" to "". Command: `make -n --file build.mk all`. Exit 0, as the control's.

```text
- cc -O2 -Wall -c main.c -o main.o
- cc -O2 -Wall -c parse.c -o parse.o
  cc -O2 -Wall -c report.c -o report.o
- cc -O2 -Wall -o report main.o parse.o report.o
+ cc   report.o   -o report
```

### make-dry-run drop-open@13:3

Slip: drop-open, "(" to "". Command: `make -n --file build.mk all`. Exit 0, as the control's.

```text
  cc -O2 -Wall -c main.c -o main.o
  cc -O2 -Wall -c parse.c -o parse.o
  cc -O2 -Wall -c report.c -o report.o
- cc -O2 -Wall -o report main.o parse.o report.o
+ C) -O2 -Wall -o report main.o parse.o report.o
```

### make-dry-run drop-open@16:3

Slip: drop-open, "(" to "". Command: `make -n --file build.mk all`. Exit 0, as the control's.

```text
- cc -O2 -Wall -c main.c -o main.o
- cc -O2 -Wall -c parse.c -o parse.o
- cc -O2 -Wall -c report.c -o report.o
+ C) -O2 -Wall -c main.c -o main.o
+ C) -O2 -Wall -c parse.c -o parse.o
+ C) -O2 -Wall -c report.c -o report.o
  cc -O2 -Wall -o report main.o parse.o report.o
```

### make-dry-run drop-open@16:9

Slip: drop-open, "(" to "". Command: `make -n --file build.mk all`. Exit 0, as the control's.

```text
- cc -O2 -Wall -c main.c -o main.o
- cc -O2 -Wall -c parse.c -o parse.o
- cc -O2 -Wall -c report.c -o report.o
+ cc FLAGS) -c main.c -o main.o
+ cc FLAGS) -c parse.c -o parse.o
+ cc FLAGS) -c report.c -o report.o
  cc -O2 -Wall -o report main.o parse.o report.o
```

### make-dry-run drop-open@22:5

Slip: drop-open, "(" to "". Command: `make -n --file build.mk all`. Exit 0, as the control's. Stdout equals the control's.

### make-dry-run swap-tokens@1:13

Slip: swap-tokens, "report tool." to "tool. report". Command: `make -n --file build.mk all`. Exit 0, as the control's. Stdout equals the control's.

### make-dry-run swap-tokens@1:58

Slip: swap-tokens, "printed, never" to "never printed,". Command: `make -n --file build.mk all`. Exit 0, as the control's. Stdout equals the control's.

### make-dry-run swap-tokens@2:9

Slip: swap-tokens, "?= cc" to "cc ?=". Command: `make -n --file build.mk all`. Exit 0, as the control's. Stdout equals the control's.

### make-dry-run swap-tokens@4:19

Slip: swap-tokens, "parse.c report.c" to "report.c parse.c". Command: `make -n --file build.mk all`. Exit 0, as the control's.

```text
  cc -O2 -Wall -c main.c -o main.o
- cc -O2 -Wall -c parse.c -o parse.o
  cc -O2 -Wall -c report.c -o report.o
- cc -O2 -Wall -o report main.o parse.o report.o
+ cc -O2 -Wall -c parse.c -o parse.o
+ cc -O2 -Wall -o report main.o report.o parse.o
```

### make-dry-run swap-tokens@10:1

Slip: swap-tokens, "all: $(TARGET)" to "$(TARGET) all:". Command: `make -n --file build.mk all`. Exit 0, as the control's.

```text
- cc -O2 -Wall -c main.c -o main.o
- cc -O2 -Wall -c parse.c -o parse.o
- cc -O2 -Wall -c report.c -o report.o
- cc -O2 -Wall -o report main.o parse.o report.o
+ make: Nothing to be done for `all'.
```

### make-dry-run swap-tokens@13:21

Slip: swap-tokens, "$@ $^" to "$^ $@". Command: `make -n --file build.mk all`. Exit 0, as the control's.

```text
  cc -O2 -Wall -c main.c -o main.o
  cc -O2 -Wall -c parse.c -o parse.o
  cc -O2 -Wall -c report.c -o report.o
- cc -O2 -Wall -o report main.o parse.o report.o
+ cc -O2 -Wall -o main.o parse.o report.o report
```

### make-dry-run swap-tokens@15:1

Slip: swap-tokens, "%.o: %.c" to "%.c %.o:". Command: `make -n --file build.mk all`. Exit 0, as the control's.

```text
- cc -O2 -Wall -c main.c -o main.o
- cc -O2 -Wall -c parse.c -o parse.o
- cc -O2 -Wall -c report.c -o report.o
+ cc -O2 -Wall -c  -o main.o
+ cc -O2 -Wall -c  -o parse.o
+ cc -O2 -Wall -c  -o report.o
  cc -O2 -Wall -o report main.o parse.o report.o
```

### make-dry-run swap-tokens@16:21

Slip: swap-tokens, "$< -o" to "-o $<". Command: `make -n --file build.mk all`. Exit 0, as the control's.

```text
- cc -O2 -Wall -c main.c -o main.o
- cc -O2 -Wall -c parse.c -o parse.o
- cc -O2 -Wall -c report.c -o report.o
+ cc -O2 -Wall -c -o main.c main.o
+ cc -O2 -Wall -c -o parse.c parse.o
+ cc -O2 -Wall -c -o report.c report.o
  cc -O2 -Wall -o report main.o parse.o report.o
```

### make-dry-run swap-tokens@16:24

Slip: swap-tokens, "-o $@" to "$@ -o". Command: `make -n --file build.mk all`. Exit 0, as the control's.

```text
- cc -O2 -Wall -c main.c -o main.o
- cc -O2 -Wall -c parse.c -o parse.o
- cc -O2 -Wall -c report.c -o report.o
+ cc -O2 -Wall -c main.c main.o -o
+ cc -O2 -Wall -c parse.c parse.o -o
+ cc -O2 -Wall -c report.c report.o -o
  cc -O2 -Wall -o report main.o parse.o report.o
```

### make-dry-run swap-tokens@19:11

Slip: swap-tokens, "$(TARGET).tgz $(TARGET)" to "$(TARGET) $(TARGET).tgz". Command: `make -n --file build.mk all`. Exit 0, as the control's. Stdout equals the control's.

### make-dry-run swap-tokens@21:1

Slip: swap-tokens, "check: all" to "all check:". Command: `make -n --file build.mk all`. Exit 0, as the control's.

```text
  cc -O2 -Wall -c main.c -o main.o
  cc -O2 -Wall -c parse.c -o parse.o
  cc -O2 -Wall -c report.c -o report.o
  cc -O2 -Wall -o report main.o parse.o report.o
+ ./report --self-test; echo 'checked'
```

### node-check drop-separator@15:11

Slip: drop-separator, ";" to "". Command: `node --check server.js`. Exit 0, as the control's. Stdout equals the control's.

### node-check drop-separator@23:84

Slip: drop-separator, ";" to "". Command: `node --check server.js`. Exit 0, as the control's. Stdout equals the control's.

### node-check swap-tokens@2:18

Slip: swap-tokens, "server. Checked" to "Checked server.". Command: `node --check server.js`. Exit 0, as the control's. Stdout equals the control's.

### node-check swap-tokens@2:26

Slip: swap-tokens, "Checked with" to "with Checked". Command: `node --check server.js`. Exit 0, as the control's. Stdout equals the control's.

### node-check swap-tokens@2:45

Slip: swap-tokens, "--check`; never" to "never --check`;". Command: `node --check server.js`. Exit 0, as the control's. Stdout equals the control's.

### openssl-dgst missing-operand@3

Slip: missing-operand, "release.txt" to "". Command: `openssl dgst -sha256`. Exit 0, as the control's.

```text
- SHA256(release.txt)= 8592495a14b5927459e57604f42e0dc0514a997c5cebfb885046370da84e3550
+ e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855
```

### perl-compile-check swap-tokens@11:35

Slip: swap-tokens, "msg =>" to "=> msg". Command: `perl -w -c report.pl`. Exit 0, as the control's. Stdout equals the control's.

### perl-compile-check swap-tokens@11:39

Slip: swap-tokens, "=> $msg" to "$msg =>". Command: `perl -w -c report.pl`. Exit 0, as the control's. Stdout equals the control's.

### python3-py-compile drop-separator@24:24

Slip: drop-separator, "," to "". Command: `python3 -m py_compile inventory.py`. Exit 0, as the control's. Stdout equals the control's.

### python3-py-compile drop-separator@25:41

Slip: drop-separator, ";" to "". Command: `python3 -m py_compile inventory.py`. Exit 0, as the control's. Stdout equals the control's.

### ruby-syntax drop-separator@13:37

Slip: drop-separator, "," to "". Command: `ruby --disable=gems -c tasks.rb`. Exit 0, as the control's. Stdout equals the control's.

### ruby-syntax swap-tokens@1:35

Slip: swap-tokens, "ruby -c;" to "-c; ruby". Command: `ruby --disable=gems -c tasks.rb`. Exit 0, as the control's. Stdout equals the control's.

### ruby-syntax swap-tokens@1:52

Slip: swap-tokens, "names only." to "only. names". Command: `ruby --disable=gems -c tasks.rb`. Exit 0, as the control's. Stdout equals the control's.

### tar-extract-stdout missing-operand@5

Slip: missing-operand, "notes/readme.txt" to "". Command: `tar --extract --to-stdout --file notes.tar`. Exit 0, as the control's.

```text
  # Notes
  
  Keep this folder small.
+ milk
+ eggs
+ bread
+ Call the plumber on Monday.
```
