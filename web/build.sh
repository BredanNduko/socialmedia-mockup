#!/bin/sh
# Builds the browser version into dist-demo/. Needs only Go.
set -e
cd "$(dirname "$0")/.."
rm -rf dist-demo && mkdir dist-demo
GOOS=js GOARCH=wasm go build -trimpath -ldflags="-s -w" -o dist-demo/app.wasm ./cmd/web
cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" dist-demo/
cp web/index.html web/demo.js web/sql* static/*.css static/*.js static/*.woff2 dist-demo/
echo "Built dist-demo/. Serve that folder, for example: python3 -m http.server -d dist-demo"
