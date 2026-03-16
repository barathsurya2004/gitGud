BINARY_NAME=gg

build:
	go build -o bin/$(BINARY_NAME) ./cmd/gg 

test:
	go test -v ./pkg/...

clean:
	rm -rf bin/
	rm -rf .gg/

run-init: build
	./bin/$(BINARY_NAME) init

