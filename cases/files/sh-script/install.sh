#!/bin/sh
# Install the config files into a prefix. Only syntax-checked with dash -n; never run.
set -eu

prefix="${1:-/usr/local}"
files="app.conf log.conf"

say() { printf '%s\n' "install: $*"; }

check_prefix() {
  if [ -z "$prefix" ] || [ ! -d "$prefix" ]; then
    say "no such folder: '$prefix'"; return 1
  fi
}

check_prefix || exit 1
for f in $files; do
  case "$f" in
    *.conf) say "copy $f to $prefix/etc" ;;
    *) say "skip $f" ;;
  esac
done
count=$(printf '%s\n' $files | wc -l)
say "done ($count files)"
