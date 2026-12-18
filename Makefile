.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara2096-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara2096 demo
grafico:
	./bin/ara2096 grafico assets/grafico.svg
serve:
	./bin/ara2096 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara2096 grafico /tmp/ara2096-grafico-check.svg
	diff assets/grafico.svg /tmp/ara2096-grafico-check.svg
	./bin/ara2096 demo > /dev/null
	./bin/ara2096 explain exemplo/cenarios.json > /dev/null
clean:
	rm -f bin/.ara2096-bin
