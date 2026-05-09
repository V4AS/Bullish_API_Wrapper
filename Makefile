.PHONY: build run clean linux

build:
	go build -o bullish-api ./cmd/bullish-api

run: build
	./bullish-api

linux:
	GOOS=linux GOARCH=amd64 go build -o bullish-api ./cmd/bullish-api

clean:
	rm -f bullish-api bullish-api.exe
