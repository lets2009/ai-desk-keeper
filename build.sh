#!/bin/sh
# Build release binaries for every supported OS/arch into dist/.
set -eu
VERSION="${VERSION:-0.1.0-dev}"
mkdir -p dist
for t in linux/amd64 linux/arm64 darwin/amd64 darwin/arm64 windows/amd64 windows/arm64; do
  os="${t%/*}"; arch="${t#*/}"; ext=""
  [ "$os" = windows ] && ext=".exe"
  GOOS="$os" GOARCH="$arch" CGO_ENABLED=0 go build -trimpath \
    -ldflags "-s -w -X main.version=$VERSION" -o "dist/remotekeeper-$os-$arch$ext" ./cmd/remotekeeper
  echo "built dist/remotekeeper-$os-$arch$ext"
done
