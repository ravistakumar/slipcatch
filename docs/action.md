# The GitHub Action

[action.yml](../action.yml) runs your cases in GitHub Actions and writes the scorecard to the job
summary. This repository's CI runs it on Linux and macOS as `uses: ./`; it has not been used from
another repository yet. In your tool's
repository, with its cases in `cases/`:

```yaml
name: Error messages
on: [pull_request]
permissions:
  contents: read
jobs:
  slipcatch:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v7
      # Build your tool and put its folder on PATH; this line is an example.
      - run: make build && echo "$PWD/bin" >>"$GITHUB_PATH"
      # Lets slipcatch cut the network off from each run (docs/safety.md, guard 14).
      - run: sudo sysctl -w kernel.apparmor_restrict_unprivileged_userns=0
      # No release yet: put a full commit SHA in place of main, so that the code cannot change.
      - uses: ravistakumar/slipcatch@main
        with:
          cases: cases
          # Once you have committed the results folder of an earlier run on the same system:
          # baseline: slipcatch-baseline
          # fail-on: '5'
```

With `baseline` and `fail-on: '5'` the job fails (exit 1) when a headline share drops by more than
5 points, or a tool is in one of the two folders only. It also fails (exit 3) when a slip could not
tell, for example because a control failed, or because a case says `care: yes` and `allow-care` is
not `'true'`. The step's outputs are `results`, `run-status`, `compare-status` and `last-line`.
