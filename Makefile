.PHONY: generate build test clean run-example

generate:
	go generate ./...

build: generate
	go build -o gos ./cmd/gos

test: generate
	go test -v ./...

run-example: build
	./gos run examples/hello.gos

clean:
	rm -rf gos out examples/out examples/*.go
