VERSION ?= 0.0.1
BIN     := pass-server
LDFLAGS := -w -s

.PHONY: build clean pkg test

build:
	CGO_ENABLED=0 GOOS=linux   GOARCH=amd64 go build -ldflags="$(LDFLAGS)" -o bin/linux-amd64/$(BIN) .
	CGO_ENABLED=0 GOOS=darwin  GOARCH=amd64 go build -ldflags="$(LDFLAGS)" -o bin/macos-amd64/$(BIN) .
	CGO_ENABLED=0 GOOS=darwin  GOARCH=arm64 go build -ldflags="$(LDFLAGS)" -o bin/macos-arm64/$(BIN) .
	CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -ldflags="$(LDFLAGS)" -o bin/windows-amd64/$(BIN).exe .

test:
	go vet ./...
	go test -race ./...

clean:
	rm -rf bin dist

pkg: build
	@mkdir -p dist
	zip -j dist/linux-amd64-$(VERSION).zip   bin/linux-amd64/$(BIN)
	zip -j dist/macos-amd64-$(VERSION).zip   bin/macos-amd64/$(BIN)
	zip -j dist/macos-arm64-$(VERSION).zip   bin/macos-arm64/$(BIN)
	zip -j dist/windows-amd64-$(VERSION).zip bin/windows-amd64/$(BIN).exe
