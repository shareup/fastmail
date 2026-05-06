#!/usr/bin/env bash
# https://sharats.me/posts/shell-script-best-practices/

set -o errexit
set -o nounset
set -o pipefail
if [[ "${TRACE-0}" == "1" ]]; then
    set -o xtrace
fi

if [[ "${1-}" =~ ^-*h(elp)?$ ]]; then
    echo 'Usage: ./format.sh'
    exit
fi

DIR=$(dirname "$0")
pushd "$DIR/.." &>/dev/null

if ! command -v shfmt >/dev/null 2>&1; then
    echo "bin/format.sh: shfmt is required to format shell scripts" >&2
    exit 1
fi

if ! command -v mix >/dev/null 2>&1; then
    echo "bin/format.sh: mix is required to format tests/fakemail" >&2
    exit 1
fi

gofmt -w .
shfmt -w -i 4 -ci bin/*.sh tests/integration/*.sh tests/integration/lib/*.sh
(
    cd tests/fakemail
    mix format
)

popd &>/dev/null
