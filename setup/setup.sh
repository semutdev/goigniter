#!/bin/bash
# Kept for the old one-liner:
#   curl -sSL https://raw.githubusercontent.com/semutdev/goigniter/main/setup/setup.sh | bash -s -- --name=myapp
# It now runs the goigniter CLI, which works the same on Windows, macOS and
# Linux. Prefer using the CLI directly:
#   go install github.com/semutdev/goigniter/cmd/goigniter@latest
#   goigniter new myapp
set -e

if ! command -v go >/dev/null 2>&1; then
    echo "Error: Go is not installed. Get it from https://go.dev/dl/" >&2
    exit 1
fi

NAME=""
ARGS=()
for arg in "$@"; do
    case "$arg" in
        --name=*) NAME="${arg#*=}" ;;
        --features=*) ;; # no longer used
        *) ARGS+=("$arg") ;;
    esac
done

if [ -z "$NAME" ]; then
    # stdin is the script itself when piped from curl, so ask the terminal
    read -r -p "? Project name: " NAME < /dev/tty
fi

exec go run github.com/semutdev/goigniter/cmd/goigniter@latest new "$NAME" "${ARGS[@]}"
