# Changelog

## 0.6.15

### Fixed

- Install the verified bundled manager through the native Debian package entrypoint without requesting maintenance solely because /usr is read-only.
- Allow manager-only updates while earlier driver maintenance is pending and distinguish pending maintenance from manager installation results.
- Preserve and report package installation errors instead of initiating an unrelated maintenance reboot.

### Notes

- Existing maintenance requests are not automatically cancelled or applied. Existing drivers, historical packages and checksums are preserved.

## 0.6.14

### Added

- Private, checksum-verified manager payload inside the public installer DEB.
- Installed package and executable verification after manager updates.

### Changed

- Publish one installer DEB and one versioned checksum manifest.
- Install the bundled manager on explicit selection without depending on a public release or network access.

### Fixed

- Display incomplete installations and their causes instead of a generic completion message.
- Clarify that manager-only updates require reopening the application, not a system restart.

### Notes

- Existing manager versions remain installed until explicitly updated. Shared helpers belong to the installer.
- Historical packages and checksums remain unchanged.

## 0.6.13

### Added

- Independent Graphics Driver Installer and Graphics Software Debian packages.
- Installer-authorized download of the matching published manager package with release metadata, SHA-256 and package identity validation.
- Isolated Debian package migration and ownership regression checks.

### Changed

- Preserve the existing manager package identity for migration from combined installations.
- Publish both packages in the versioned SHA-256 manifest and release draft.
- Default to manager-only selection on existing installations; keep driver operations optional.

### Fixed

- Updating the installer no longer replaces the Graphics Software executable or launcher.

### Notes

- The installer owns shared system helpers; upgrading it may update those helpers without changing the manager binary.
- The manager download requires a publicly published matching release. Drafts are not accessible to the installer.
- Existing drivers, user preferences, DEBs and historical checksums are preserved by the package split. Hardware validation remains necessary.

## 0.6.12

### Added

- Native Level Zero kernel dispatch with two sets of 256 verified results per GPU and synchronized execution timing.
- Device-specific OpenGL GLSL vertex and fragment shader workload with 257 triangles per frame, pixel verification and draw timings.
- Separate Metrics and Benchmarks views with native compute and graphics test shortcuts.
- Release-note regression checks and build-time validation of the embedded SPIR-V module.

### Changed

- Updated release workflow actions to Node.js 24-compatible checkout and artifact actions.
- Pause periodic metric sampling while the Benchmarks view is active.

### Fixed

- Release preparation no longer requires empty changelog sections; mismatched tags and missing change entries remain errors.

### Notes

- Physical hardware validation of the new kernel and shader workload is required. Draw timings are synthetic, not presented FPS.
- Existing graphics drivers, historical DEB packages and versioned checksums are preserved.

## 0.6.11

### Added

- Device-specific offscreen OpenGL drawing and pixel validation with mean and P95 draw times.
- Bounded Level Zero device memory round-trip validation with two deterministic patterns and combined transfer throughput.

### Changed

- Expose the previous automatic functional verdict directly in application observation rows.
- Keep controlled render timings separate from presented application FPS.

### Notes

- The memory test covers a small allocation, not the entire VRAM or a Level Zero compute kernel.
- Vulkan rendering benchmarks, global GPU utilization and presented FPS remain unimplemented.
- Existing graphics drivers and release artifacts are preserved.

## 0.6.10

### Added

- Guided 30-second GPU observation for individual applications, with workload instructions and a visible countdown.
- Android Emulator discovery from SDK installations, distinct from Android Studio.
- Distinct outcomes for measured activity, comparable idle counters, access without counters, and unidentified processes.

### Changed

- Show automatic functional results separately from live observation; retain the latest automatic evidence within the session.
- Use observation-specific summaries and filters instead of functional test coverage.

### Fixed

- Retain evidence from the initial observation sample even if the application closes before the next reading.

### Notes

- Observed GPU activity does not certify correct rendering; applications are not opened automatically.
- Existing graphics drivers and release artifacts are preserved.

## 0.6.9

### Added

