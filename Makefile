.DEFAULT_GOAL := help

# Every documented target stands in exactly one CLASS_* list, and `make help` prints the
# lists as its sections. A target in none prints under UNCLASSIFIED. Every listed target is phony.
CLASS_developer := init hooks up up-attached down restart logs status \
	test test-frontend server-vm-test windows-vm-test test-tse-live test-tse-wizard test-e2e fuzz \
	lint-backend lint-frontend lint-e2e lint-website lint fmt-backend fmt-frontend fmt-repo fmt \
	build-relay build-starter-windows build-relay-windows \
	build-einzeldatei-windows build-einzeldatei-test starter-syso release-windows sqlc \
	local-up local-down local-logs db-shell seed clean \
	check-backend check-sqlc check-relay check-starter check-einzeldatei check-resolver check-proxy \
	check-format check-frontend check-e2e check-website check-scripts check-ci check-repo crm \
	check-database check-windows check-govulncheck check-audit check-vuln check-integration check check-all verify \
	website-dev website-build website-screenshots help
CLASS_production := prod-init prod-up prod-update prod-down prod-logs prod-backup prod-restore \
	prod-backup-verify prod-admin-zuruecksetzen prod-harden prod-release \
	rocks-up rocks-down rocks-logs rocks-reset-and-seed rocks-backup

.PHONY: $(CLASS_developer) $(CLASS_production)

# Development

init: ## .env erzeugen (idempotent, sichere Secrets)
	./scripts/init-env.sh

# --git-path resolves core.hooksPath and a linked worktree's shared hooks dir. Run it from the
# main checkout: the link is absolute, and a removed worktree would leave it dangling.
# A dangling link of ours, say into a removed worktree, is re-linked.
hooks: ## pre-push-Hook installieren (verlinkt scripts/pre-push.sh; verweigert einen fremden Hook)
	@hook="$$(git rev-parse --path-format=absolute --git-path hooks)/pre-push"; \
	src="$$(git rev-parse --show-toplevel)/scripts/pre-push.sh"; \
	case "$$(readlink "$$hook")" in \
	  */scripts/pre-push.sh) if [ -e "$$hook" ]; then \
	       echo "hooks: $$hook already links to $$(readlink "$$hook")"; \
	     else \
	       ln -sfn "$$src" "$$hook" && echo "hooks: $$hook dangled; now -> $$src"; \
	     fi ;; \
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

test-tse-live: ## TSE-Live-Suite gegen fiskaly TEST (eigene TSS je Lauf, danach deaktiviert; Wegwerf-Postgres)
	./scripts/test-tse-live.sh

test-tse-wizard: ## Geführte TSE-Einrichtung im Browser gegen fiskaly TEST (eigener e2e-Stack, TSS danach deaktiviert)
	cd e2e && pnpm install --frozen-lockfile && pnpm exec playwright install chromium
	./scripts/test-tse-live.sh wizard

test-e2e: ## E2E-Tests (Playwright) gegen E2E_BASE_URL oder einen eigenen docker-compose.e2e.yml-Stack
	@# Nur der e2e-Stack setzt JOTTI_ENABLE_TEST_API=1, das der Seed jeder Spec braucht.
	cd e2e && pnpm install --frozen-lockfile && pnpm exec playwright install chromium
	@if [ -n "$$E2E_BASE_URL" ]; then \
	  cd e2e && pnpm test; \
	else \
	  ./scripts/e2e-stack.sh pnpm --dir e2e test; \
	fi

server-vm-test: ## Rauchtest der Produktion auf einem frischen Ubuntu-Server in einer lokalen VM (VERSION=<vX.Y.Z|lokal>, braucht KVM)
	./scripts/server-vm.sh "$(VERSION)"

windows-vm-test: ## jotti.exe auf einem frischen Windows 11 in einer lokalen VM prüfen (EXE=<Pfad>, UMZUG=<vX.Y.Z> für den Umzug von Docker, braucht KVM)
	cd e2e && pnpm install --frozen-lockfile && pnpm exec playwright install chromium
	./scripts/windows-vm.sh "$(EXE)" $(UMZUG)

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

lint-backend: ## Backend Linting mit golangci-lint (inkl. Integrationstest-Dateien)
	cd backend && golangci-lint run

lint-frontend: ## Frontend Linting (oxlint, typbewusst)
	cd frontend && pnpm lint

lint-e2e: ## E2E-Suite Linting (oxlint, typbewusst)
	cd e2e && pnpm lint

lint-website: ## Website Linting (oxlint, typbewusst)
	cd website && pnpm lint

lint: lint-backend lint-frontend lint-e2e lint-website check-scripts ## Backend-, Frontend-, E2E-, Website- und Shell-Linting

