.PHONY: build test

# build compiles every package.
build:
	go build -v ./...

# test runs the unit tests.
test:
	go test -v ./...
