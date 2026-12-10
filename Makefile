.PHONY: build test run

build:
	go build -o blue-bus .

test:
	go test ./...

run:
	go run . --port 7331 --db blue-bus.db
