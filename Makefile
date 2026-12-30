.PHONY: test test-go test-python test-java build
test: test-go test-python test-java
test-go:
	cd services/control-plane && go test ./...
test-python:
	cd services/diagnostics && python -m pytest -q
test-java:
	cd services/policy-service && mvn test
build:
	docker compose build
