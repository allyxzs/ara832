.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara832-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara832 demo

grafico:
	./bin/ara832 grafico assets/grafico.svg

serve:
	./bin/ara832 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara832 grafico /tmp/ara832-grafico-check.svg
	diff assets/grafico.svg /tmp/ara832-grafico-check.svg
	./bin/ara832 demo > /dev/null
	./bin/ara832 capa exemplo/album-demo.json --saida /tmp/ara832-capa.svg --contracapa /tmp/ara832-contracapa.svg

clean:
	rm -f bin/.ara832-bin
