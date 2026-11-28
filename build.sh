#!/usr/bin/env sh
set -e
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -ldflags="-s -w -H windowsgui" -o sleephelper.exe main2.go
