#!/usr/bin/env sh
set -eu

# Resolve this script's directory so it works from the repository root or from
# api/rest/analytics itself. oapi-codegen's output path in oapi-codegen.yaml is
# relative to this directory.
script_dir=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)

cd "$script_dir"
exec go tool oapi-codegen -config oapi-codegen.yaml openapi.yaml