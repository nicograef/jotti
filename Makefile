.DEFAULT_GOAL := help

# Every documented target stands in exactly one CLASS_* list, and `make help` prints the
# lists as its sections. A target in none prints under UNCLASSIFIED. Every listed target is phony.
CLASS_developer := init hooks up up-attached down restart logs status \
	test test-frontend test-integration test-tse-live test-tse-live-setup test-all test-e2e fuzz \
	lint-backend lint-backend-full lint-frontend lint-e2e lint-website lint fmt-backend fmt-frontend fmt-repo fmt \
	build-backend build-relay build-resolver build-local-proxy build-starter-windows build-relay-windows \
	build-einzeldatei-windows starter-syso einzeldatei-syso release-windows build-frontend build sqlc \
	local-up local-down local-logs db-shell seed clean \
	check-tools check-tools-integration check-backend check-sqlc check-relay check-starter check-einzeldatei check-resolver \
	check-local-proxy check-format check-frontend check-e2e check-shell check-workflows check-repo crm \
	check-database check-proxy check-windows check-website check-scripts check-ci \
	check-govulncheck check-audit check-vuln check-integration check check-all check-full verify \
	website-dev website-build website-test website-check website-screenshots help
CLASS_production := prod-init prod-up prod-update prod-down prod-logs prod-backup prod-restore \
	prod-backup-verify prod-harden prod-release \
	rocks-init rocks-up rocks-down rocks-logs rocks-reset-and-seed rocks-backup

.PHONY: $(CLASS_developer) $(CLASS_production)

# Development

init: ## .env erzeugen (idempotent, sichere Secrets)
	./scripts/init-env.sh

# --git-path resolves core.hooksPath and a linked worktree's shared hooks dir. Run it from the
# main checkout: the link is absolute, and a removed worktree would leave it dangling.
hooks: ## pre-push-Hook installieren (verlinkt scripts/pre-push.sh; verweigert einen fremden Hook)
	@hook="$$(git rev-parse --path-format=absolute --git-path hooks)/pre-push"; \
	src="$$(git rev-parse --show-toplevel)/scripts/pre-push.sh"; \
	case "$$(readlink "$$hook")" in \
	  */scripts/pre-push.sh) echo "hooks: $$hook already links to $$(readlink "$$hook")" ;; \
	  *) if [ -e "$$hook" ] || [ -L "$$hook" ]; then \
	       echo "hooks: $$hook is not ours; move it aside first" >&2; exit 1; \
	     fi; \
	     mkdir -p "$$(dirname "$$hook")" && ln -s "$$src" "$$hook" && echo "hooks: $$hook -> $$src" ;; \
	esac

up: ## Dev-Stack starten (docker compose, detached)
	docker compose up --build -d

up-attached: ## Dev-Stack starten (Vordergrund, mit Logs)
	docker compose up --build

down: ## Dev-Stack stoppen
	docker compose down

restart: down up ## Dev-Stack neu starten

logs: ## Dev-Stack Logs folgen
	docker compose logs -f

status: ## Status aller Dev-Container anzeigen
	docker compose ps

# Tests

test: ## Backend Unit-Tests ausführen
	cd backend && go test -race -shuffle=on ./...

test-frontend: ## Frontend Tests ausführen
	cd frontend && pnpm test

test-integration: ## Integrationstests ausführen
	./scripts/test-integration.sh

test-tse-live: ## TSE-Live-Suite gegen die fiskaly-TEST-TSS (Wegwerf-Postgres + Migrationen + Live-Tests, legt keine TSS an)
	./scripts/test-tse-live.sh

test-tse-live-setup: ## Voller TSE-Setup-Durchlauf gegen fiskaly-TEST (ACHTUNG: legt eine unlöschbare TSS im TEST-Konto an)
	@test -f .env.fiskaly-test || { echo "FEHLER: .env.fiskaly-test fehlt. Vorlage: .env.fiskaly-test.example"; exit 1; }
	cd backend && set -a && . ../.env.fiskaly-test && set +a && JOTTI_TSE_LIVE=1 go test -tags=integration -count=1 -v -run 'LiveVollerDurchlauf' ./repository/tse_repo/

