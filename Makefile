.PHONY: build run dump clean test

build:
	./build.sh

run: build
	./bin/devtree

dump: build
	./bin/devtree -dump

json: build
	./bin/devtree -json > devtree-snapshot.json

test:
	go test ./...

clean:
	rm -f bin/devtree
