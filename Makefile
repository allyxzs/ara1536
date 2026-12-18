.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1536-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1536 demo
grafico:
	./bin/ara1536 grafico assets/grafico.svg
serve:
	./bin/ara1536 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1536 grafico /tmp/ara1536-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1536-grafico-check.svg
	./bin/ara1536 demo > /dev/null
	./bin/ara1536 analyze exemplo/input.json > /dev/null
clean:
	rm -f bin/.ara1536-bin