- Read-only ELF graphics dependency inspection for native applications, including known script-based launchers.
- Isolated SVG-to-PNG export and pixel verification for supported Inkscape installations.
- Optional 12-second application observation using repeated DRM counter snapshots.

### Changed

- Show specific application evidence labels for inspected environments, dependencies, observed GPU access and activity, and verified vector exports.
- Keep vector export validation distinct from GPU acceleration.

### Fixed

- Recognize the Linglong Inkscape package identifier and known executable paths behind native launchers.

### Notes

- Application dependency inspection and observed activity do not constitute GPU rendering certification.
- Existing drivers and release artifacts are preserved.

## 0.6.8

### Added

- Chromium-family WebGL checks for registered Deepin Browser packages, including the package-local browser executable.
- Read-only graphics environment checks inside installed Linglong and Flatpak packages.
- Live application graphics library, DRM access, and engine activity evidence for identifiable native and isolated processes.
- Isolated Java AWT rendering checks for Android Studio managed by Toolbox, and Android virtual device graphics configuration inspection.
- Functional Intel OpenCL kernel dispatch and readback validation.
- Session-scoped DRM engine estimates, energy-counter power calculation, and labelled sensor discovery.

### Changed

- Explain missing frame instrumentation and global memory measurements without substituting fabricated values.
- Distinguish runtime and live process evidence from application functional validation.
- Derive dedicated-memory information from available device data instead of model-specific labels.

### Fixed

- Recognize the Deepin Browser package-local launcher in the browser probe.
- Calculate available dedicated memory when reliable total and usage readings are available.

### Notes

- Runtime and process evidence does not certify application rendering; optional checks depend on runtime tools and driver counters.
- Global GPU utilization, FPS instrumentation and Level Zero kernel execution remain incomplete. Extended Xe memory measurements require authorization.
- Existing drivers, DEB packages and versioned checksums are preserved.

## 0.6.7

### Added

- Bounded package-local browser executable discovery with resolved-path validation.
- Private loopback completion channel for asynchronous native WebGPU checks.

### Changed

- Report missing or ambiguous browser executables and WebGPU timeouts explicitly.
- Keep optional browser checks independent of driver installation and general graphics health.

### Fixed

- Recognize additional Firefox package executable layouts.
- Avoid capturing WebGPU results before asynchronous GPU operations finish.

### Notes

- Browser hardware validation remains environment-dependent; no adapter is not a driver failure.
- Existing drivers, DEB packages and versioned checksums are preserved.

## 0.6.6

### Added

- Isolated Firefox WebGL 2 checks for native and supported store installations.
- Chromium-family WebGL 2 probes for supported Linglong and Flatpak packages.
- Optional native Chromium WebGPU compute and readback validation without experimental overrides.
- Observed Intel DRM engine activity using two counter snapshots, distinct from functional validation.

### Changed

- Improve application coverage summaries and distinguish unchecked apps from detected problems.
- Expand local PNG and restricted SVG icon discovery for desktop exports and Toolbox installations.
- Preserve existing interface animation preferences and managed graphics drivers.

### Fixed

- Recognize the Firefox Linglong package identifier org.mozilla.firefox-nal.
- Avoid reporting inconclusive sandbox headless acceleration checks as desktop failures.

### Notes

- Browser runtime checks require compatible package layouts; headless results do not certify desktop or video playback performance.
- DRM activity is observational and available only for attributable native Intel clients exposing engine time or cycle counters.
- All historical DEB packages and versioned checksums are preserved.

## 0.6.5

### Added

- Isolated native Chromium-family WebGL 2 pixel verification and Intel renderer identification.
- Native mpv hardware decoding check with a temporary H.264 sample and frame output verification.
- Application search, status and category filters, expandable results, and local PNG icons with category fallbacks.
- Observed native GPU access distinguished from a successful functional test.
- Optional interface animations with a persistent reduced-motion preference.

### Changed

- Separate application results from runtime and process inventory in Assistance.
- Keep diagnostic logs and existing graphics drivers, recovery mechanisms, DEB artifacts and versioned checksums unchanged.

### Fixed

- Exclude runtime inventory information from application result counts.

### Notes

