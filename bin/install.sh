#!/usr/bin/env bash
# https://sharats.me/posts/shell-script-best-practices/

set -o errexit
set -o nounset
set -o pipefail
if [[ "${TRACE-0}" == "1" ]]; then
    set -o xtrace
fi

if [[ "${1-}" =~ ^-*h(elp)?$ ]]; then
    echo 'Usage: ./install.sh'
    exit
fi

DIR=$(dirname "$0")
pushd "$DIR/.." &>/dev/null

COMMIT=$(git rev-parse --short HEAD 2>/dev/null || echo "none")

go build -ldflags "-X github.com/shareup/fastmail/internal/version.Version=dev \
  -X github.com/shareup/fastmail/internal/version.Commit=$COMMIT \
  -X github.com/shareup/fastmail/internal/version.Date=$(date -u +%Y-%m-%dT%H:%M:%SZ)" .

cp fastmail /usr/local/bin/

echo "$(ls /usr/local/bin/fastmail)"

popd &>/dev/null
