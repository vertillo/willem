#!/usr/bin/env bash
set -euo pipefail

if [[ -t 0 ]]; then
    IFS= read -rs -p 'Password Willem: ' willem_password
    printf '\n' >&2
else
    IFS= read -r willem_password
fi

printf '%s\n' "$willem_password" | docker run --rm -i "${WILLEM_IMAGE:-willem:local}" hash-password
