# Linux Graphics Assistant
[English](README.md)

Proyecto comunitario independiente de Intel para preparar, diagnosticar y administrar controladores gráficos de Linux. Contiene el asistente de instalación y Graphics Software como ejecutables separados para Linux. Estado: alfa de desarrollo; no distribuir a usuarios finales todavía.

## Desarrollo y compilación

Requisito para compilar: Docker Engine con Compose v2 y BuildKit. Git es opcional para una copia de prueba. No se requiere Go, Make, Python ni compiladores en el host.

```sh
docker compose up --build
```

El servicio `builder` ejecuta formato, vet, pruebas, cobertura, race y empaquetado en un contenedor Linux AMD64; termina al completar el trabajo. La imagen del compilador se fija mediante `GO_IMAGE` (usar un digest verificado para publicaciones). Los artefactos se escriben en `dist/` y los resultados en `reports/`. `reports/build-status.txt` indica el resultado de la última ejecución: solo usar los artefactos si dice `success`. Un fallo conserva los paquetes previos, pero no los valida para el código actual. El contenedor no instala controladores en el host, no solicita acceso a la GPU y no tiene acceso a la red durante la compilación. Las carpetas de salida se crean automáticamente. Docker utiliza los recursos del host donde se ejecuta su motor.

Para automatización, `docker compose up --build --exit-code-from builder` propaga el código de salida. `docker compose down` retira los contenedores y conserva los archivos generados.

Para probar en un equipo compatible, verifica `SHA256SUMS-<versión>` e instala únicamente `intel-graphics-installer_<versión>_amd64.deb` mediante el gestor de paquetes. Abre Graphics Driver Installer como usuario normal y selecciona Graphics Software para descargar el paquete `intel-graphics-assistant` de la publicación pública correspondiente. Se conserva el nombre de paquete anterior para actualizar el Manager existente sin eliminarlo durante la migración. Actualizar el instalador no sustituye el ejecutable del Manager; los auxiliares compartidos sí pertenecen al instalador. Los borradores de GitHub no están disponibles para la descarga.

## Estructura

| Ruta | Responsabilidad |
| --- | --- |
| `cmd/installer` | Entrada del asistente |
| `cmd/manager` | Entrada independiente del administrador |
| `internal/app` | Orquestación, inventario, acceso a procesos, sesiones, runtimes y recuperación |
| `internal/domain` | Reglas puras de planificación y comparación de versiones |
| `internal/application` | Casos de uso y puertos de versiones y cómputo |
| `cmd/compute-admin` | Entrada privilegiada acotada para APT |
| `internal/adapters/outbound` | APT, publicaciones oficiales y migración de acceso |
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

`VERSION` es la fuente única de la versión del producto. Usamos SemVer 2.0.0: MAJOR.MINOR.PATCH y un sufijo opcional de prerelease. Ejemplo `0.5.0-alpha.4`; el DEB usa `0.5.0~alpha.4` para conservar el orden de paquetes. Etiquetas Git con prefijo `v`. Las versiones de controladores no son la versión de la aplicación. Mantener historial en `CHANGELOG.md`; no renombrar scripts cada vez que se cambia el código.

## Calidad y SonarQube

La compilación normal ejecuta todas las pruebas locales. SonarQube es opcional durante el desarrollo, no durante el perfil de publicación:

- `docker compose --profile sonar up --build`: genera los reportes y analiza el código en un servidor privado previamente configurado.
- `docker compose --profile release up --build`: ejecuta los controles de calidad, pero bloquea la publicación de binarios hasta completar la auditoría de licencias y seguridad.

Consulta [docs/quality.md](docs/quality.md) para configurar las credenciales y el servidor privado. No se envía código a ningún servicio de análisis en la compilación normal.

## Seguridad

No ejecutamos el frontend como root. La instalación del DEB y la ejecución del asistente son operaciones distintas; no hay scripts de mantenedor que ejecuten un segundo APT. La reparación nativa de cómputo usa una autorización Polkit específica, un plan APT acotado y validación de los archivos antes de DPKG. No se autorizan eliminaciones, reducciones de versión ni cambios ajenos a la lista de paquetes permitida. Mesa y la restauración de paquetes del sistema siguen bloqueadas. La transacción no es un respaldo atómico; conserva un punto de recuperación. El resto del sistema y las aplicaciones personales no se modifican intencionalmente.

El código original se distribuye bajo [Apache-2.0](LICENSE). Los controladores y dependencias conservan sus licencias; consulta [software de terceros](docs/third-party.md) y [NOTICE](NOTICE). El proyecto no está afiliado ni respaldado por Intel. El software se proporciona sin garantías en la medida permitida por la ley.

## Identidad y compatibilidad del escritorio

El nombre visible es Graphics Driver Installer o Graphics Software, con un icono original; Intel identifica el hardware compatible, no al autor del proyecto. No se incluye el logotipo oficial. La ventana se aloja mediante GTK 3 y WebKitGTK, con un proceso dedicado sin Chrome ni Chromium. La integración X11/Wayland y el muelle deben probarse en cada escritorio. El tray residente sigue pendiente.

La instalación limpia local conserva una copia gestionada anterior por componente y versión después de validar el nuevo controlador. Las copias anteriores no reconocidas no se borran. La reinstalación de Mesa requerirá una transacción APT auditada, no la eliminación previa indiscriminada de bibliotecas gráficas. Las simulaciones de retirada enumeran paquetes afectados, no garantizan que la actualización posterior sea viable.

La compatibilidad de instalación local es experimental y se limita a Deepin 25 / Arc B580. El resto de distribuciones dispone de detección, no de instalación de controladores. Consulta [CONTRIBUTING.md](CONTRIBUTING.md) y [SECURITY.md](SECURITY.md). Cualquier enlace de donaciones se limitará al repositorio.

Consulta los [agradecimientos](ACKNOWLEDGEMENTS.md), el [inventario preliminar de dependencias](docs/legal/dependency-inventory.md) y la [política de distribución](docs/legal/redistribution-policy.md). Graphics Software es una aplicación independiente para gráficos Intel, no el producto oficial Intel Graphics Software. La publicación de binarios está bloqueada durante esta fase de desarrollo.