- New browser and player probes cover supported native installations; other formats remain unverified unless an existing probe is available.
- Hardware and graphical interface validation remains necessary on Linux systems.

## 0.6.4

### Added

- Native multimedia integration pilot built from official tagged Media Driver, LibVA, GmmLib and LibVA Utils sources, with pre/post-activation codec tests and interrupted-activation recovery.
- Per-device native-first VA-API and hardware video diagnostics with separate local fallback results.

### Changed

- Removed application-specific render repair from the automatic driver installation path; existing application bridges are preserved.
- Report detected GPU names and codec capabilities rather than reference-board assumptions in general diagnostics.

### Fixed

- Prevented a successful local multimedia profile from hiding native VA-API initialization failures.

### Notes

- Native installation remains limited to the validated platform policy; application-specific testing remains optional.
- Native media activation is a pilot; physical GPU validation and broad distribution support remain pending.
- Distribution libraries and historical DEB/checksum assets are preserved.

## 0.6.3

### Added

- Version-specific SHA-256 manifests for generated DEB packages and release assets.
- Automatic operation log cleanup on startup and an optional command-line cleanup action.

### Changed

- Retain at most five recent managed operation logs, with active logs protected and older logs expired.
- Group native and local FFmpeg checks under one application result while retaining their individual outcomes.

### Fixed

- Prevented same-day operation logs from accumulating without a count limit.
- Prevented checksum manifests from being overwritten across different release versions.

### Notes

- All previously generated DEB packages are preserved.
- Native multimedia integration remains unchanged; a successful local FFmpeg check does not imply native compatibility.
- Reference configuration: Deepin 25 (x86-64) with Intel Arc B580.
- Release drafts require artifact review before public distribution.

## 0.6.2

### Added

- Automatic GitHub release draft preparation from version tags, including verified DEB and SHA256SUMS assets.
- Linglong package identifiers for Google Chrome and Android Studio.

### Changed

- Kept native and isolated browser installations separate in application diagnostics.
- Used version-specific changelog sections as release notes.

### Fixed

- Deduplicated versioned Android Studio desktop launchers and Toolbox product metadata.

### Notes

- Reference configuration: Deepin 25 (x86-64) with Intel Arc B580.
- Application detection is not a functional GPU test.
- Native multimedia integration remains unchanged.
- Release drafts require artifact review before public distribution.

## 0.6.1

- Discover graphics application candidates from XDG desktop entries and store exports, including Toolbox and standalone installations; never execute arbitrary launchers.
- Distinguish native FFmpeg video failures from the managed local media profile and report actionable failure categories.

## 0.6.0

- Separate graphics health from application compatibility; no external application is required by the general health check.
- Discover known native, Linglong, Flatpak and Snap graphics applications; run supported application-specific probes and distinguish inventory from functional validation.
- Generate the current release SHA256SUMS without deleting previously generated DEB packages.

## 0.5.0-alpha.30

- Add evidence-based graphical health checks with per-function outcomes, native context detection, hardware video samples and the existing Blender oneAPI/RTAS probe.
- Redesign Assistance with responsive icon cards and readable summaries; retain technical logs separately.
- Distinguish package recovery archives from native-library selection; add an authorized, non-installing recovery verification.

## 0.5.0-alpha.29

- Preserve all published DEB packages; retain only managed temporary builds, profiles and logs.
- Simplify Assistance with capability-aware advanced controls and a contextual trial-boot confirmation.
- Integrate initial native Mesa/Vulkan activation into the supported installer flow using its existing authorized session. Preserve existing global releases until transactional upgrades are implemented.

## 0.5.0-alpha.28

- Retain only current and previous verified package artifacts after successful builds.
- Rotate managed operation logs and retain validated local source profiles, preserving in-use and unrecognized files.
- Retain one previous managed Linglong bridge and prune sealed global releases only after confirmation.

## 0.5.0-alpha.27

- Probe EGL X11 and GBM separately in the native graphics pilot; do not fail an X11 activation because Wayland is absent. Require actual Intel accelerated contexts with the selected Mesa version.
- Report the failing stage and retain its full diagnostic in the operation log.

## 0.5.0-alpha.26

