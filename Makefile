.PHONY: test test-go test-rust test-py test-js build build-windows build-all cross demo providers adapters live-demo docker docker-demo

test: test-go test-rust test-py test-js

test-go:
	go test ./...

test-rust:
	cd crates/pomra-crypto && cargo test

test-py:
	cd sdk/python && (test -x .venv/bin/python || python3 -m venv .venv) && \
	  .venv/bin/pip install -q -e ".[dev]" && .venv/bin/python -m pytest -q
	cd packs/iran && (test -x .venv/bin/python || python3 -m venv .venv) && \
	  .venv/bin/pip install -q pytest && .venv/bin/python -m pytest -q

test-js:
	node --check sdk/js/index.js

build:
	mkdir -p bin
	go build -o bin/pomra ./cmd/pomra

build-windows:
	mkdir -p bin
	GOOS=windows GOARCH=amd64 go build -o bin/pomra-windows-amd64.exe ./cmd/pomra

cross:
	CROSS=1 bash scripts/build.sh

build-all: cross

providers: build
	./bin/pomra providers

adapters: build
	./bin/pomra adapters

demo: build
	./bin/pomra demo || true

# Terminal A: make mock-sut
# Terminal B: make live-demo
mock-sut:
	go run ./examples/mock-sut -addr 127.0.0.1:17913 -secret test-secret

live-demo: build
	./bin/pomra scan --scenario duplicate_initial \
	  --webhook-url http://127.0.0.1:17913/pomra/webhook \
	  --witness-url http://127.0.0.1:17913/pomra/state \
	  --secret test-secret \
	  --allow-private --allow-weak-secret

# Realistic sim (free port, docker, cross, live HTTP) — do not rely on unit tests alone
sim:
	bash scripts/simulate_real.sh

# OpenAPI + mock-sut REST contract (curl; newman optional)
rest-test:
	bash scripts/rest_contract_test.sh

docker:
	docker build -t pomra:local .

docker-demo:
	docker compose run --rm pomra

k8s:
	kubectl apply -k deploy/kubernetes/

k8s-demo:
	kubectl -n pomra delete job pomra-demo --ignore-not-found
	kubectl apply -f deploy/kubernetes/namespace.yaml
	kubectl apply -f deploy/kubernetes/job-demo.yaml
	kubectl -n pomra wait --for=condition=complete job/pomra-demo --timeout=120s || true
	kubectl -n pomra logs job/pomra-demo
