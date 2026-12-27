# Contributing

This is an independent open-source project. Contributions are welcome, especially
compatibility reports from different Linux distributions and GPU families.

- Open an issue describing the problem, distribution/version, GPU and kernel.
- Do not include passwords, account names, serial numbers, tokens or full personal paths.
- Use a focused branch and descriptive commits. Keep unrelated changes separate.
- Add tests for new compatibility rules, error handling and backup/recovery behavior.
- Name source files, tests, functions and comments by behavior or responsibility,
  not by the release that introduced them. Keep release identifiers in version
  metadata, changelogs, release artifacts and compatibility data where required.
  Use synthetic version fixtures when testing version-dependent behavior.
- Run `docker compose up --build --exit-code-from builder` before submitting.
- Do not bypass APT simulation, signature checks, permission boundaries or the Quality Gate.
- Contributions to the original project code are licensed under Apache-2.0.

Hardware results are reports, not certification. Do not present a new distribution
as supported for installation until the corresponding profile has been tested.
