#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/../.."

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
export PATH="$tmp:$PATH" LOG="$tmp/calls" GH_TOKEN=test-token
export GITHUB_REPOSITORY=vertillo/willem GITHUB_ACTOR=tester
export RELEASE_VERSION=0.1.0 RELEASE_SHA=7fcfcd39017cf700b89a5808bd8b81bdc9cd02f9
export DIGEST=sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa

cat > "$tmp/gh" <<'MOCK'
#!/usr/bin/env bash
printf 'gh %s\n' "$*" >> "$LOG"
case "$*" in
    'api repos/vertillo/willem/releases/tags/0.1.0')
        if [[ $SCENARIO == complete ]]; then
            jq -n --arg body "$RELEASE_SHA ghcr.io/vertillo/willem@$DIGEST" '{body:$body}'
        else
            echo 'gh: Not Found (HTTP 404)' >&2
            echo '{"message":"Not Found","status":"404"}'
            exit 1
        fi
        ;;
    'release create 0.1.0 '*) ;;
    *) exit 97 ;;
esac
MOCK

cat > "$tmp/curl" <<'MOCK'
#!/usr/bin/env bash
printf 'curl\n' >> "$LOG"
if [[ ${VISIBILITY:-private} == public ]]; then
    printf '200'
else
    printf '403'
fi
MOCK

cat > "$tmp/docker" <<'MOCK'
#!/usr/bin/env bash
printf 'docker %s\n' "$*" >> "$LOG"
case "$1" in
    login) cat >/dev/null ;;
    buildx)
        if [[ $SCENARIO == api_error ]]; then
            echo 'ERROR: registry unavailable (503)' >&2
            exit 1
        fi
        if [[ $SCENARIO == first && ! -e "$LOG.pushed" ]]; then
            echo 'ERROR: failed to fetch token: unexpected status from GET request to https://ghcr.io/token?scope=repository:vertillo/willem:pull&service=ghcr.io: 403 Forbidden' >&2
            exit 1
        fi
        if [[ $SCENARIO == new_version && ! -e "$LOG.pushed" ]]; then
            echo 'ERROR: ghcr.io/vertillo/willem:0.1.0: not found' >&2
            exit 1
        fi
        printf '%s\n' "$DIGEST"
        ;;
    load|tag|pull) ;;
    push)
        [[ ${PUSH_FAIL:-0} == 0 ]] || exit 1
        touch "$LOG.pushed"
        printf '0.1.0: digest: %s size: 123\n' "$DIGEST"
        ;;
    image) printf 'linux/arm64 %s https://github.com/vertillo/willem\n' "${IMAGE_SHA:-$RELEASE_SHA}" ;;
    *) exit 98 ;;
esac
MOCK
chmod +x "$tmp/gh" "$tmp/docker" "$tmp/curl"

run() {
    : > "$LOG"
    SCENARIO=$1 bash tests/release/publish.sh "$tmp/willem.tar"
}
run first
grep -q '^docker push ghcr.io/vertillo/willem:0.1.0$' "$LOG"
grep -q '^gh release create 0.1.0 ' "$LOG"
grep -Fq "ghcr.io/vertillo/willem@$DIGEST" "$LOG"

run retry
grep -q '^docker pull ghcr.io/vertillo/willem@sha256:' "$LOG"
grep -q '^gh release create 0.1.0 ' "$LOG"
! grep -q '^docker push ' "$LOG" || exit 1

run complete
! grep -Eq '^docker push |^gh release create ' "$LOG" || exit 1

for version in v0.1.0 0.1.0-rc.1 00.1.0; do
    if RELEASE_VERSION=$version run retry; then exit 1; fi
    test ! -s "$LOG"
done
if IMAGE_SHA=other-commit run retry; then exit 1; fi
! grep -Eq '^docker push |^gh release create ' "$LOG" || exit 1
if VISIBILITY=public run retry; then exit 1; fi
! grep -Eq '^docker push |^gh release create ' "$LOG" || exit 1

if run api_error; then exit 1; fi
! grep -Eq '^docker push |^gh release create ' "$LOG" || exit 1
rm "$LOG.pushed"
if PUSH_FAIL=1 run first; then exit 1; fi
! grep -q '^gh release create ' "$LOG" || exit 1

run new_version
grep -q '^docker push ghcr.io/vertillo/willem:0.1.0$' "$LOG"

printf '%s\n' 'Publication, retry, invalid tags, revision, privacy and error checks passed.'
