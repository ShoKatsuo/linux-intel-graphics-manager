GO_IMAGE ?= golang:1.27.5-bookworm
SONAR_IMAGE ?= sonarsource/sonar-scanner-cli:12.5.0.4351_8.5.0
DOCKER_BUILD = docker build --platform linux/amd64 --build-arg GO_IMAGE=$(GO_IMAGE)

.PHONY: help quality test build sonar clean
help:
	@printf '%s\n' 'make quality  - pruebas, vet, cobertura y race dentro de Docker' 'make build    - genera DEB en dist tras pasar las pruebas' 'make sonar    - analiza en tu SonarQube privado; requiere SONAR_HOST_URL y SONAR_TOKEN' 'make clean    - elimina solo las salidas generadas del proyecto'
quality test:
	$(DOCKER_BUILD) --target reports --output type=local,dest=reports .
build:
	$(DOCKER_BUILD) --target artifacts --output type=local,dest=dist .
sonar: quality
	@test -n "$$SONAR_HOST_URL" && test -n "$$SONAR_TOKEN" || { echo 'Configura SONAR_HOST_URL y SONAR_TOKEN'; exit 1; }
	docker run --rm --network host --user "$$(id -u):$$(id -g)" -e SONAR_HOST_URL -e SONAR_TOKEN -e SONAR_USER_HOME=/tmp/.sonar -v "$(CURDIR):/usr/src" -w /usr/src $(SONAR_IMAGE) -Dsonar.projectVersion="$$(cat VERSION)" -Dsonar.qualitygate.wait=true
clean:
	rm -rf -- dist reports .scannerwork

.PHONY: sonar-up sonar-down release
sonar-up:
	docker compose --env-file infrastructure/sonarqube/.env -f infrastructure/sonarqube/compose.yaml up -d
sonar-down:
	docker compose --env-file infrastructure/sonarqube/.env -f infrastructure/sonarqube/compose.yaml down
release: sonar
	$(DOCKER_BUILD) --target artifacts --output type=local,dest=dist .
