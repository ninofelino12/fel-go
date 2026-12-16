#!/usr/bin/env sh
set -eu

cd "$(dirname "$0")"

mkdir -p dist
go build -trimpath -o dist/contoh-salam .
echo "Hasil build: example/dist/contoh-salam"
