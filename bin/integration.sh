#!/usr/bin/env bash
# https://sharats.me/posts/shell-script-best-practices/

set -o errexit
set -o nounset
set -o pipefail
if [[ "${TRACE-0}" == "1" ]]; then
    set -o xtrace
fi

DIR=$(cd "$(dirname "$0")" && pwd)
ROOT=$(cd "$DIR/.." && pwd)
INTEGRATION_ROOT="$ROOT/tests/integration"

# shellcheck source=../tests/integration/lib/harness.sh
source "$INTEGRATION_ROOT/lib/harness.sh"

integration_main "$@"
