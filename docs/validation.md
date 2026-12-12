# Validación de la entrega

- Compilador utilizado en la prueba local: Go 1.23.2 (Linux AMD64).
- Formato gofmt y go vet: superados.
- Pruebas unitarias: 14 pruebas principales, 36 resultados aprobados incluyendo subpruebas.
- Detector de carreras: superado.
- Cobertura global de sentencias Go: 16.0%.
- `internal/aptplan` y `internal/platform`: 100% de cobertura de sentencias en esta ejecución.
- Sintaxis JavaScript de ambas interfaces: comprobada con Node.
- Compilación de ambos ejecutables y empaquetado DEB: superados.
- `dpkg-deb --info` y listado de contenido: correctos; no se distribuyen fuentes Go.

No ejecutados aquí: Docker en Kiri, análisis SonarQube, instalación DEB en Deepin, ventanas gráficas reales y pruebas de GPU. No se ha aprobado una release pública. La cobertura aún es baja fuera de las reglas puras.
