.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1468-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1468 demo
grafico:
	./bin/ara1468 grafico assets/grafico.svg
serve:
	./bin/ara1468 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1468 grafico /tmp/ara1468-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1468-grafico-check.svg
	./bin/ara1468 demo > /dev/null
	./bin/ara1468 plan exemplo/session.json > /dev/null
clean:
	rm -f bin/.ara1468-bin