# Formatierung

fmt-backend: ## Backend Code formatieren (goimports)
	cd backend && go tool goimports -w .

fmt-frontend: ## Frontend Lint-Fixes anwenden (oxlint --fix)
	cd frontend && pnpm lint:fix

PRETTIER_GLOB := "**/*.{ts,tsx,js,mjs,cjs,json,css,md,html,yml,yaml}"

fmt-repo: ## Repo-weite Prettier-Formatierung schreiben (Gegenstück zu check-format)
	frontend/node_modules/.bin/prettier --write $(PRETTIER_GLOB)

fmt: fmt-backend fmt-frontend fmt-repo ## Backend, Frontend und Repo-Prettier formatieren

# Build

# Version-String für die Windows-Exes (per ldflags einkompiliert). Der
# Release-Workflow ruft die Targets mit VERSION=<tag> auf.
VERSION ?= dev

RELEASE_NAME := jotti-windows-$(VERSION)
RELEASE_DIR := dist/$(RELEASE_NAME)

build-relay: ## Print-Relay-Binary kompilieren
	cd windows/relay && go build -o relay .

build-starter-windows: ## Windows-Starter (jotti-start.exe) cross-kompilieren (VERSION=… für die Versionszeile)
	cd windows/starter && GOOS=windows GOARCH=amd64 go build -ldflags "-X main.version=$(VERSION)" -o jotti-start.exe .

build-relay-windows: ## Windows-Relay (jotti-relay.exe) cross-kompilieren (VERSION=… für die Versionszeile)
	cd windows/relay && GOOS=windows GOARCH=amd64 go build -ldflags "-X main.version=$(VERSION)" -o jotti-relay.exe .

build-einzeldatei-windows: ## Windows-Einzeldatei (jotti.exe) mit Postgres, App und Migrationen cross-kompilieren (VERSION=…)
	VERSION="$(VERSION)" ./scripts/einzeldatei-assets.sh
	VERSION="$(VERSION)" ./scripts/einzeldatei-build.sh

build-einzeldatei-test: ## Drei jotti.exe für den Smoke-Modus betrieb nach dist/: v0.0.1-ci, v0.0.2-ci und v0.0.3-ci mit scheiternder Migration; dazu docker.exe für uebernahme
	VERSION=v0.0.1-ci ./scripts/einzeldatei-assets.sh
	VERSION=v0.0.1-ci ./scripts/einzeldatei-build.sh dist/jotti.exe
	VERSION=v0.0.2-ci ./scripts/einzeldatei-build.sh dist/jotti-neu.exe
	VERSION=v0.0.3-ci KAPUTT=1 ./scripts/einzeldatei-build.sh dist/jotti-kaputt.exe
	cd windows/einzeldatei && GOOS=windows GOARCH=amd64 go build -o ../../dist/docker.exe ./testdata/docker

starter-syso: ## Windows-Manifest (rsrc_windows_amd64.syso) aus jotti-start.manifest neu erzeugen (selten noetig)
	cd windows/starter && go run github.com/akavel/rsrc@v0.10.2 -manifest jotti-start.manifest -arch amd64 -o rsrc_windows_amd64.syso

release-windows: build-starter-windows build-relay-windows ## Release-ZIP (Exes + Release-Compose + Doku) unter dist/ bauen (VERSION=… setzen; baut KEINE Images)
	rm -rf "$(RELEASE_DIR)"
	mkdir -p "$(RELEASE_DIR)"
	cp windows/starter/jotti-start.exe "$(RELEASE_DIR)/"
	cp windows/relay/jotti-relay.exe "$(RELEASE_DIR)/"
	cp packaging/windows/jotti-stop.cmd "$(RELEASE_DIR)/"
	cp packaging/windows/jotti-restore.cmd "$(RELEASE_DIR)/"
	cp packaging/windows/jotti-repair.cmd "$(RELEASE_DIR)/"
	cp packaging/windows/jotti-passwort.cmd "$(RELEASE_DIR)/"
	cp packaging/windows/KURZANLEITUNG.md "$(RELEASE_DIR)/"
	cp .env.example "$(RELEASE_DIR)/"
	cp docker-compose.release.yml "$(RELEASE_DIR)/"
	# Migrationen liegen im jotti-migrate-Image (database/migrate/Dockerfile),
	# nicht im ZIP.
	# Das eingecheckte Compose bleibt Template; nur die gestagete Kopie wird gepinnt.
	sed -i 's|:RELEASE_VERSION|:$(VERSION)|g' "$(RELEASE_DIR)/docker-compose.release.yml"
	cd dist && zip -qr "$(RELEASE_NAME).zip" "$(RELEASE_NAME)"
	@echo "Release-ZIP erstellt: dist/$(RELEASE_NAME).zip"

