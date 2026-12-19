#!/bin/sh
# Adapted from throwline's scripts/dist.sh (Apache-2.0); see NOTICE.
#
# Build the release archives into dist/: VERSION=v1.2.3 sh scripts/dist.sh
#
#   dist/slipcatch_<version>_<os>_<arch>.tar.gz   linux and darwin, amd64 and arm64
#   dist/SHA256SUMS                               for sha256sum -c or shasum -a 256 -c
#
# Each archive holds one folder of the same name with slipcatch, LICENSE, NOTICE, README.md and
# CHANGELOG.md. The release workflow (.github/workflows/release.yml) runs this on a tag. It
# replaces earlier archives and SHA256SUMS in dist/ and leaves other files there alone.
#
# The version: the binaries get VERSION without its leading v through -ldflags -X, so
# `slipcatch version` prints "slipcatch 1.2.3". The binary for this machine is checked for that.
#
# Reproducible as far as the tools allow: the binaries are built with -trimpath and CGO off, so the
# same commit and Go version give the same bytes. The archives list their entries in a fixed
# order, owned by root (0), with fixed modes and every time set to SOURCE_DATE_EPOCH (the commit
# time of HEAD unless set), in ustar format; gzip leaves out the name and time. GNU tar and gzip
# (Linux) and bsdtar and Apple's gzip (macOS) compress differently, so archives match from run to
# run on one kind of machine, not across the two.
set -eu

fail() {
	echo "dist: $*" >&2
	exit 1
}

root=$(cd "$(dirname "$0")/.." && pwd -P)
cd "$root"

version=${VERSION:-}
[ -n "$version" ] || fail "set VERSION, as in: VERSION=v1.2.3 sh scripts/dist.sh"
# v<major>.<minor>.<patch> and an optional -suffix of letters, digits, dots and hyphens; no build
# metadata and no leading zeros.
if ! printf '%s\n' "$version" | grep -Eq '^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)(-[0-9A-Za-z][0-9A-Za-z.-]*)?$'; then
	fail "write VERSION as v1.2.3 or v1.2.3-rc.1; $version is neither"
fi
[ "$(printf '%s\n' "$version" | wc -l | tr -d ' ')" = 1 ] || fail "write VERSION on one line"
bare=${version#v}

epoch=${SOURCE_DATE_EPOCH:-}
if [ -z "$epoch" ]; then
	epoch=$(git log -1 --format=%ct 2>/dev/null) || fail "set SOURCE_DATE_EPOCH; HEAD's commit time could not be read"
fi
case $epoch in '' | *[!0-9]*) fail "set SOURCE_DATE_EPOCH to seconds since 1970; $epoch is not that" ;; esac

# touch -t wants [[CC]YY]MMDDhhmm[.SS]; GNU date reads @<epoch>, BSD date takes -r.
if date -u -d "@0" >/dev/null 2>&1; then
	stamp=$(date -u -d "@$epoch" +%Y%m%d%H%M.%S)
else
	stamp=$(date -u -r "$epoch" +%Y%m%d%H%M.%S)
fi

if command -v sha256sum >/dev/null 2>&1; then
	sum() { sha256sum "$@"; }
elif command -v shasum >/dev/null 2>&1; then
	sum() { shasum -a 256 "$@"; }
else
	fail "install sha256sum or shasum; neither was found"
fi

# Owner, time and metadata options differ between GNU tar and bsdtar.
case $(tar --version 2>/dev/null | head -n 1) in
*"GNU tar"*)
	tarflags="--format=ustar --no-recursion --owner=root:0 --group=root:0 --mtime=@$epoch"
	;;
*bsdtar*)
	tarflags="--format=ustar --no-recursion --uid 0 --uname root --gid 0 --gname root --no-mac-metadata --no-xattrs --no-acls --no-fflags"
	;;
*) fail "install GNU tar or bsdtar; found: $(tar --version 2>&1 | head -n 1)" ;;
esac
# Apple's tar would otherwise add ._ files for extended attributes.
COPYFILE_DISABLE=1
export COPYFILE_DISABLE

docs="CHANGELOG.md LICENSE NOTICE README.md"
for f in $docs; do
	[ -f "$f" ] || fail "add $f; every archive carries it"
done

# The same Go settings as the Makefile: the local toolchain only, and Go's own per-user build cache
# unless GOCACHE is set (never a shared folder such as /tmp/gocache).
GOTOOLCHAIN=${GOTOOLCHAIN:-local}
export GOTOOLCHAIN

mkdir -p dist
rm -f dist/slipcatch_*.tar.gz dist/SHA256SUMS
stage=$(mktemp -d "${TMPDIR:-/tmp}/slipcatch-dist.XXXXXX")
trap 'rm -rf "$stage"' EXIT
trap 'exit 1' INT TERM

hostos=$(go env GOHOSTOS)
hostarch=$(go env GOHOSTARCH)
for target in linux/amd64 linux/arm64 darwin/amd64 darwin/arm64; do
	os=${target%/*}
	arch=${target#*/}
	name="slipcatch_${version}_${os}_${arch}"
	dir="$stage/$name"
	mkdir "$dir"
	echo "dist: building $name"
	GOOS=$os GOARCH=$arch CGO_ENABLED=0 go build -trimpath \
		-ldflags "-s -w -X github.com/ravistakumar/slipcatch/internal/cli.Version=$bare" \
		-o "$dir/slipcatch" ./cmd/slipcatch
	if [ "$os/$arch" = "$hostos/$hostarch" ]; then
		got=$("$dir/slipcatch" version)
		[ "$got" = "slipcatch $bare" ] || fail "$name reports \"$got\", not \"slipcatch $bare\""
		"$dir/slipcatch" lint cases >/dev/null || fail "$name: the cases in cases/ do not pass its lint"
	fi
	# shellcheck disable=SC2086 # docs is a list of file names without spaces
	cp $docs "$dir/"
	chmod 0755 "$dir" "$dir/slipcatch"
	TZ=UTC0 touch -t "$stamp" "$dir" "$dir/slipcatch"
	for f in $docs; do
		chmod 0644 "$dir/$f"
		TZ=UTC0 touch -t "$stamp" "$dir/$f"
	done
	# Entries named one by one, sorted bytewise, so no folder order leaks in.
	# shellcheck disable=SC2086 # tarflags is a list of options
	(cd "$stage" && tar -c -f - $tarflags \
		"$name" "$name/CHANGELOG.md" "$name/LICENSE" "$name/NOTICE" "$name/README.md" "$name/slipcatch") |
		gzip -n -9 >"dist/$name.tar.gz"
done

(cd dist && LC_ALL=C ls slipcatch_*.tar.gz | while read -r f; do sum "$f"; done) >"$stage/SHA256SUMS"
mv "$stage/SHA256SUMS" dist/SHA256SUMS
echo "dist: wrote $(LC_ALL=C ls dist/slipcatch_*.tar.gz | wc -l | tr -d ' ') archives and SHA256SUMS to dist/:"
cat dist/SHA256SUMS
