export GOCACHE := $(CURDIR)/.cache/go-build

.PHONY: test vet run build app popups-app charts-app cartesian-app polars-app catalog-app tooltips-app tabs-app selects-app comboboxes-app inputs-app dates-app icons-app snapshots generate verify-consumer
test:
	go test ./...
vet:
	go vet ./...
run:
	go run ./cmd/gallery
build:
	mkdir -p build
	CGO_ENABLED=0 go build -o build/gallery ./cmd/gallery
app:
	sh scripts/package-macos.sh
popups-app:
	sh scripts/package-macos.sh native-popups
charts-app:
	sh scripts/package-macos.sh chart-composition
cartesian-app:
	sh scripts/package-macos.sh chart-cartesian
polars-app:
	sh scripts/package-macos.sh chart-polar
catalog-app:
	sh scripts/package-macos.sh chart-catalog
tooltips-app:
	sh scripts/package-macos.sh tooltip-composition
tabs-app:
	sh scripts/package-macos.sh tabs-composition
selects-app:
	sh scripts/package-macos.sh select-composition
comboboxes-app:
	sh scripts/package-macos.sh desktop-combobox
inputs-app:
	sh scripts/package-macos.sh typed-input
dates-app:
	sh scripts/package-macos.sh date-composition
icons-app:
	sh scripts/package-macos.sh material-icons
snapshots:
	mkdir -p artifacts
	go run ./cmd/gallery -snapshot artifacts/gallery-light.png
	go run ./cmd/gallery -dark -snapshot artifacts/gallery-dark.png
	go run ./cmd/gallery -page themes -snapshot artifacts/gallery-themes.png
generate:
	go generate ./...
verify-consumer:
	go run ./cmd/verify-consumer

.PHONY: chrono-bundle verify-chrono
chrono-bundle:
	node scripts/chrono-date-bundle.mjs
verify-chrono:
	node scripts/chrono-date-bundle.mjs --check

.PHONY: docs docs-serve
docs/node_modules/.package-lock.json: docs/package.json docs/package-lock.json
	npm --prefix docs ci

docs: docs/node_modules/.package-lock.json
	mkdir -p build/docs/assets/licenses
	GOOS=js GOARCH=wasm go build -buildvcs=false -tags mygo_noinspector -ldflags="-s -w" -o build/docs/assets/preview.wasm ./docs
	cp "$$(go env GOROOT)/lib/wasm/wasm_exec.js" build/docs/assets/
	install -m 0644 "$$(go env GOROOT)/LICENSE" build/docs/assets/licenses/go.txt
	install -m 0644 "$$(go list -m -f '{{.Dir}}' github.com/egoist/mygo)/LICENSE" build/docs/assets/licenses/mygo.txt
	cp pkg/theme/sources/LICENSE.shadcn build/docs/assets/licenses/shadcn.txt
	cp pkg/theme/sources/LICENSE.tailwind build/docs/assets/licenses/tailwind.txt
	cp internal/indicator/LICENSE.lucide build/docs/assets/licenses/lucide.txt
	cp licenses/*.txt build/docs/assets/licenses/
	go run ./docs
	npm --prefix docs run build

docs-serve: docs
	go run ./docs -serve 127.0.0.1:4173
