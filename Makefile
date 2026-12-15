.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara632-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara632 demo

grafico:
	./bin/ara632 grafico assets/grafico.svg

serve:
	./bin/ara632 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara632 grafico /tmp/ara632-grafico-check.svg
	diff assets/grafico.svg /tmp/ara632-grafico-check.svg
	./bin/ara632 demo > /dev/null
	./bin/ara632 remessas exemplo/pedidos-exemplo.json > /dev/null
	./bin/ara632 remessas exemplo/pedidos-exemplo.csv > /dev/null
	./bin/ara632 etiquetas exemplo/pedidos-exemplo.json > /dev/null

clean:
	rm -f bin/.ara632-bin
