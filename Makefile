BINARY := go-forge

.PHONY: build run install clean

build:
	go build -o bin/$(BINARY) .

run:
	go run .

install:
	go install .

clean:
	rm -rf bin/