- Add an opt-in native amd64 Mesa and Vulkan Loader pilot built from official tagged sources by a dedicated unprivileged account.
- Validate OpenGL, EGL X11/GBM and Vulkan before and after system loader selection; retain native packages and recover on an unconfirmed trial boot.
- Report ANV separately when the native ICD manifest bypasses the overlay. Preserve Linglong oneAPI and RTAS.

## 0.5.0-alpha.25

- Validate an actual GPU-only Cycles render with Embree enabled before accepting the Linglong bridge.
- Reuse packaged RTAS or build the official stable source with static TBB; retain the prior bridge on failure.

## 0.5.0-alpha.24

- Add a version-gated, reversible per-user Linyaps compute bridge for store Blender, using installed Intel libraries and a real oneAPI device enumeration.
- Provide repair and removal actions without reinstalling native drivers; do not override global runtime paths.

## 0.5.0-alpha.23

- Link staged LibVA explicitly for all media CMake targets and verify C/C++ linking before compilation.
- Validate actual Vulkan loader and ANV initialization during vulkaninfo, including dynamically loaded libraries.

## 0.5.0-alpha.22

- Resolve the required Wayland EGL backend before graphics builds, with a matching upstream header fallback.
- Preserve the first substantive build error in the component result.

## 0.5.0-alpha.21

- Explicitly pass the staged LibVA headers to the media build and verify them before compilation.
- Retry empty native compute plans with verified official archives.
- Preserve source configuration diagnostics and label failing build stages.

## 0.5.0-alpha.20

- Resolve stable tags for tag-only upstream repositories.
- Build current Mesa and Vulkan Loader from upstream in a validated local profile.
- Enable clean rebuilds of managed source runtimes without purging system graphics.

## 0.5.0-alpha.19

- Resolve current stable Intel Media Driver and build a validated isolated media stack when native APT cannot supply it.
- Reuse the authorized administrative session for fixed build prerequisites.
- Request Deepin maintenance automatically only after confirmed read-only failures; avoid automatic restoration that could discard changes.

## 0.5.0-alpha.18

- Authorize a restricted, pipe-based administrative session for the installer lifetime without storing credentials.
- Use Deepin-adapted APT with Solid enabled; request maintenance only after a verified read-only failure without detected package changes.
- Remove manual maintenance controls; preserve the compact installer layout and automatic protection restoration.

## 0.5.0-alpha.17

- Restore compact installer completion table with actual installed versions.
- Add opt-in Deepin maintenance requests, reboot checkpoints and post-reboot version comparison.
- Preserve transaction validation and existing authorization controls.

## 0.5.0-alpha.16

- Retain preparation consent for one hour and renew it interactively; privileged operations retain independent Polkit authorization.
- Accept official Intel build labels and Debian epochs without changing authoritative package versions or hash checks.
- Distinguish pending compatible updates, skipped operations and failures in the installation summary; offer a return to configuration.

## 0.5.0-alpha.15

- Restore both third-party license groups and classify graphics libraries without hiding required packaged notices.
- Prefer the newest positive-priority APT graphics/media versions for explicit approved transactions, with coherent Mesa multiarch targets.
- Validate exact target versions after simulation, update preservation marks, and report current/cancelled compute operations accurately.
- Order platform firmware and microcode before graphics, compute and media.

## 0.5.0-alpha.14

- Resolve official stable Intel compute, matching IGC, GmmLib and Level Zero release assets at installation time.
- Restrict the graphical license viewer to project and graphics components; retain all required package notices.
- Explain the distinction between repository candidates and upstream source releases.
## 0.5.0-alpha.13

- Add opt-in native driver baseline monitoring, preserve explicit graphics packages without fake versions or holds.
- Reconcile the official Linyaps media extension and update existing Flatpak graphics extensions and Snap Mesa providers on request.
- Track verified native transactions and recovery in the approved baseline.

## 0.5.0-alpha.12

- Apply reviewed native repository graphics, media and firmware updates instead of simulation-only results.
- Check compute candidates even when the installed runtime works.
- Offer opt-in local GPU memory accounting and bounded native package recovery.

## 0.5.0-alpha.11

