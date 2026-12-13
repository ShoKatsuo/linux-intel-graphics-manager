# Arquitectura y límites

## Dirección de dependencias

```text
cmd/installer, cmd/manager
       |
internal/app (legacy composition and HTTP adapter)
       |                 |                     |
       v                 v                     v
presentation    application/updates      adapters/outbound
                      |                   apt / upstream / desktop
                      v                     |
               domain/updates <-------------+
               domain/aptplan
```

The update use case owns the repository and release ports. The domain has no dependency on HTTP, Linux commands, desktop widgets or adapters. The app composition injects adapters, while the UI consumes the resulting report. Both programs use the same `VERSION` and DEB; legacy local manager executables are migrated only when identified by build metadata, and known desktop overrides are removed. The migration never runs as root.

The existing installer workflow remains a legacy adapter/orchestrator, to be extracted by use case rather than duplicated. Upstream observations are read-only and do not alter the approved catalog. APT candidate results from the local cache are not the same as a validated installation plan; the Deepin planner consults temporary indices before approval.

`aptplan` recibe inventario, versiones y comparador como entradas. No ejecuta APT ni modifica archivos. El adaptador invoca `dpkg --compare-versions` para respetar la semántica Debian (epoch, revisión y tilde). El planificador comprueba coherencia de todos los paquetes y arquitecturas instaladas; si no hay conjunto compatible, falla sin eliminar paquetes. `platform` analiza `/etc/os-release` sin ejecutar shell. Las políticas de instalación permanecen limitadas a Deepin 25 / B580 / xe; el reconocimiento de otras distribuciones no implica soporte de instalación.

El asistente coordina preinstalación, configuración, instalación y finalización. El manager delega cambios de controladores al asistente. Sus sesiones son independientes; el bloqueo de operaciones es compartido para no ejecutar instalaciones simultáneas. Los perfiles actuales son locales al proceso iniciado. Se conserva el directorio de estado de las versiones anteriores para no perder respaldos.

## Instalación nativa de cómputo (experimental)

`domain/compute` valida el alcance de la transacción y su identidad; `application/compute` coordina planificación, consentimiento y comprobación. `adapters/outbound/compute` integra APT y el comprobador nativo. `cmd/compute-admin` es el único punto de entrada privilegiado y no ejecuta comandos proporcionados por el frontend. Polkit exige autorización específica. Se comprueba de nuevo el equipo, la propiedad de los archivos temporales, sus hashes, el plan y los archivos que APT entrega a DPKG. No hay rutas globales de bibliotecas inyectadas ni dependencias de aplicaciones de terceros. La reparación está limitada a Deepin 25 / B580 / xe. APT no garantiza rollback atómico; el código requiere auditoría independiente y pruebas de integración antes de publicar. Mesa y otros cambios APT permanecen bloqueados.

## Deuda técnica explícita

- `internal/app` todavía contiene adaptadores heredados, estado global y coordinación HTTP. Migrarlos progresivamente a dependencias inyectadas, sin crear capas vacías ni interfaces especulativas.
- Separar perfiles de soporte por distribución y GPU. Fedora y Arch están detectados, no implementados.
- Approve new compute/media installation bundles after reviewing upstream dependency manifests, checksums, ABI and license notices. Detection is dynamic; installation targets remain validated references.
- Empaquetar controladores locales precompilados con ABI verificada. La compilación local de Media Driver todavía usa herramientas del host si se elige esa operación.
- La presentación se aloja en una ventana GTK/WebKitGTK dedicada, sin navegador externo. Falta validar el muelle y Wayland, implementar la bandeja y evaluar una interfaz sin motor web.
- Pruebas de integración en contenedores desechables, VM y finalmente equipos físicos para GPU/DRM. Los contenedores de compilación no certifican el hardware.
- Firma de publicaciones, SBOM, revisión de vulnerabilidades del toolchain y dependencias antes de distribución pública. Fijar imágenes por digest y probar builds reproducibles antes de declarar reproducibilidad bit a bit.