# Code-Generierung

sqlc: ## sqlc Code generieren (aus SQL-Queries)
	cd backend && go tool sqlc generate

# Produktion

prod-init: ## Ersteinrichtung Produktion (.env prüfen, Images ziehen, Caddy Auto-TLS, Stack)
	./scripts/prod-init.sh

prod-up: ## Stack starten/neustarten mit gepinnter Version (kein Update; für Updates: make prod-update)
	./scripts/prod-up.sh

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

prod-admin-zuruecksetzen: ## Ausgesperrtem Admin ein neues Einmalpasswort geben (BENUTZER=<name> bei mehreren Admins)
	docker compose -f docker-compose.prod.yml exec -T backend jotti admin-zuruecksetzen "$(BENUTZER)"

prod-harden: ## Optionale Server-Härtung (ufw, unattended-upgrades, SSH nur per Schlüssel) — opt-in, idempotent
	./scripts/prod-harden.sh

# The tag goes only on origin/main's tip: release.yml then checks every area of a commit others can see,
# and publishes only when that passes. After a red run delete the tag, fix and tag again.
prod-release: ## Release-Tag v$(VERSION) auf origin/main setzen und pushen; release.yml prüft alle Bereiche, baut und veröffentlicht (VERSION=X.Y.Z)
	@echo "$(VERSION)" | grep -Eq '^[0-9]+\.[0-9]+\.[0-9]+$$' \
	  || { echo "FEHLER: VERSION=X.Y.Z setzen (gefunden: '$(VERSION)')" >&2; exit 1; }
	@BRANCH=$$(git rev-parse --abbrev-ref HEAD); \
	if [ "$$BRANCH" != "main" ]; then echo "FEHLER: nur auf main (aktuell: $$BRANCH)" >&2; exit 1; fi
	@git fetch --quiet origin main
	@SHA=$$(git rev-parse HEAD); \
	if [ "$$SHA" != "$$(git rev-parse origin/main)" ]; then echo "FEHLER: main weicht von origin/main ab; erst pushen oder pullen" >&2; exit 1; fi
	git tag -a -m "v$(VERSION)" v$(VERSION) && git push origin v$(VERSION)

# jotti.rocks Deployment

rocks-up: ## jotti.rocks Stack einrichten, starten und aktualisieren (Landing + Demo App, inkl. Caddyfile)
	docker compose -f docker-compose.rocks.yml up -d --build --remove-orphans
	docker image prune -f

rocks-down: ## jotti.rocks Stack stoppen
	docker compose -f docker-compose.rocks.yml down

rocks-logs: ## jotti.rocks Stack Logs folgen
	docker compose -f docker-compose.rocks.yml logs -f

rocks-reset-and-seed: ## jotti.rocks-DB resetten + Seed einspielen (Zertifikate bleiben erhalten) — nur Demo/Staging
	./scripts/reset-and-seed.sh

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

check-proxy: ## Lokales Proxy-Entrypoint-Binary komplett prüfen (Deps, Format, Lint, Vet, Test, Build)
	cd reverse-proxy && $(go-module-check)

check-format: ## Repo-weite Prettier-Formatierung prüfen (ts, tsx, js, mjs, cjs, json, css, md, html, yml, yaml)
	cd frontend && pnpm install --frozen-lockfile
	frontend/node_modules/.bin/prettier --check $(PRETTIER_GLOB)

check-frontend: ## Frontend komplett prüfen (Typen, Lint, knip, Test, Build)
	cd frontend && pnpm install --frozen-lockfile
	cd frontend && pnpm typecheck && pnpm lint && pnpm knip && pnpm test && pnpm build

check-e2e: ## E2E-Suite prüfen (Typen, Lint, knip, ohne Stack)
	cd e2e && pnpm install --frozen-lockfile && pnpm typecheck && pnpm lint && pnpm knip

