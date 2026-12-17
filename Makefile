.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1112-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1112 demo
grafico:
	./bin/ara1112 grafico assets/grafico.svg
serve:
	./bin/ara1112 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1112 grafico /tmp/ara1112-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1112-grafico-check.svg
	./bin/ara1112 demo > /dev/null
	./bin/ara1112 summarize exemplo/diario.json > /dev/null
clean:
	rm -f bin/.ara1112-bin
