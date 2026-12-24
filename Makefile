.PHONY: build test clean

build:
	mkdir -p bin
	go build -trimpath -o bin/my-go-gin-app .

test:
	go test -coverprofile=coverage.out ./...

clean:
	rm -rf bin coverage.out
