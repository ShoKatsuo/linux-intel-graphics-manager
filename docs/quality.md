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

El perfil `release` permanece bloqueado hasta completar la auditoría legal y de seguridad, incluso si SonarQube supera el Quality Gate. Los paquetes de desarrollo se generan con `docker compose up --build`. No publicar los artefactos de esta fase como binarios públicos. Consulta `docs/legal/redistribution-policy.md`.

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

### Tag-driven release preparation

A pushed version tag (`vX.Y.Z`) triggers `.github/workflows/release.yml`. The
workflow checks VERSION and the matching CHANGELOG.md section (only relevant headings are required), runs the existing Docker build, checks metadata of the installer and bundled manager payload and the versioned SHA256SUMS manifest,
and creates a GitHub release draft. It does not overwrite existing releases or
publish publicly; the existing artifact review gate still applies. Review the
exact draft assets before publishing. No personal token is required.
