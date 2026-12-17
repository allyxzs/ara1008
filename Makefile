.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara1008-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara1008 demo

grafico:
	./bin/ara1008 grafico assets/grafico.svg

serve:
	./bin/ara1008 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara1008 grafico /tmp/ara1008-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1008-grafico-check.svg
	./bin/ara1008 demo > /dev/null
	./bin/ara1008 assess exemplo/fragmentos.json > /dev/null
	./bin/ara1008 --version

clean:
	rm -f bin/.ara1008-bin