check-scripts: ## Skripte prüfen (shellcheck, Tests von scripts/crm und scripts/lib.sh)
	shellcheck -x scripts/*.sh
	python3 -m unittest -q scripts/crm/test_crm.py
	bash scripts/test-lib.sh

check-ci: ## GitHub-Workflows mit actionlint prüfen (wie CI)
	actionlint

# The docs scan is the handbook's check-docs.sh. HANDBOOK defaults to a clone beside the main checkout.
# CI checks one out, and with CI set a missing clone fails the gate instead of skipping the scan.
# Excluded from the scan: plans, statute texts, legal texts binding as worded, the Verfahrensdokumentation template.
HANDBOOK ?= $(shell git rev-parse --path-format=absolute --git-common-dir)/../../handbook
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
# the workspace would raise them to the highest any module requires. GOTOOLCHAIN pins the
# stdlib to the go directive; a newer local Go would hide its advisories. The tool is resolved first: with GOOS=windows Go would build it for Windows.
GOVULNENV := GOWORK=off GOTOOLCHAIN=go$(shell awk '$$1 == "go" { print $$2; exit }' backend/go.mod)
GO_MODULES := backend resolver reverse-proxy windows/relay windows/starter windows/einzeldatei
AUDIT_PROJECTS := frontend website

check-govulncheck: ## Go-Module auf erreichbare Schwachstellen prüfen (govulncheck, braucht Netz)
	@tool=$$($(GOVULNENV) go -C backend tool -n govulncheck) || exit 1; \
	failed=0; for module in $(GO_MODULES); do \
		target=; case $$module in windows/*) target="GOOS=windows GOARCH=amd64";; esac; \
		echo "→ $$module $$target"; \
		env $(GOVULNENV) $$target "$$tool" -C "$(CURDIR)/$$module" ./... || failed=1; \
	done; exit $$failed

check-audit: ## Produktions-Abhängigkeiten per pnpm audit prüfen, rot ab high (braucht Netz)
	@failed=0; for project in $(AUDIT_PROJECTS); do \
		echo "→ $$project"; \
		(cd "$$project" && pnpm audit --prod --audit-level high) || failed=1; \
	done; exit $$failed

check-vuln: check-govulncheck check-audit ## Schwachstellen-Scans wie die vuln-scan-Jobs in ci.yml (braucht Netz)

check-integration: ## Integrationstests gegen echte Datenbank ausführen
	./scripts/test-integration.sh

# Each area of scripts/areas has a check-<area> target; these two name the areas without a target of their own.
check-database: check-backend ## Bereich database: Backend-Gate mit sqlc diff (Migrationen spielen check-integration und CI ein)
check-windows: check-relay check-starter ## Bereich windows: Print-Relay und Windows-Starter

# check runs the always-on gates, then check-<area> for each area scripts/changed-areas.sh selects.
# Always-on: attribution, ui-labels and links read the whole tree, so no area scopes them.
# The selector runs in the recipe, not in $(shell): its failure then stops make.
# A green run on a clean tree stamps HEAD; scripts/pre-push.sh then pushes that commit ungated.
check: check-repo check-format ## Repo-Gates plus die seit origin/main geänderten Bereiche (inkl. Arbeitsbaum); Gate jeder Änderung
	@areas="$$(scripts/changed-areas.sh)" || exit 1; \
	targets="$$(for a in $$areas; do printf 'check-%s ' "$$a"; done)"; \
	echo "check: $${targets:-kein Bereich geändert}"; \
	if [ -n "$$areas" ]; then $(MAKE) --no-print-directory $$targets || exit 1; fi; \
	[ -n "$$(git status --porcelain)" ] || git rev-parse HEAD > "$$(git rev-parse --git-path check-stamp)"

check-all: check-repo check-format ## Alle Bereiche plus Schwachstellen-Scans, ohne DB-Integration (Scans brauchen Netz)
	@areas="$$(scripts/changed-areas.sh --list)" || exit 1; \
	$(MAKE) --no-print-directory $$(for a in $$areas; do printf 'check-%s ' "$$a"; done) check-vuln

verify: check-all check-integration ## Vollständige Prüfung inkl. Integrationstests

# Website (Astro + Starlight, website/)

website-dev: ## Astro Dev-Server starten (http://localhost:4321), liest docs/ live
	cd website && pnpm dev

website-build: ## Website bauen (Astro Build → website/dist)
	cd website && pnpm build

check-website: ## Website prüfen (Lint, knip, Vitest, astro check, Build)
	cd website && pnpm install --frozen-lockfile && pnpm lint && pnpm knip && pnpm test && pnpm check

# Port des selbst gestarteten Screenshot-Stacks (parametrierbar für parallele Läufe).
E2E_SCREENSHOT_PORT ?= 8080

website-screenshots: ## App-Bilder nach website/src/assets/screenshots/ und docs/leitfaden/bilder/, Vorschaubild nach website/public/ (e2e-Stack)
	@# e2e/website/screenshots.mjs nimmt die Motive der Startseite hell und dunkel auf, die
	@# des Leitfadens nur hell, danach das Vorschaubild og.png. Ohne E2E_BASE_URL gegen einen
	@# eigenen docker-compose.e2e.yml-Stack (JOTTI_ENABLE_TEST_API=1), der danach abgeräumt wird.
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
