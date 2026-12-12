# Intel Graphics Community

Proyecto privado, independiente de Intel. Contiene el asistente de instalación y Graphics Manager como ejecutables separados para Linux. Estado: alfa de desarrollo; no distribuir a usuarios finales todavía.

## Desarrollo en Kiri

Requisitos del host: Docker Engine con BuildKit, Git y Make. Go se ejecuta en el contenedor, no se instala en el host. Los artefactos se generan para Linux AMD64. La imagen de Go está fijada a una versión concreta; puede sustituirse con `GO_IMAGE=...` (preferentemente un digest verificado para publicaciones).

```sh
make quality
make build
```

`reports/` contiene los resultados JSON, cobertura y pruebas de concurrencia; `dist/` contiene el DEB, su SHA-256 y la versión del compilador. El build produce primero Graphics Manager, lo incorpora al ejecutable del instalador y empaqueta este último. No incluye el repositorio fuente. No instala controladores en Kiri ni solicita acceso a la GPU del host.

Para probar en Yui, copia solamente el DEB generado y verifica su checksum junto al archivo `SHA256SUMS`. Instálalo con el gestor de paquetes gráfico o `sudo apt install ./<nombre-del-paquete>.deb`. Ejecuta el asistente desde el menú sin sudo. Selecciona solo Graphics Manager en la primera prueba. El diagnóstico APT y los controladores locales son funcionalidades de desarrollo, no una actualización de sistema aprobada para producción.

## Estructura

| Ruta | Responsabilidad |
| --- | --- |
| `cmd/installer` | Entrada del asistente y payload generado del manager |
| `cmd/manager` | Entrada independiente del administrador |
| `internal/app` | Orquestación, inventario, acceso a procesos, sesiones, runtimes y recuperación |
| `internal/aptplan` | Reglas de planificación, versiones multiarch, bloqueo de eliminaciones |
| `internal/platform` | Detección de distribución y familia |
| `internal/catalog` | Referencias de controladores y hashes |
| `internal/presentation` | Presentación local; HTML, CSS y JS separados por aplicación |
| `internal/release` | Versión incorporada durante la compilación |
| `packaging/deb` | Metadatos, recursos y entrada de escritorio |
| `scripts` | Herramientas de calidad y empaquetado, sin sufijos de versión |
| `infrastructure/sonarqube` | Entorno opcional de análisis privado |
| `docs` | Arquitectura, decisiones, calidad y hoja de ruta |

Las pruebas Go conviven con el código que ejercitan (`*_test.go`). Los datos de prueba no pertenecen al producto compilado. `dist/`, `reports/`, `.scannerwork/`, credenciales y binarios generados no se versionan.

## Versionado

`VERSION` es la fuente única de la versión del producto. Usamos SemVer 2.0.0: MAJOR.MINOR.PATCH y un sufijo opcional de prerelease. Ejemplo `0.5.0-alpha.1`; el DEB usa `0.5.0~alpha.1` para conservar el orden de paquetes. Etiquetas Git con prefijo `v`. Las versiones de controladores no son la versión de la aplicación. Mantener historial en `CHANGELOG.md`; no renombrar scripts cada vez que se cambia el código.

## Calidad y SonarQube

- `make quality`: formato Go obligatorio, `go vet`, pruebas, cobertura y detector de carreras.
- `make sonar`: envía código y reportes exclusivamente al servidor indicado por `SONAR_HOST_URL` y `SONAR_TOKEN`; espera el Quality Gate. No guarda credenciales.
- `make release`: requiere que SonarQube apruebe el análisis antes de construir el paquete.
- `make clean`: elimina solamente salidas generadas locales. No borra volúmenes, contenedores de otros proyectos ni datos de usuario.

Consulta [docs/quality.md](docs/quality.md) para levantar un SonarQube privado o reutilizar uno existente y conocer los límites de la validación actual.

## Seguridad

No ejecutamos el frontend como root. La instalación del DEB y la ejecución del asistente son operaciones distintas; no hay scripts de mantenedor que ejecuten un segundo APT. La actualización de Mesa y los cambios privilegiados quedan bloqueados en esta alfa hasta implementar y auditar un servicio de instalación con autorización gráfica Polkit y plan validado. Se mantienen la planificación APT, las pruebas locales y la instalación del manager por usuario. No se eliminan automáticamente aplicaciones ni datos de Steam. Los controladores del sistema no se cambian en esta versión.

No se concede licencia de distribución pública del código del proyecto. Antes de publicar el producto, revisar licencias y obligaciones de los componentes redistribuidos. El código y las imágenes del proyecto no deben subirse a repositorios o servicios públicos sin autorización.
