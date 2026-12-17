#!/bin/sh
# Regenerate internal/pb from proto/meshtastic/*.proto.
# The generated files are committed, so protoc is only needed when updating
# the Meshtastic protobuf definitions.
set -eu
cd "$(dirname "$0")/.."

if ! command -v protoc >/dev/null 2>&1; then
  echo "protoc is required (e.g. apt install protobuf-compiler)" >&2
  exit 1
fi
if ! command -v protoc-gen-go >/dev/null 2>&1; then
  echo "installing protoc-gen-go..."
  go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
fi

mkdir -p internal/pb
# shellcheck disable=SC2046
PATH="$PATH:$(go env GOPATH)/bin" protoc -I proto --go_out=. --go_opt=module=meshthing \
  $(for f in proto/meshtastic/*.proto; do n=${f#proto/}; printf -- '--go_opt=M%s=meshthing/internal/pb ' "$n"; done) \
  proto/meshtastic/*.proto
echo "generated internal/pb"
