VERSION := 0.1.0

.PHONY: build install clean test

build:
	go build -ldflags "-s -w" -o brox .

install:
	go install .

test:
	go test ./...

clean:
	rm -f brox
