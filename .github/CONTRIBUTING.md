# Contributing

CI (`.github/workflows/ci.yml`) keeps a pull request's required checks under 5 minutes from push to result, measured over the last 10 runs. Each job runs only for the paths it covers, independent jobs run side by side, and slow suites run on main or nightly, not as required checks. A new job fits within that budget.