test-all: test test-frontend ## Alle Unit-Tests (Backend + Frontend)

test-e2e: ## E2E-Tests (Playwright) gegen E2E_BASE_URL oder einen eigenen docker-compose.e2e.yml-Stack
	@# Nur der e2e-Stack setzt JOTTI_ENABLE_TEST_API=1, das der Seed jeder Spec braucht.
	cd e2e && pnpm install --frozen-lockfile && pnpm exec playwright install chromium
	@if [ -n "$$E2E_BASE_URL" ]; then \
	  cd e2e && pnpm test; \
	else \
	  ./scripts/e2e-stack.sh pnpm --dir e2e test; \
	fi

fuzz: ## Fuzz-Targets länger laufen lassen (je Target 90s; kein CI-Dauerlauf)
	cd backend && go test -run='^$$' -fuzz='FuzzApplyEvent$$' -fuzztime=90s ./domain/kasse/
	cd backend && go test -run='^$$' -fuzz='FuzzSerializeCSV$$' -fuzztime=90s ./api/fiskal/dsfinvk/
	cd backend && go test -run='^$$' -fuzz='FuzzFormatKassenbeleg$$' -fuzztime=90s ./api/druck/bondruck/application/escpos/

# Linting

# goimports is a tool of backend/go.mod; go.work makes it the one pin for every Go module.
# $(goimports-check) fails when goimports would rewrite a file below the current directory,
# or fails itself. golangci-lint skips files of another GOOS (*_windows.go), so it stays.
goimports-check = ( out=$$(go tool goimports -l .) && { [ -z "$$out" ] || { echo "Go files are not properly formatted:"; echo "$$out"; exit 1; }; } )
# $(go-module-check) is the gate of one Go module, run in its directory; CI runs it through the check-* targets.
go-module-check = go mod verify && go mod tidy -diff && golangci-lint run && $(goimports-check) && go vet ./... && go test -count=1 -race -shuffle=on ./... && go build -o /dev/null ./...

lint-backend: ## Backend Linting (go vet + goimports)
	cd backend && go vet ./... && $(goimports-check)

lint-backend-full: ## Backend Linting mit golangci-lint (inkl. Integrationstest-Dateien)
	cd backend && golangci-lint run

lint-frontend: ## Frontend Linting (oxlint, typbewusst)
	cd frontend && pnpm lint

lint-e2e: ## E2E-Suite Linting (oxlint, typbewusst)
	cd e2e && pnpm lint

lint-website: ## Website Linting (oxlint, typbewusst)
	cd website && pnpm lint

lint: lint-backend lint-frontend lint-e2e lint-website check-shell ## Backend-, Frontend-, E2E-, Website- und Shell-Linting

# Formatierung

fmt-backend: ## Backend Code formatieren (goimports)
	cd backend && go tool goimports -w .

fmt-frontend: ## Frontend Code formatieren (Prettier + oxlint --fix)
	cd frontend && pnpm format && pnpm lint:fix

PRETTIER_GLOB := "**/*.{ts,tsx,js,mjs,cjs,json,css,md,yml,yaml}"

fmt-repo: ## Repo-weite Prettier-Formatierung schreiben (Gegenstück zu check-format)
	frontend/node_modules/.bin/prettier --write $(PRETTIER_GLOB)

fmt: fmt-backend fmt-frontend fmt-repo ## Backend, Frontend und Repo-Prettier formatieren

# Build

# Version-String für die Windows-Exes (per ldflags einkompiliert). Der
# Release-Workflow ruft die Targets mit VERSION=<tag> auf.
VERSION ?= dev

RELEASE_NAME := jotti-windows-$(VERSION)
RELEASE_DIR := dist/$(RELEASE_NAME)

build-backend: ## Backend kompilieren
	cd backend && go build ./...

build-relay: ## Print-Relay-Binary kompilieren
	cd windows/relay && go build ./...

build-resolver: ## DNS-Resolver-Binary kompilieren
	cd resolver && go build ./...

build-local-proxy: ## Lokales Proxy-Entrypoint-Binary kompilieren
	cd reverse-proxy && go build ./...

