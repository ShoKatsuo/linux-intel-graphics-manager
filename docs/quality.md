# Calidad y análisis privado

## Comprobaciones automáticas

`docker compose up --build` ejecuta formato Go, vet, pruebas, cobertura y race dentro del servicio `builder`. Genera `reports/tests.json`, `coverage.out`, `coverage-summary.txt`, `race.txt`, `toolchain.txt`, `source.sha256` y `build-status.txt`. Si una prueba falla, no se publica un nuevo paquete. El manifiesto permite comprobar que los archivos analizados coinciden con los utilizados en la compilación. No editar el proyecto mientras se ejecuta el pipeline.

Criterio inicial propuesto: cobertura del código nuevo >= 80%, duplicación <= 3%, sin problemas nuevos de seguridad o fiabilidad y revisión de hotspots. Configurar en el servidor; no se impone ni falsifica desde el scanner. Mantener visible la cobertura global y mejorarla mediante pruebas reales.

## Reutilizar un SonarQube existente

Crear el proyecto privado `intel-graphics-community` y un token de análisis con alcance de proyecto. Configurar desde una terminal Bash:

```bash
export SONAR_HOST_URL=http://127.0.0.1:9000
read -rs -p 'Token SonarQube: ' SONAR_TOKEN; echo
export SONAR_TOKEN
docker compose --profile sonar up --build
unset SONAR_TOKEN
```

El scanner usa red del host (Linux; en Docker Desktop puede requerir habilitar esa función). Ajustar la URL para el servidor privado. No enviar código a una instalación externa sin autorización. El token se pasa por el entorno, no se versiona; los administradores de Docker pueden inspeccionar variables de contenedores. Retirar el contenedor del scanner después del análisis con `docker compose --profile sonar down`.

Para generar el paquete del perfil de publicación, con el servidor y credenciales configurados, usar `docker compose --profile release up --build`. El servicio `release` depende de que el scanner finalice correctamente y verifica el manifiesto de fuentes y el checksum del paquete antes de copiarlo a `dist/release/`. Revisar los códigos de salida con `docker compose --profile release ps -a`. No usar `--exit-code-from` en el pipeline multiservicio: detendría otros servicios al terminar la primera etapa. No ejecutar `release` de forma aislada. Si hay archivos de una publicación anterior, no confundirlos con la ejecución actual. Esta puerta de calidad no certifica hardware, seguridad ni compatibilidad de la distribución.

## Servidor privado opcional

Se incluye un Compose independiente para SonarQube Community Build y PostgreSQL. Comprobar los requisitos de host, incluidos `vm.max_map_count >= 524288`, `fs.file-max >= 131072` y recursos suficientes. No se modifica sysctl automáticamente.

```bash
sysctl vm.max_map_count fs.file-max
umask 077
# Crear solo si no existe
if [ ! -e infrastructure/sonarqube/.env ]; then
    printf 'SONAR_DB_PASSWORD=%s\n' "$(openssl rand -hex 32)" > infrastructure/sonarqube/.env
fi
docker compose --env-file infrastructure/sonarqube/.env -f infrastructure/sonarqube/compose.yaml up -d
```

Abrir `http://127.0.0.1:9000` desde el host o mediante túnel SSH autorizado; cambiar la contraseña inicial y crear proyecto/token. El puerto se vincula a loopback y la base no publica puertos. Para detenerlo, sustituir `up -d` por `down`. No usar `down -v` como limpieza rutinaria. Mantener las credenciales fuera de Git.

Fuentes: https://docs.sonarsource.com/sonarqube-community-build/server-installation/pre-installation/linux y https://hub.docker.com/_/sonarqube.

Consultar `validation.md` para conocer las comprobaciones realizadas. Fijar digests de imágenes una vez validados.
