# Validación de la entrega

## 0.5.0-alpha.3

- Pruebas unitarias adicionales: selección de versiones multiarch, retirada simulada, identidad de ventana, reactivación y cierre en reposo.
- Prueba X11 con Chromium y Openbox: una ventana tras dos aperturas, cierre y liberación de sesión. Pendiente validar Deepin/DDE, icono en el muelle y Wayland.
- La retirada simulada no modifica paquetes. El servicio privilegiado, el tray residente y SonarQube real siguen pendientes.

## 0.5.0-alpha.2

- Pipeline de compilación ejecutado con Go 1.23.2 disponible en el entorno de preparación.
- Formato gofmt, go vet, pruebas unitarias y detector de carreras: superados.
- Cobertura global de sentencias Go: 16.0%; sin exclusiones nuevas.
- Autoprueba del instalador y versión de ambos ejecutables: correctas.
- Empaquetado DEB, SHA-256 y metadatos: comprobados.
- Simulación de fallo del compilador: salida no exitosa, estado `failed` y ningún DEB nuevo.
- Sintaxis de scripts y parseo YAML: correctos. Revisadas las dependencias entre servicios y los perfiles del Compose.
- No se incluyen nombres de equipos de desarrollo ni rutas personales.

No ejecutados aquí: Docker Compose, imágenes Go 1.27.5 y Sonar Scanner, Quality Gate real, instalación DEB en Deepin, ventanas gráficas reales y pruebas de GPU. El pipeline probado directamente no sustituye una prueba dentro de Docker. No se ha aprobado una publicación pública. Sigue bloqueada la instalación privilegiada de controladores del sistema.

## 0.5.0-alpha.4

- Go unit tests cover locale selection, local clean mode, required terms, managed backup retention, session lifecycle and simulated process reactivation.
- GTK/WebKitGTK host needs a real compilation and desktop test using Docker Compose; verify APT dependencies before installing the DEB. The interface is not a pure native widget migration.
- Spanish/English installer strings are provided; technical diagnostics may remain in their original language. Manager localization, tray, full compute execution and integration testing of privileged transactions are pending.
- Retention is one managed recovery copy per component and reference version after successful checks; unrecognized or unverified copies are preserved. Compute checks without an existing executable probe only verify linkage, not a GPU kernel. System package rollback is not yet implemented.

## Installer authorization and manager settings

Cancel the system authorization dialog and verify that setup and installation remain disabled. Retry authentication, then check that the installation plan can be reviewed. Recheck authorization after expiry before any component mutation. Open Graphics Software without root; test system, light and dark themes, language selection and persistence, and verify that operation details are only visible for relevant operations. Third-party licensing and the bilingual terms are accessible in the package documentation. Real Polkit, GTK/WebKitGTK, Deepin and the release quality gate require platform validation.

### Native compute stack (experimental)

Select Intel Compute Runtime in the graphical installer. It first checks the system Level Zero and OpenCL APIs, without injecting library paths or launching any external application. Compatible configured APT candidates take priority. The Deepin 25 / Arc B580 fallback uses the pinned Intel Compute Runtime reference set and Level Zero Loader 1.36.0, verifies upstream SHA-256 values, and previews the complete APT transaction. The privileged helper rechecks the plan and verifies the actual package archive set before dpkg. No removals, downgrades or unrelated package changes are authorized. The helper refuses a read-only /usr. System protection is not disabled automatically. No foreign distro repositories are added. A failed APT transaction is not an atomic rollback; keep a system recovery point before authorizing. The native probe confirms Intel GPU enumeration in both APIs, not a full compute kernel or universal application compatibility. Isolated installations remain untouched; sandboxes must provide host GPU/runtime integration themselves. The pinned fallback is a candidate for native integration, not a claim of distro certification or latest upstream support. The published B580 hardware specification remains the source of nominal physical memory and Xe-core count.

### Native stack and recovery (alpha.12)

- Verify the exact native package versions after each approved transaction. The repository candidate and upstream release are separate observations.
- Recovery is a package-archive checkpoint, not a filesystem snapshot. Existing changed versions must be retrievable from authenticated configured repositories or the pinned vendor catalog. If not, block the transaction. Keep at most three managed checkpoints until the user cleans older ones. A rollback is allowed only if the current package set matches and simulation has no extra changes; newly installed dependencies are preserved.
- The optional local telemetry service has only CAP_PERFMON, no network and no write access outside its runtime directory. Check the live VRAM reading under workload; stale samples are rejected. Do not relax sandbox permissions to make other apps detect drivers.
- Native changes are restricted to Deepin 25 amd64 / Arc B580 for this preview. HWE discovery is read-only unless already configured. Flatpak, Snap and Linyaps are inspected, not automatically modified. Kernel installation and other package-manager adapters remain unvalidated.

### Official release update (alpha.14)

The compute adapter resolves the official stable runtime release, its matching IGC build, GmmLib and the stable Level Zero loader. The administrator independently resolves the assets and binds their SHA-256 digests to the approved plan. Missing assets, dependencies outside the allowed stack, downgrades, absent recovery archives or a changed release stop the operation. GitHub asset digests verify transport integrity against publisher metadata; they are not independent signatures. Ubuntu vendor binaries require validation on Deepin before public distribution. The current vendor bundle is cached once for future recovery. No source compilation for Mesa, Vulkan Loader or Media Driver is implemented by this change. Required toolchain notices remain packaged; the graphical license view focuses on graphics.

## Explicit graphics update policy (alpha.15)

The graphics/media adapters consider versions with positive APT policy priority, compare them using Debian version ordering, and require an exact dependency plan. Phased entries are excluded from the explicit newest selection. Mesa packages are selected together across installed architectures, not independently. The privileged helper re-plans before applying and preserves recoverable prior archives; global APT pins, holds, security updates and version metadata are not changed. Firmware/microcode still follow the distribution candidate. Native compute retains the official bundle resolver. The update table shows available individual versions, not proof that all packages are installable together.

Upstream-only source releases require a native build and packaging pipeline before they become installation candidates. That pipeline, signed package repositories, non-APT installation adapters, boot-level rollback, and hardware tests across supported distributions remain separate work. Endurance Gaming is not shipped or used; do not invent its license or redistribute Windows-only components without authorization. Graphics-related notices are grouped separately from bundled toolchain notices, which remain in the package.
