#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
export PATH="$(go env GOPATH)/bin:${PATH}"

protoc -I "${ROOT}/api/v1" \
  --go_out="${ROOT}" --go_opt=module=github.com/SmilingXinyi/desktop-agent \
  --go-grpc_out="${ROOT}" --go-grpc_opt=module=github.com/SmilingXinyi/desktop-agent \
  "${ROOT}/api/v1/agent.proto"

echo "generated api/v1/*.pb.go"
