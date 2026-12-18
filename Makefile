.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1452-bin .
test:
	go vet ./...
	go test ./... -count=1
demo: 
	./bin/ara1452 demo
grafico: 
	./bin/ara1452 grafico assets/grafico.svg
serve: 
	./bin/ara1452 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1452 grafico /tmp/ara1452-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1452-grafico-check.svg
	./bin/ara1452 demo > /dev/null
	./bin/ara1452 rings exemplo/anel.json > /dev/null
clean:
	rm -rf target __pycache__ node_modules bin/.ara1452-bin
	find . -name __pycache__ -type d -prune -exec rm -rf {} + 2>/dev/null || true
