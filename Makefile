.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara412-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara412 demo

grafico:
	./bin/ara412 grafico assets/grafico.svg

serve:
	./bin/ara412 serve

assets:
	python3 tools/make_gifs.py

check: test
	./bin/ara412 grafico /tmp/ara412-grafico-check.svg
	diff assets/grafico.svg /tmp/ara412-grafico-check.svg
	./bin/ara412 demo > /dev/null

clean:
	rm -f bin/.ara412-bin
