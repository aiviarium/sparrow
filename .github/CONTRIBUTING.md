# Contributing

CI (`.github/workflows/ci.yml`) keeps a pull request's required checks under 5 minutes from push to result, measured over the last 10 runs. Each job runs only for the paths it covers, independent jobs run side by side, and slow suites run on main or nightly, not as required checks. A new job fits within that budget.

## Specs first

What Sparrow does is specified in [aiviarium/specs](https://github.com/aiviarium/specs), `sparrow/spec/`. This repository imports that spec as a sealed package in `index.heron`, at the commit `heron.lock` pins, and `scripts/spec-check.sh` installs it and checks the tree with `heron`, as CI does.

- A new feature, or a change in behaviour, starts as a spec change, merged in aiviarium/specs (or in its planning tree while questions are open), and is implemented after.
- Before writing code, find the spec sections the change touches. When they don't say what the change does, change the spec first.
- Before opening a pull request, check the implementation against those sections, and name them in the pull request, as `sparrow.<section>.<rule>`.
- A pull request that changes behaviour without a matching spec change is incomplete.
- Once the spec change is merged, move the pin with `heron run setup --update` (the heron `scripts/spec-check.sh` pins) and commit `heron.lock` with the code.
