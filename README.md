# Linux Graphics Assistant

An independent graphics driver setup and management project for Linux, initially focused on Intel Arc and integrated Intel graphics.

[Español](README.es.md) · [Architecture](docs/architecture.md) · [Contributing](CONTRIBUTING.md) · [Security](SECURITY.md)

> **Development alpha.** This project is not affiliated with or endorsed by Intel. It prepares and manages upstream drivers; it is not a driver manufacturer. Do not use this preview on production or mission-critical systems.

## What it does

- Detects Linux distributions, Intel GPUs and installed graphics components.
- Plans APT transactions, checks multiarch compatibility, and previews conflicts without removing applications.
- Repairs the native compute stack through a restricted APT helper and validates the supported local video runtime. Both desktop programs are delivered in the same DEB.
- Offers local recovery and per-application GPU profiles. Experimental native compute changes require a separate approved transaction; other system-wide driver changes and system package rollback remain disabled.

## Compatibility

| Platform | Status |
| --- | --- |
| Deepin 25, AMD64, Arc B580, `xe` | Experimental native compute repair, local media setup and diagnostics |
| Debian, Ubuntu, Linux Mint and other APT-based distributions | Detection and planning research; not certified for installation |
| Fedora, Arch, Manjaro | Distribution detection; installation backend not implemented |

Hardware capabilities and driver support vary by distribution and GPU. A detected system is not a supported installation target. The current installation catalog contains validated references. The update checker compares locally indexed APT candidates and upstream publications separately. Upstream releases are not automatically approved for installation.

## Build and test

Docker Engine with Compose v2 and BuildKit is required for development. Go and GTK/WebKitGTK build dependencies are provided in the container, not installed on the development host.

```sh
docker compose up --build --exit-code-from builder
```

The builder runs Go formatting checks, vet, unit tests, race detection and coverage before generating the DEB in `dist/`. Inspect `reports/build-status.txt` and verify `dist/SHA256SUMS-<version>` before testing a package. See [quality checks](docs/quality.md) for SonarQube; the release profile requires the Quality Gate.

The DEB installs both applications, using GTK 3 and an embedded WebKitGTK view. It does not launch an external browser. The package manager handles runtime dependencies; the GUI runs as the normal user. Do not run it with sudo. For pre-alpha.9 installations, close both programs and run `/usr/bin/intel-graphics-installer --migrate-manager` once as the desktop user; future DEB upgrades update both applications together.

## Contributing and reporting issues

Compatibility reports from different distributions and GPU families are welcome. Include the distribution, GPU model, kernel, graphics versions, desktop session and sanitized diagnostics. Never post passwords, access tokens or personal paths. See [CONTRIBUTING.md](CONTRIBUTING.md) and [SECURITY.md](SECURITY.md).

## License and independence

Original project code is licensed under [Apache-2.0](LICENSE). Upstream drivers and dependencies retain their own licenses; see [third-party software](docs/third-party.md) and [NOTICE](NOTICE). The Intel name identifies compatible hardware and upstream projects only. No Intel logo or affiliation is claimed. This software is provided without warranties to the extent permitted by law.

See [recovery copy policy](docs/backup-policy.md) for retention and rollback limits.

## Acknowledgements and legal review

See [Acknowledgements](ACKNOWLEDGEMENTS.md), the [dependency inventory](docs/legal/dependency-inventory.md) and the [redistribution policy](docs/legal/redistribution-policy.md). Graphics Software is an independent application for Intel graphics, not the official Intel Graphics Software product. Public binary publication is blocked during this development preview.
