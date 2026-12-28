#!/bin/sh
set -eu
cd "$(dirname "$0")/src"
go mod download
go test ./...
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o ../bin/drawio-native .
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o ../bin/drawio-native.exe .
