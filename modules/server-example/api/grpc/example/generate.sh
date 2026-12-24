#!/usr/bin/env sh
set -eu

# Resolve this script's directory so it works from the repository root or from
# api/grpc/example itself. Generated files land next to the .proto because the
# plugins run with paths=source_relative.
script_dir=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)

cd "$script_dir"

if ! command -v protoc >/dev/null 2>&1; then
  echo "protoc not found in PATH; install the Protobuf compiler first" >&2
  echo "  windows: winget install Google.Protobuf" >&2
  echo "  macos:   brew install protobuf" >&2
  exit 1
fi

# Plugin versions are pinned as tools in modules/server-example/go.mod, so take
# their binaries from there instead of relying on whatever sits in PATH.
protoc \
  --plugin=protoc-gen-go="$(go tool -n protoc-gen-go)" \
  --plugin=protoc-gen-go-grpc="$(go tool -n protoc-gen-go-grpc)" \
  -I "$script_dir" \
  --go_out=. --go_opt=paths=source_relative \
  --go-grpc_out=. --go-grpc_opt=paths=source_relative \
  example.proto