- Install and repair the native compute stack through a reviewed APT transaction and restricted administrative helper.
- Verify native Level Zero and OpenCL enumeration without application-specific launchers or profiles.
- Preserve existing isolated runtimes and remove application-specific diagnostics from the product.

## 0.5.0-alpha.10

- Query Xe local memory through the Linux DRM UAPI; distinguish hardware specifications and privileged usage accounting.
- Add editable application profiles, display inventory, local video preview and visual diagnostics.
- Add native Blender oneAPI device enumeration using a bounded application port and local runtime.
- Remove Windows-only API fields and improve license layout.

## 0.5.0-alpha.9

- Extract driver discovery into hexagonal domain, use case and outbound adapters; move APT planning rules to the domain.
- Package installer and Graphics Software together; migrate recognized legacy launchers and verify matching packaged versions.
- Compare installed drivers, cached APT candidates and upstream releases without changing validated installation targets.

## 0.5.0-alpha.8

- Restore full settings navigation, license viewer and real sensor metrics.
- Persist menu, notification and tray preferences; preserve installer safety gates.

## 0.5.0-alpha.7

- Clarify independent community identity, installation risks and third-party licensing in bilingual notices.
- Document legal and publication review gates; retain mandatory administrative checks.
- Add adaptive navigation, original distinct application icons, local hardware overview and settings tabs.
- Run bundled JavaScript syntax checks in the Docker quality pipeline.

## 0.5.0-alpha.6

- Require successful system authorization before planning or installing and recheck authorization before changes.
- Redesign Graphics Software navigation, contextual actions, persistent appearance and language settings.
- Expand bilingual installation terms and retain third-party license notices.
- Keep privileged package changes disabled pending audited service.
## 0.5.0-alpha.5

- Continue independent component operations after failures and preserve external local installations during clean setup.
- System-managed authentication at startup; no passwords stored; protected system changes remain disabled.
- Restart and exit available even after partial failure.
- Add draft translations and locale detection; keep unfinished languages explicitly marked.
- Preserve Deepin Solid protection and document administrative scope.


## 0.5.0-alpha.4

- Ventana GTK/WebKitGTK sin navegador externo.
- Instalación limpia limitada a componentes locales; alternativas para omitir componentes bloqueados.
- Retención de una copia gestionada por componente y versión tras validar el nuevo controlador.
- Selector de idioma español/inglés y términos de instalación.
- Licencia Apache-2.0 y documentación para contribuciones.

## 0.5.0-alpha.3

- Una sola ventana por aplicación; reactivación X11, cierre asociado al navegador dedicado y protección de operaciones activas.
- Identidad de escritorio estable, icono propio y navegación visible.
- Comprobación automática al seleccionar componentes; alternativa gráfica Deepin y conservación de la instalación.
- Previsualización de retirada por conflicto multiarch real; no ejecuta eliminaciones.
- Pruebas adicionales de sesiones y planificación.

## 0.5.0-alpha.2

- Docker Compose como único punto de entrada de desarrollo; sin Make en el host.
- Pipeline de calidad y empaquetado con salidas persistentes y perfil opcional de SonarQube.
- Documentación independiente del equipo anfitrión.

## 0.5.0-alpha.1

- Reorganización del repositorio con entradas independientes y módulos internos; recursos de presentación separados.
- Planificación de versiones multiarch, selección del conjunto compatible y rechazo de cambios que eliminen paquetes.
- Versionado único SemVer y generación automática del número DEB.
- Pipeline Docker, pruebas Go, vet, cobertura, race y configuración SonarQube.
- Bloqueo temporal de modificaciones APT y recuperación privilegiada hasta implementar el servicio seguro.

## 0.4.0 (preview anterior)

- Asistente DEB y manager independiente; sesiones separadas y diagnóstico inicial de distribuciones.

### Alpha.4 legal and desktop identity review

- Graphics Software is the independent administration application; use original artwork and official upstream component names only when referring to those components.
- Preserve upstream licensing notices during new local runtime installations and prefer free media kernels.
- Include DEB copyright, Go toolchain notices, acknowledgements and preliminary dependency inventory. Block public release pending artifact-level compliance review.
