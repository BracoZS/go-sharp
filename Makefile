.PHONY: generate build test clean run-example

generate:
	go generate ./internal/...

build: generate
	go build -o gos ./cmd/gos

test: generate
	go test -v ./cmd/... ./internal/...

run-example: build
	./gos run examples/hello.gos

clean:
	rm -rf gos out examples/out examples/*.go
