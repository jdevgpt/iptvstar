#!/bin/sh
# Copia la app y compila el puente para Windows, Mac y Linux
set -e
cd "$(dirname "$0")"
mkdir -p web
cp ../index.html ../manifest.webmanifest ../icon.svg ../icon-192.png ../icon-512.png web/
GOOS=windows GOARCH=amd64 go build -trimpath -ldflags "-s -w" -o IPTVStar-Puente.exe .
