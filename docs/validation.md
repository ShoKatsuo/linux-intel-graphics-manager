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
- Spanish/English installer strings are provided; technical diagnostics may remain in their original language. Manager localization, tray, full compute validation and privileged APT transactions are pending.
- Retention is one managed recovery copy per component and reference version after successful checks; unrecognized or unverified copies are preserved. Compute checks without an existing executable probe only verify linkage, not a GPU kernel. System package rollback is not yet implemented.

## Installer authorization and manager settings

Cancel the system authorization dialog and verify that setup and installation remain disabled. Retry authentication, then check that the installation plan can be reviewed. Recheck authorization after expiry before any component mutation. Open Graphics Software without root; test system, light and dark themes, language selection and persistence, and verify that operation details are only visible for relevant operations. Third-party licensing and the bilingual terms are accessible in the package documentation. Real Polkit, GTK/WebKitGTK, Deepin and the release quality gate require platform validation.

### Native Blender and Intel Arc

Run `bash scripts/blender-oneapi.sh repair /absolute/path/to/blender` as the desktop user. The existing compute runtime is tested first. If Cycles cannot enumerate a oneAPI device, the original Level Zero Loader v1.36.0 Ubuntu 22.04 amd64 package is downloaded from https://github.com/oneapi-src/level-zero/releases/tag/v1.36.0 and checked against the published SHA-256. Extraction is isolated; no system packages are installed. The candidate is preserved only if Cycles enumerates a device. Package copyright and license files are preserved in the extracted tree. This does not establish that a full Cycles render succeeds. The published B580 specification (20 Xe-cores, 12 GB nominal physical memory) comes from https://www.intel.com/content/www/us/en/products/sku/241598/intel-arc-b580-graphics/specifications.html. Driver-reported Xe memory usage requires CAP_PERFMON or CAP_SYS_ADMIN; no privileges are automatically added.
