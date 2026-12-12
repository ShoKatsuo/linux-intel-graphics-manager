# Intel Graphics Community

Proyecto privado, independiente de Intel. Contiene el asistente de instalación y Graphics Manager como ejecutables separados para Linux. Estado: alfa de desarrollo; no distribuir a usuarios finales todavía.

## Desarrollo y compilación

Requisito para compilar: Docker Engine con Compose v2 y BuildKit. Git es opcional para una copia de prueba. No se requiere Go, Make, Python ni compiladores en el host.

```sh
docker compose up --build
```

El servicio `builder` ejecuta formato, vet, pruebas, cobertura, race y empaquetado en un contenedor Linux AMD64; termina al completar el trabajo. La imagen del compilador se fija mediante `GO_IMAGE` (usar un digest verificado para publicaciones). Los artefactos se escriben en `dist/` y los resultados en `reports/`. `reports/build-status.txt` indica el resultado de la última ejecución: solo usar los artefactos si dice `success`. Un fallo conserva los paquetes previos, pero no los valida para el código actual. El contenedor no instala controladores en el host, no solicita acceso a la GPU y no tiene acceso a la red durante la compilación. Las carpetas de salida se crean automáticamente. Docker utiliza los recursos del host donde se ejecuta su motor.

Para automatización, `docker compose up --build --exit-code-from builder` propaga el código de salida. `docker compose down` retira los contenedores y conserva los archivos generados.

Para probar en un equipo compatible, copia solamente el DEB generado y su `SHA256SUMS`. Verifica el checksum e instálalo mediante el gestor de paquetes gráfico o `sudo apt install ./<nombre-del-paquete>.deb`. Ejecuta el asistente desde el menú sin sudo. Selecciona solo Graphics Manager en la primera prueba. El diagnóstico APT y los controladores locales son funcionalidades de desarrollo, no una actualización de sistema aprobada para producción.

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
| `scripts` | Automatización interna de calidad, empaquetado y análisis |
| `compose.yaml` | Punto de entrada del entorno de desarrollo |
| `infrastructure/sonarqube` | Entorno opcional de análisis privado |
| `docs` | Arquitectura, decisiones, calidad y hoja de ruta |

Las pruebas Go conviven con el código que ejercitan (`*_test.go`). Los datos de prueba no pertenecen al producto compilado. `dist/`, `reports/`, `.scannerwork/`, credenciales y binarios generados no se versionan.

## Versionado

`VERSION` es la fuente única de la versión del producto. Usamos SemVer 2.0.0: MAJOR.MINOR.PATCH y un sufijo opcional de prerelease. Ejemplo `0.5.0-alpha.3`; el DEB usa `0.5.0~alpha.3` para conservar el orden de paquetes. Etiquetas Git con prefijo `v`. Las versiones de controladores no son la versión de la aplicación. Mantener historial en `CHANGELOG.md`; no renombrar scripts cada vez que se cambia el código.

## Calidad y SonarQube

La compilación normal ejecuta todas las pruebas locales. SonarQube es opcional durante el desarrollo, no durante el perfil de publicación:

- `docker compose --profile sonar up --build`: genera los reportes y analiza el código en un servidor privado previamente configurado.
- `docker compose --profile release up --build`: agrega la etapa de publicación local, que depende del éxito del Quality Gate. Los paquetes aprobados se copian a `dist/release/`. No ejecutar ese servicio aislado ni saltar sus dependencias. Sigue siendo una alfa, no una certificación de compatibilidad.

Consulta [docs/quality.md](docs/quality.md) para configurar las credenciales y el servidor privado. No se envía código a ningún servicio de análisis en la compilación normal.

## Seguridad

No ejecutamos el frontend como root. La instalación del DEB y la ejecución del asistente son operaciones distintas; no hay scripts de mantenedor que ejecuten un segundo APT. La actualización de Mesa y los cambios privilegiados quedan bloqueados en esta alfa hasta implementar y auditar un servicio de instalación con autorización gráfica Polkit y plan validado. Se mantienen la planificación APT, las pruebas locales y la instalación del manager por usuario. No se eliminan automáticamente aplicaciones ni datos de Steam. Los controladores del sistema no se cambian en esta versión.

No se concede licencia de distribución pública del código del proyecto. Antes de publicar el producto, revisar licencias y obligaciones de los componentes redistribuidos. El código y las imágenes del proyecto no deben subirse a repositorios o servicios públicos sin autorización.

## Identidad y compatibilidad del escritorio

El nombre visible es Graphics Installer o Graphics Manager, con un icono original; Intel identifica el hardware compatible, no al autor del proyecto. No se incluye el logotipo oficial. En X11 la aplicación registra una clase de ventana estable y usa wmctrl para recuperar la ventana existente. xdotool es complementario para ajustar WM_CLASS y libnotify-bin para avisos si no se puede activar. Estos paquetes son recomendados, no controladores. En Wayland la reactivación depende del compositor; no se lanza una segunda ventana si ya hay una activa. La bandeja residente queda pendiente.

La instalación limpia local conserva la versión anterior para recuperación. La reinstalación de Mesa requerirá una transacción APT auditada, no la eliminación previa indiscriminada de bibliotecas gráficas. Las simulaciones de retirada enumeran paquetes afectados, no garantizan que la actualización posterior sea viable.

Se prevé una publicación abierta cuando el producto sea estable; la licencia aún no está decidida. Cualquier enlace de donaciones se limitará al repositorio.
