.PHONY: build server client test clean

build: server client

server:
	go build -o bin/server ./cmd/server

client:
	go build -o bin/client ./cmd/client

test:
	go test ./...

clean:
	rm -rf bin/
