BIN  := bin/alcance1
PLAT := linux-amd64 linux-arm64 windows-amd64 darwin-arm64

.PHONY: all build test vet release clean

all: build test vet

build:
	go build -o $(BIN) .

test:
	go test ./...

vet:
	go vet ./...

# Cross-compile para releases
release:
	mkdir -p bin
	GOOS=linux   GOARCH=amd64 go build -o bin/alcance1-linux-amd64 .
	GOOS=linux   GOARCH=arm64 go build -o bin/alcance1-linux-arm64 .
	GOOS=windows GOARCH=amd64 go build -o bin/alcance1-windows-amd64.exe .
	GOOS=darwin  GOARCH=arm64 go build -o bin/alcance1-darwin-arm64 .
	cd bin && shasum -a 256 alcance1-* > SHA256SUMS

clean:
	rm -rf bin
