.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1840-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1840 demo
grafico:
	./bin/ara1840 grafico assets/grafico.svg
serve:
	./bin/ara1840 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1840 grafico /tmp/ara1840-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1840-grafico-check.svg
	./bin/ara1840 demo > /dev/null
	./bin/ara1840 plan exemplo/stays.json > /dev/null
clean:
	rm -f bin/.ara1840-bin
