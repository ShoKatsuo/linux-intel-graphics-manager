# Calidad y análisis privado

## Comprobaciones automáticas

`make quality` genera `reports/tests.json`, `reports/coverage.out`, `reports/coverage-summary.txt`, `reports/race.txt` y `reports/toolchain.txt`. El build se detiene ante errores de formato Go, vet, pruebas o carreras. `make release` añade el Quality Gate remoto. `make build` es para desarrollo y no equivale a una publicación aprobada por SonarQube.

Criterio inicial propuesto: cobertura del código nuevo >= 80%, duplicación del código nuevo <= 3%, sin problemas nuevos de seguridad o fiabilidad y revisión de hotspots. Configurar en el servidor (no se impone ni falsifica desde el scanner). Mantener la métrica global visible y subirla con pruebas reales de comportamiento, no con exclusiones artificiales.

## Reutilizar un SonarQube existente

Crear el proyecto privado `intel-graphics-community` y un token con alcance de análisis de ese proyecto. En la terminal de Kiri:

```bash
export SONAR_HOST_URL=http://127.0.0.1:9000
read -rs -p 'Token SonarQube: ' SONAR_TOKEN; echo
export SONAR_TOKEN
make sonar
unset SONAR_TOKEN
```

Ajustar la URL si se usa otro servidor privado. No enviar código a una instalación externa sin autorización. El scanner usa red del host Linux para alcanzar el servicio local; el token se pasa por variable de entorno, no por argumentos ni archivos versionados. SonarQube debe usar el proyecto y Quality Gate configurados por el administrador.

## Servidor propio opcional en Kiri

Se incluye un Compose con SonarQube Community Build y PostgreSQL. Antes de levantarlo, consultar los requisitos de host de SonarQube, incluidos `vm.max_map_count >= 524288`, `fs.file-max >= 131072` y recursos suficientes. No se modifica sysctl automáticamente.

```bash
sysctl vm.max_map_count fs.file-max
umask 077
printf 'SONAR_DB_PASSWORD=%s\n' "$(openssl rand -hex 32)" > infrastructure/sonarqube/.env
make sonar-up
```

No sobrescribir `.env` si ya existe: contiene la contraseña de la base de datos persistente. Abrir `http://127.0.0.1:9000` en Kiri (o túnel SSH autorizado); cambiar la contraseña de administración inicial y crear proyecto/token. El puerto se vincula solo a loopback y la base no publica puertos. `make sonar-down` conserva los volúmenes. No usar `down -v` como limpieza rutinaria.

Fuentes: documentación de SonarQube Community Build, https://docs.sonarsource.com/sonarqube-community-build/server-installation/pre-installation/linux y https://hub.docker.com/_/sonarqube.

## Evidencia de esta entrega

Pruebas y empaquetado ejecutados con Go local 1.23.2 en el entorno de preparación. El Dockerfile fija Go 1.27.5; Docker y un servidor SonarQube no estaban disponibles para probar sus flujos aquí. No se ha certificado el Quality Gate ni una instalación real en Yui. Véase `validation.md` para resultados de la ejecución local. Las imágenes Docker son tags concretos del toolchain principal y SonarQube; PostgreSQL usa un tag de rama para parches de mantenimiento. Fijar digests en el entorno de release una vez validados.
