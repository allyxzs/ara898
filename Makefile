.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara898-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara898 demo

grafico:
	./bin/ara898 grafico assets/grafico.svg

serve:
	./bin/ara898 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara898 grafico /tmp/ara898-grafico-check.svg
	diff assets/grafico.svg /tmp/ara898-grafico-check.svg
	./bin/ara898 demo > /dev/null
	./bin/ara898 analisar exemplo/mostra-demo.json > /dev/null

clean:
	rm -f bin/.ara898-bin
