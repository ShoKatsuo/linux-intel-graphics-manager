# Changelog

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
