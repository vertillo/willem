#!/bin/sh
set -eu
image=${WILLEM_IMAGE:-willem:local}
uid=$(docker run --rm --entrypoint id "$image" -u)
test "$uid" -gt 0
docker run --rm --entrypoint sh "$image" -ec '
    test -x /usr/local/bin/willem
    command -v fpcalc >/dev/null
    test -f /usr/share/licenses/willem/LICENSE
    test -f /usr/share/licenses/willem/go/github.com/PloyBox/go-lap/NOTICE
    test -f /usr/share/licenses/willem/web/svelte/LICENSE.md
    test -z "$(find / -name .env -o -name audio-samples 2>/dev/null)"
'
if docker history --no-trunc "$image" | grep -F 'willem-build-secret-sentinel'; then
    exit 1
fi
printf '%s\n' 'Image user, fingerprint tool, license and secret exclusions verified.'
