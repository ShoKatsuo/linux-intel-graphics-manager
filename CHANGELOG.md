# Changelog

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
