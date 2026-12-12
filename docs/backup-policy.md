# Recovery copy policy

The current alpha manages only its recognized local runtime installations.

- A normal update that keeps a component does not create a new recovery copy.
- Before replacing a recognized local runtime, the assistant checks the existing installation and renames it to a recovery directory on the same filesystem.
- A successful replacement and validation allow one previous managed copy per component and reference version. Older copies are removed only when their paths and ownership markers match the managed convention. Legacy, unknown and symbolic-link directories are not removed.
- When replacement or restoration fails, attempt to restore the previous path; preserve copies if rollback itself fails. Never prune other copies when the previous installation failed its check.
- Compute validation currently may check linkage only, if a hardware probe is unavailable. That is not proof of kernel execution.

Future cross-version management will need a shared index, total byte limit, user-visible space estimates, verified package sets and a separate emergency rollback mechanism for system graphics. Do not automatically purge arbitrary files, desktop packages or user applications. Recovery copies are not full system snapshots.