build-starter-windows: ## Windows-Starter (jotti-start.exe) cross-kompilieren (VERSION=… für die Versionszeile)
	cd windows/starter && GOOS=windows GOARCH=amd64 go build -ldflags "-X main.version=$(VERSION)" -o jotti-start.exe .

build-relay-windows: ## Windows-Relay (jotti-relay.exe) cross-kompilieren (VERSION=… für die Versionszeile)
	cd windows/relay && GOOS=windows GOARCH=amd64 go build -ldflags "-X main.version=$(VERSION)" -o jotti-relay.exe .

build-einzeldatei-windows: ## Windows-Einzeldatei (jotti.exe) mit Postgres, App und Migrationen cross-kompilieren (VERSION=…)
	VERSION="$(VERSION)" ./scripts/einzeldatei-assets.sh
	cd windows/einzeldatei && GOOS=windows GOARCH=amd64 go build -ldflags "-X main.version=$(VERSION)" -o jotti.exe .

starter-syso: ## Windows-Manifest (rsrc_windows_amd64.syso) aus jotti-start.manifest neu erzeugen (selten noetig)
	cd windows/starter && go run github.com/akavel/rsrc@v0.10.2 -manifest jotti-start.manifest -arch amd64 -o rsrc_windows_amd64.syso

einzeldatei-syso: ## Windows-Manifest der Einzeldatei (rsrc_windows_amd64.syso) aus jotti.manifest neu erzeugen (selten noetig)
	cd windows/einzeldatei && go run github.com/akavel/rsrc@v0.10.2 -manifest jotti.manifest -arch amd64 -o rsrc_windows_amd64.syso

release-windows: build-starter-windows build-relay-windows ## Release-ZIP (Exes + Release-Compose + Doku) unter dist/ bauen (VERSION=… setzen; baut KEINE Images)
	rm -rf "$(RELEASE_DIR)"
	mkdir -p "$(RELEASE_DIR)"
	cp windows/starter/jotti-start.exe "$(RELEASE_DIR)/"
	cp windows/relay/jotti-relay.exe "$(RELEASE_DIR)/"
	cp packaging/windows/jotti-stop.cmd "$(RELEASE_DIR)/"
	cp packaging/windows/jotti-restore.cmd "$(RELEASE_DIR)/"
	cp packaging/windows/jotti-repair.cmd "$(RELEASE_DIR)/"
	cp packaging/windows/KURZANLEITUNG.md "$(RELEASE_DIR)/"
	cp .env.example "$(RELEASE_DIR)/"
	cp docker-compose.release.yml "$(RELEASE_DIR)/"
	# Migrationen liegen im jotti-migrate-Image (database/migrate/Dockerfile),
	# nicht im ZIP.
	# Das eingecheckte Compose bleibt Template; nur die gestagete Kopie wird gepinnt.
	sed -i 's|:RELEASE_VERSION|:$(VERSION)|g' "$(RELEASE_DIR)/docker-compose.release.yml"
	cd dist && zip -qr "$(RELEASE_NAME).zip" "$(RELEASE_NAME)"
	@echo "Release-ZIP erstellt: dist/$(RELEASE_NAME).zip"

build-frontend: ## Frontend kompilieren
	cd frontend && pnpm build

build: build-backend build-frontend ## Backend + Frontend kompilieren

# Code-Generierung

sqlc: ## sqlc Code generieren (aus SQL-Queries)
	cd backend && go tool sqlc generate

# Produktion

prod-init: ## Ersteinrichtung Produktion (.env prüfen, Images ziehen, Caddy Auto-TLS, Stack)
	./scripts/prod-init.sh

prod-up: ## Stack starten/neustarten mit gepinnter Version (kein Update; für Updates: make prod-update)
	@bash -c '. scripts/lib.sh && require_pinned_version start >/dev/null'
	docker compose -f docker-compose.prod.yml up -d --remove-orphans

prod-update: ## Sicheres Update (Pre-Update-Backup, Images ziehen, Migrationen, Health-Check, Rollback-Anleitung)
	./scripts/prod-update.sh

