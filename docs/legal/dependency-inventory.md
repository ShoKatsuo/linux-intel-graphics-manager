# Preliminary dependency and licensing inventory

| Component | Principal license(s) | Delivery / review |
|---|---|---|
| Go runtime and standard library | BSD-3-Clause and additional notices | Embedded; preserve license, PATENTS and vendored notices |
| GTK 3, GLib | LGPL-2.1-or-later, per-file exceptions | External shared libraries |
| WebKitGTK, JavaScriptCore | LGPL, BSD and other licenses | External shared libraries; review exact distribution metadata |
| Mesa | MIT and other per-file terms | External distribution packages |
| Vulkan loader/tools | Apache-2.0 and other notices | External diagnostic/system packages |
| LLVM | Apache-2.0 WITH LLVM-exception and other notices | External packages |
| Compute Runtime 26.14.37833.4, IGC 2.32.7 | MIT and other notices | Upstream DEBs; exact binary audit pending |
| GmmLib 22.9.0 / 22.10.2 | MIT | Upstream DEB / source; retain notices |
| Intel Media Driver 26.3.5 | MIT, BSD and component-specific terms | Upstream source; non-free kernels disabled for new builds |
| LibVA 2.24.1 | MIT and other notices | Upstream source |
| vainfo | MIT and other notices | Extracted distribution package, retain copyright |
| Level Zero Loader 1.36.0 | MIT and package notices | Upstream libze1 DEB; verified SHA-256, exact binary audit pending |
| OpenCL ICD loader | Package-specific notices | Distribution package; verify exact copyright metadata |
| Linux kernel, DRM | GPL-2.0-only and per-file terms | External system |
| FFmpeg | LGPL/GPL depending on build | External program; codec patent review required before redistribution |
| APT, DPKG, GCC, Bash, Git | GPL-family and exceptions | External tools |
| Node.js | MIT and additional bundled notices | Build-only JavaScript syntax validation; not packaged |
| CMake, Ninja, Meson | BSD / Apache-2.0 | External build tools |
| Docker Engine, Compose, BuildKit | Apache-2.0 | Development infrastructure |
| PostgreSQL | PostgreSQL License | Development infrastructure |
| SonarQube / analyzers | LGPL and SSALv1 among others | Separate service; do not redistribute as part of this application |

This is a starting inventory, not a complete SPDX SBOM or verified license expression for every binary. Exact upstream URLs and hashes remain in the catalog. Build reports inventory installed toolchain packages and Go dependency paths. For future public releases, independently inspect artifact contents, copyright metadata, license files, transitive dependencies and applicable obligations. See https://reuse.software/ and https://spdx.dev/ for the planned file-level inventory format.
