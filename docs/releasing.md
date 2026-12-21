# Releasing slipcatch

For the maintainer. No release has been made yet; this is the procedure for the first one and the
ones after it. The release workflow has never run.

A release is a tag `vX.Y.Z` on a commit of `main`. Pushing the tag starts
[.github/workflows/release.yml](../.github/workflows/release.yml), which:

1. runs `make check`, the Linux namespace test, the end-to-end script, the demo check and the link
   check on macOS and on Ubuntu 24.04 and 26.04 (not the `cases` job of CI);
2. refuses a tag whose commit is not on `main`, and a tag with no section in `CHANGELOG.md`;
3. builds the archives with [scripts/dist.sh](../scripts/dist.sh), which checks that the binary for
   the build machine's own system reports the tag's version, and checks their sums;
4. creates a **draft** release with the archives, `SHA256SUMS` and the tag's `CHANGELOG.md` section
   as its notes.

Nothing is published until you publish the draft. The workflow never pushes, tags or marks a
release as latest.

Versions follow [Semantic Versioning](https://semver.org/): `vX.Y.Z`, or `vX.Y.Z-suffix` (for
example `v0.1.0-rc.1`) for a pre-release, which the workflow marks as one. The workflow and
`scripts/dist.sh` accept nothing else.

## Where the version comes from

`scripts/dist.sh` puts the tag, without its `v`, into the binary, so a release of `v0.1.0` says
`slipcatch 0.1.0`. Any other build reports the version Go stamped, without its `v`: the tag for
`go install ...@v0.1.0`, a pseudo-version such as `0.0.0-<date>-<commit>` for a build from a
commit with no tag, or `0.1.0-dev` when the build carries no version, as a build from a copy of
the source without its git history does. Every run records it as `lab` in `runs.jsonl`.

Three files carry the version by hand: `plugin.json`, `.claude-plugin/plugin.json` and
`metadata.version` in `skills/test-cli-error-messages/SKILL.md`. No check compares them with the
tag.

## A trial run

Before the first release, and whenever the workflow or `scripts/dist.sh` has changed, try it with a
pre-release tag, which needs no changelog commit:

```sh
git switch main && git pull --ff-only     # main, green in CI
git tag -a v0.1.0-rc.1 -m "slipcatch v0.1.0-rc.1 (trial)"
git push origin v0.1.0-rc.1
```

A pre-release tag whose version has no heading of its own in `CHANGELOG.md` takes the
`## [Unreleased]` section as its notes, and that section must not be empty. Check the draft as in
step 6 below, then delete the draft and the tag:

```sh
git push origin :refs/tags/v0.1.0-rc.1
git tag -d v0.1.0-rc.1
```

If the trial fails, fix it and try `-rc.2`. Never reuse a pre-release tag once it has been pushed.

## Steps

1. **Check that `main` is green** in CI on macOS and Linux, the `cases` jobs included, and that your
   checkout is `main` at the commit CI tested: `git switch main && git pull --ff-only`.
2. **Write the release notes and the version.** In `CHANGELOG.md`, add a heading
   `## [0.1.0] - YYYY-MM-DD` under `## [Unreleased]` and move the entries under it. Keep
   `## [Unreleased]`, empty, for what comes next. The section is published as written, so take out
   "not released yet" here, in `README.md` and in `AGENTS.md`. Set the version in the three files
   named above.
3. **Get that commit onto `main`**, through a pull request if `main` is protected, and wait for CI.
4. **Tag that commit and push the tag:**

   ```sh
   git switch main && git pull --ff-only
   git log -1 --oneline                  # the changelog commit, or its merge
   git tag -a v0.1.0 -m "slipcatch v0.1.0"
   git push origin v0.1.0
   ```

5. **Wait for the Release workflow** (the Actions tab). Each check stops with an error that says what
   is wrong.
6. **Check the draft** (Releases, "Draft"):
   - four archives, `slipcatch_v0.1.0_{linux,darwin}_{amd64,arm64}.tar.gz`, and `SHA256SUMS`;
   - the notes are the `CHANGELOG.md` section, then a last line naming the Go that built it;
   - optionally, download one archive and `SHA256SUMS`, run
     `shasum -a 256 -c --ignore-missing SHA256SUMS`, unpack the archive, and run
     `./slipcatch_v0.1.0_darwin_arm64/slipcatch version`: it prints `slipcatch 0.1.0`.
7. **Publish** the draft. Whether it is "latest" is your choice when you publish.

If something is wrong after the tag is pushed: delete the draft and the tag, fix it on `main`, and
tag again. The Go module proxy may already have recorded the tag (anyone's
`go install ...@v0.1.0` does that) and keeps it for good; if that may have happened, make a new
version instead. Once a release is published, never move its tag.

## Checking the archives locally

```sh
VERSION=v0.0.0-dev sh scripts/dist.sh
cd dist && shasum -a 256 -c SHA256SUMS     # sha256sum -c SHA256SUMS on Linux
```

Each archive holds a folder with `slipcatch`, `LICENSE`, `NOTICE`, `README.md` and `CHANGELOG.md`.
It holds no cases: a user of the binary writes their own, or clones the repository. The macOS
binaries carry no developer signature and are not notarized, so macOS may refuse one downloaded
with a browser; download with `curl -LO` instead. The same commit built with the same Go version
gives the same binaries; the archives' sums match only between builds on the same kind of machine.