prod-down: ## Produktions-Stack stoppen
	docker compose -f docker-compose.prod.yml down

prod-logs: ## Produktions-Stack Logs folgen
	docker compose -f docker-compose.prod.yml logs -f

prod-backup: ## Datenbank-Backup ziehen (pg_dump, gzip, rotiert BACKUP_KEEP)
	./scripts/prod-backup.sh

prod-restore: ## Datenbank aus Backup wiederherstellen (destruktiv, mit Bestätigung)
	./scripts/prod-restore.sh

prod-backup-verify: ## Backup probeweise in Wegwerf-Postgres einspielen (prüft Wiederherstellbarkeit)
	./scripts/prod-backup-verify.sh

prod-harden: ## Optionale Server-Härtung (ufw, fail2ban, unattended-upgrades, SSH nur per Schlüssel) — opt-in, idempotent
	./scripts/prod-harden.sh

# The tag goes only on origin/main's tip with a green CI push run: release.yml runs no tests,
# and a tag push would otherwise publish unpushed commits CI never saw. The area selection skips
# untouched jobs, so the tip also needs a green full run: `gh workflow run ci.yml --ref main`.
prod-release: ## Release-Tag v$(VERSION) auf grünem origin/main setzen und pushen; release.yml baut und veröffentlicht (VERSION=X.Y.Z)
	@echo "$(VERSION)" | grep -Eq '^[0-9]+\.[0-9]+\.[0-9]+$$' \
	  || { echo "FEHLER: VERSION=X.Y.Z setzen (gefunden: '$(VERSION)')" >&2; exit 1; }
	@BRANCH=$$(git rev-parse --abbrev-ref HEAD); \
	if [ "$$BRANCH" != "main" ]; then echo "FEHLER: nur auf main (aktuell: $$BRANCH)" >&2; exit 1; fi
	@git fetch --quiet origin main
	@SHA=$$(git rev-parse HEAD); \
	if [ "$$SHA" != "$$(git rev-parse origin/main)" ]; then echo "FEHLER: main weicht von origin/main ab; erst pushen oder pullen" >&2; exit 1; fi; \
	for EVENT in push workflow_dispatch; do \
	  CI=$$(gh run list --workflow ci.yml --branch main --event "$$EVENT" --commit "$$SHA" --json conclusion --jq '.[0].conclusion'); \
	  if [ "$$CI" != "success" ]; then \
	    echo "FEHLER: CI ($$EVENT) auf $$SHA ist '$$CI', nicht success" >&2; \
	    if [ "$$EVENT" = workflow_dispatch ]; then echo "Vollen Lauf starten: gh workflow run ci.yml --ref main" >&2; fi; \
	    exit 1; \
	  fi; \
	done
	git tag -a -m "v$(VERSION)" v$(VERSION) && git push origin v$(VERSION)

# jotti.rocks Deployment

rocks-init: ## jotti.rocks Ersteinrichtung (Stack bauen und starten, Zertifikate holt Caddy)
	./scripts/rocks-init.sh

rocks-up: ## jotti.rocks Stack starten/aktualisieren (Landing + Demo App, inkl. Caddyfile)
	docker compose -f docker-compose.rocks.yml up -d --build --remove-orphans
	docker compose -f docker-compose.rocks.yml up -d --no-deps --force-recreate reverse-proxy

rocks-down: ## jotti.rocks Stack stoppen
	docker compose -f docker-compose.rocks.yml down

rocks-logs: ## jotti.rocks Stack Logs folgen
	docker compose -f docker-compose.rocks.yml logs -f

rocks-reset-and-seed: ## jotti.rocks-DB resetten + Seed einspielen (Zertifikate bleiben erhalten) — nur Demo/Staging
	./scripts/reset-and-seed.sh --yes

rocks-backup: ## acme-dns-Datenbank vom VPS sichern, vom Laptop aus (DEST=<Verzeichnis>)
	./scripts/rocks-backup.sh "$(DEST)"

# Lokaler Betrieb (LAN, HTTPS via Caddy)

