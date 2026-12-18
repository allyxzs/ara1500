.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1500-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1500 demo
grafico:
	./bin/ara1500 grafico assets/grafico.svg
serve:
	./bin/ara1500 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1500 grafico /tmp/ara1500-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1500-grafico-check.svg
	./bin/ara1500 demo > /dev/null
	./bin/ara1500 explain exemplo/caso.json > /dev/null
clean:
	rm -f bin/.ara1500-bin
