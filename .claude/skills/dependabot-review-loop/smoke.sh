#!/usr/bin/env bash
# Tests the cyall checkout in the current folder. Run it in a container with
# no network, never on the host: it runs the dependencies' code. SKILL.md has
# the command.
#
# Writes the docs site to $SITE, to compare with main's.
set -euo pipefail

export GOPROXY=off GOFLAGS=-mod=readonly GOTOOLCHAIN=local
# Made up, and only good for the stand-in server.
export SMOKE_KEY=cyall_Ab12Cd34Ef56Gh78_123456789ABCDEFGHJKLMNPQRSTUVWXYZabcdefghij

go vet ./...
go test ./...
for target in darwin/amd64 darwin/arm64 linux/amd64 linux/arm64 windows/amd64 windows/arm64; do
  GOOS="${target%/*}" GOARCH="${target#*/}" CGO_ENABLED=0 go build -o /dev/null ./cmd/cyall
done
echo "PASS: vet, tests and every release target"

(cd docs && go vet ./... && go test ./... && go run . -out "$SITE")
echo "PASS: docs tests and build"

work="$(mktemp -d)"
cyall="$work/cyall"
CGO_ENABLED=0 go build -o "$cyall" ./cmd/cyall
# It imports internal/fakeserver, so it only builds from inside the module.
mkdir cmd/smokeserver
cp "$(dirname "$0")/smokeserver.go" cmd/smokeserver/
go build -o "$work/server" ./cmd/smokeserver
"$work/server" > "$work/url" &
trap 'kill %1' EXIT
for _ in $(seq 50); do [ -s "$work/url" ] && break; sleep 0.1; done

export CYALL_CONFIG_DIR="$work/config"
CYALL_HOST="$(cat "$work/url")"
export CYALL_HOST CYALL_PROJECT=smoke CYALL_KEY="$SMOKE_KEY"

expect() { # expect <exit code> <text in the output> <command...>
  local want="$1" text="$2" code=0 out
  shift 2
  out="$("$@" 2>&1)" || code=$?
  if [ "$code" -ne "$want" ] || [[ "$out" != *"$text"* ]]; then
    printf 'FAIL: %s\nexit %s, wanted %s with "%s":\n%s\n' "${*/#$work\//}" "$code" "$want" "$text" "$out" >&2
    exit 1
  fi
  echo "PASS: ${*/#$work\//} (exit $code)"
}

expect 0 "Usage:" "$cyall" help put
expect 0 "complete" "$cyall" completion bash
expect 0 "" "$cyall" put notes/a --value hello
expect 0 "hello" "$cyall" get notes/a
expect 0 '"notes/a"' "$cyall" list --json
expect 0 "smoke" "$cyall" status
expect 3 "" "$cyall" get notes/missing
expect 2 "unknown flag" "$cyall" get --nope
CYALL_KEY="${SMOKE_KEY/Ab12/Zz12}" expect 4 "" "$cyall" get notes/a
# No credential store here: it has to refuse, and never save the key elsewhere.
expect 1 "couldn't save the key" bash -c 'printf %s "$SMOKE_KEY" | '"$cyall"' login --key-stdin'
if grep -rqsF "$SMOKE_KEY" "$CYALL_CONFIG_DIR"; then
  echo "FAIL: login wrote the key to disk" >&2
  exit 1
fi
echo "PASS: no key on disk"