local-up: ## Lokalen LAN-Stack starten/aktualisieren (HTTPS via lokal.jotti.rocks + interner CA-Fallback) — siehe docs/leitfaden/installation.md
	@LAN_IP="$$(ip route get 1.1.1.1 2>/dev/null | awk '{for (i = 1; i <= NF; i++) if ($$i == "src") { print $$(i + 1); exit }}')"; \
	echo "Host-LAN-IP: $${LAN_IP:-<nicht erkannt>}"; \
	LAN_IP="$$LAN_IP" docker compose -f docker-compose.local.yml up -d --build --remove-orphans; \
	LAN_IP="$$LAN_IP" docker compose -f docker-compose.local.yml up -d --no-deps --force-recreate reverse-proxy; \
	echo "Status & Zugangsadresse: http://localhost:8484"

local-down: ## Lokalen LAN-Stack stoppen
	docker compose -f docker-compose.local.yml down

local-logs: ## Lokalen LAN-Stack Logs folgen
	docker compose -f docker-compose.local.yml logs -f

# Datenbank

db-shell: ## psql-Shell im Dev-Postgres öffnen
	docker exec -it jotti-postgres-dev psql -U $${POSTGRES_USER:-admin} -d jotti

BACKEND_CONTAINER ?= jotti-backend-dev
seed: ## Demo-Daten per Seeder-Subkommando einspielen (Guard + Projektions-Rebuild inklusive)
	docker exec $(BACKEND_CONTAINER) go run ./main.go seed

# Aufräumen

clean: ## Dev-Stack stoppen und Volumes entfernen
	docker compose down -v

# Qualitätsprüfung (CI-nah)

check-tools: ## Prüfen, ob lokale Verify-Tools installiert sind
	@for tool in golangci-lint shellcheck actionlint pnpm; do \
		if ! command -v $$tool >/dev/null 2>&1; then \
			echo "Fehlendes Tool: $$tool"; \
			echo "Installiere es mit scripts/setup-dev-tools.sh."; \
			exit 1; \
		fi; \
	done

check-tools-integration: ## Prüfen, ob migrate und Docker für Integrationstests verfügbar sind
	@if ! command -v migrate >/dev/null 2>&1; then \
		echo "Fehlendes Tool: migrate"; \
		echo "Installiere es mit scripts/setup-dev-tools.sh."; \
		exit 1; \
	fi
	@if ! command -v docker >/dev/null 2>&1; then \
		echo "Fehlendes Tool: docker"; \
		echo "Docker Engine manuell installieren (scripts/setup-dev-tools.sh installiert es nicht)."; \
		exit 1; \
	fi

check-backend: check-sqlc ## Backend komplett prüfen (sqlc diff, Deps, Lint inkl. Integrationstest-Dateien, Format, Vet, Test, Build)
	cd backend && $(go-module-check)

check-sqlc: ## Prüfen, ob backend/sqlc/dbgen zu Queries und Migrationen passt (sqlc diff)
	cd backend && go tool sqlc diff

check-relay: ## Print-Relay komplett prüfen (Deps, Format, Lint, Vet, Test, Build)
	cd windows/relay && $(go-module-check)

check-starter: ## Windows-Starter komplett prüfen (Deps, Format, Lint, Vet, Test, Build)
	cd windows/starter && $(go-module-check)

check-einzeldatei: ## Windows-Einzeldatei komplett prüfen (Deps, Format, Lint, Vet, Test, Build, Vet für Windows)
	cd windows/einzeldatei && $(go-module-check) && GOOS=windows go vet ./...

check-resolver: ## DNS-Resolver komplett prüfen (Deps, Format, Lint, Vet, Test, Build)
	cd resolver && $(go-module-check)

check-local-proxy: ## Lokales Proxy-Entrypoint-Binary komplett prüfen (Deps, Format, Lint, Vet, Test, Build)
	cd reverse-proxy && $(go-module-check)

check-format: ## Repo-weite Prettier-Formatierung prüfen (ts, tsx, js, mjs, cjs, json, css, md, yml, yaml)
	frontend/node_modules/.bin/prettier --check $(PRETTIER_GLOB)

check-frontend: ## Frontend komplett prüfen (Format, Typen, Lint, Test, Build)
	cd frontend && pnpm install --frozen-lockfile
	$(MAKE) check-format
	cd frontend && pnpm typecheck && pnpm lint && pnpm test && pnpm build

check-e2e: ## E2E-Suite prüfen (Format, Typen, Lint, ohne Stack)
	cd e2e && pnpm install --frozen-lockfile && pnpm format:check && pnpm typecheck && pnpm lint

check-shell: ## Shell-Skripte mit shellcheck prüfen (wie CI)
	shellcheck -x scripts/*.sh

check-workflows: ## GitHub-Workflows mit actionlint prüfen (wie CI)
	actionlint

# The docs scan is the handbook's check-docs.sh; it needs HANDBOOK, the path of a handbook clone.
# CI checks one out, and with CI set a missing clone fails the gate instead of skipping the scan.
# Excluded from the scan: plans, statute texts, legal texts binding as worded, the Verfahrensdokumentation template.
DOCS_FILES := git ls-files -z '*.md' ':(glob,exclude)docs/plans/**' ':(glob,exclude)docs/rechtsquellen/**' \
	':(exclude)TERMS.md' ':(exclude)CLA.md' ':(exclude)SERVICE.md' ':(exclude)docs/verfahrensdokumentation.md'

check-repo: ## Alle scripts/check-*.sh-Gates und den Doku-Scan des Handbuchs ausführen, Fehlschläge gesammelt am Ende
	@failed=""; \
	for script in scripts/check-*.sh; do \
		echo "→ $$script"; \
		bash "$$script" || failed="$$failed $$script"; \
	done; \
	echo "→ check-docs.sh"; \
	if [ -x "$(HANDBOOK)/plugin/scripts/check-docs.sh" ]; then \
		$(DOCS_FILES) | xargs -0 -r "$(HANDBOOK)/plugin/scripts/check-docs.sh" || failed="$$failed check-docs.sh"; \
	elif [ -n "$$CI" ]; then \
		echo "check-repo: no handbook clone at '$(HANDBOOK)'"; failed="$$failed check-docs.sh"; \
	else \
		echo "check-repo: no handbook clone at '$(HANDBOOK)'; docs scan skipped"; \
	fi; \
	if [ -n "$$failed" ]; then \
		echo "Fehlgeschlagene Gates:$$failed"; \
		exit 1; \
	fi

crm: ## Privates Vereinsregister in .crm/ prüfen, docs/feldfeedback.md daraus erzeugen, PII-Gate laufen lassen
	python3 scripts/crm/crm.py validate
	python3 scripts/crm/crm.py render
	frontend/node_modules/.bin/prettier --write docs/feldfeedback.md
	bash scripts/check-private-data.sh

# govulncheck is a tool of backend/go.mod; the vuln-scan jobs of ci.yml run these targets.
# GOWORK=off scans each module at its own go.mod versions, as its Docker image builds it:
# the workspace would raise them to the highest any module requires.
GOVULNCHECK := GOWORK=off go -C backend tool govulncheck
GO_MODULES ?= backend resolver reverse-proxy windows/relay windows/starter windows/einzeldatei
AUDIT_PROJECTS ?= frontend website

check-govulncheck: ## Go-Module auf erreichbare Schwachstellen prüfen (govulncheck, braucht Netz; GO_MODULES=… grenzt ein)
	@for module in $(GO_MODULES); do \
		echo "→ $$module"; \
		$(GOVULNCHECK) -C "$(CURDIR)/$$module" ./... || exit 1; \
	done

check-audit: ## Produktions-Abhängigkeiten per pnpm audit prüfen, rot ab high (braucht Netz; AUDIT_PROJECTS=… grenzt ein)
	@for project in $(AUDIT_PROJECTS); do \
		echo "→ $$project"; \
		(cd "$$project" && pnpm audit --prod --audit-level high) || exit 1; \
	done

check-vuln: check-govulncheck check-audit ## Schwachstellen-Scans wie die vuln-scan-Jobs in ci.yml (braucht Netz)

check-integration: check-tools-integration ## Integrationstests gegen echte Datenbank ausführen
	./scripts/test-integration.sh

# Each area of scripts/areas has a check-<area> target; the aliases name the areas no module target names.
check-database: check-backend ## Bereich database: Backend-Gate mit sqlc diff (Migrationen spielen check-integration und CI ein)
check-proxy: check-local-proxy ## Bereich proxy: lokales Proxy-Entrypoint-Binary
check-windows: check-relay check-starter ## Bereich windows: Print-Relay und Windows-Starter
check-website: website-check ## Bereich website: Website-Prüfung
check-scripts: check-shell ## Bereich scripts: shellcheck
check-ci: check-workflows ## Bereich ci: actionlint

# check runs the always-on gates, then check-<area> for each area scripts/changed-areas.sh selects.
# Always-on: attribution, ui-labels and links read the whole tree, so no area scopes them.
# The selector runs in the recipe, not in $(shell): its failure then stops make.
check: check-repo check-format ## Repo-Gates plus die seit origin/main geänderten Bereiche (inkl. Arbeitsbaum); Gate jeder Änderung
	@areas="$$(scripts/changed-areas.sh)" || exit 1; \
	targets="$$(for a in $$areas; do printf 'check-%s ' "$$a"; done)"; \
	echo "check: $${targets:-kein Bereich geändert}"; \
	[ -z "$$areas" ] || $(MAKE) --no-print-directory $$targets

check-all: check-tools check-repo check-format ## Alle Bereiche plus Schwachstellen-Scans, ohne DB-Integration (Scans brauchen Netz)
	@areas="$$(scripts/changed-areas.sh --list)" || exit 1; \
	$(MAKE) --no-print-directory $$(for a in $$areas; do printf 'check-%s ' "$$a"; done) check-vuln

check-full: check-all check-integration ## Vollständige Prüfung inkl. Integrationstests

verify: check-full ## Alias für vollständige Repo-Prüfung

# Website (Astro + Starlight, website/)
# Die Abhängigkeiten installiert scripts/setup-dev-tools.sh.

website-dev: ## Astro Dev-Server starten (http://localhost:4321), liest docs/ live
	cd website && pnpm dev

website-build: ## Website bauen (Astro Build → website/dist)
	cd website && pnpm build

website-test: ## Website Unit-Tests (Vitest)
	cd website && pnpm test

website-check: ## Website prüfen (Format, Lint, Vitest, astro check, Build)
	cd website && pnpm format:check && pnpm lint && pnpm test && pnpm check

# Port des selbst gestarteten Screenshot-Stacks (parametrierbar für parallele Läufe).
E2E_SCREENSHOT_PORT ?= 8080

website-screenshots: ## App-Screenshots + OG-Bild reproduzierbar neu erzeugen (e2e-Stack)
	@# Erzeugt jedes Website-Motiv hell+dunkel (website/src/assets/screenshots/)
	@# und das OG-Bild (website/src/assets/og-startseite.png) via
	@# e2e/website/screenshots.mjs; ohne E2E_BASE_URL gegen einen eigenen
	@# docker-compose.e2e.yml-Stack (JOTTI_ENABLE_TEST_API=1), der danach abgeräumt wird.
	cd e2e && pnpm install --frozen-lockfile && pnpm exec playwright install chromium
	@if [ -n "$$E2E_BASE_URL" ]; then \
	  echo "Nutze laufenden Stack: $$E2E_BASE_URL"; \
	  node e2e/website/screenshots.mjs; \
	else \
	  E2E_STACK_PORT=$(E2E_SCREENSHOT_PORT) E2E_STACK_PROJECT=jotti-screenshots \
	    ./scripts/e2e-stack.sh node e2e/website/screenshots.mjs; \
	fi

# Hilfe

# Column the help text wraps at.
HELP_WIDTH ?= 96

help: ## Alle Targets nach Klasse anzeigen (HELP_WIDTH=<n> verschiebt den Umbruch)
	@grep -hE '^[a-zA-Z0-9_-]+:.*##' $(firstword $(MAKEFILE_LIST)) \
	  | awk -v width=$(HELP_WIDTH) \
	        -v developer='$(CLASS_developer)' -v production='$(CLASS_production)' \
	        -f scripts/make-help.awk
