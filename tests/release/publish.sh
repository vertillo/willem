#!/usr/bin/env bash
set -euo pipefail

version_pattern='^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$'
if [[ ! $RELEASE_VERSION =~ $version_pattern || ! $RELEASE_SHA =~ ^[0-9a-f]{40}$ ]]; then
    echo 'Invalid release version or commit SHA.' >&2
    exit 1
fi

image="ghcr.io/$GITHUB_REPOSITORY"
platform=linux/arm64
api_errors=$(mktemp)
trap 'rm -f "$api_errors"' EXIT

# An absent release is recoverable. Other API errors must stop publication.
get_if_present() {
    local response
    if response=$(gh api "$1" 2>"$api_errors"); then
        printf '%s' "$response"
    elif ! grep -qE '^gh: .+ \(HTTP 404\)$' "$api_errors"; then
        cat "$api_errors" >&2
        return 1
    fi
}

check_private() {
    local status
    status=$(curl -q --silent --show-error --max-time 20 --output /dev/null \
        --write-out '%{http_code}' --get --data-urlencode 'service=ghcr.io' \
        --data-urlencode "scope=repository:$GITHUB_REPOSITORY:pull" https://ghcr.io/token)
    case "$status" in
        401|403) ;;
        *) echo "Expected GHCR to deny anonymous pull access. HTTP $status." >&2; return 1 ;;
    esac
}

check_image() {
    local metadata
    metadata=$(docker image inspect --format '{{.Os}}/{{.Architecture}} {{index .Config.Labels "org.opencontainers.image.revision"}} {{index .Config.Labels "org.opencontainers.image.source"}}' "$1")
    [[ $metadata == "$platform $RELEASE_SHA https://github.com/$GITHUB_REPOSITORY" ]] || {
        echo 'The image does not match the release commit, repository and platform.' >&2
        return 1
    }
}

check_private
printf '%s' "$GH_TOKEN" | docker login ghcr.io --username "$GITHUB_ACTOR" --password-stdin
target="$image:$RELEASE_VERSION"
if lookup=$(docker buildx imagetools inspect "$target" --format '{{.Manifest.Digest}}' 2>&1); then
    digest=$lookup
    [[ $digest =~ ^sha256:[0-9a-f]{64}$ ]]
else
    # GHCR can deny a pull token before the package has been created.
    case "$lookup" in
        *"$target: not found"|*'https://ghcr.io/token?'*'403 Forbidden') digest='' ;;
        *) printf '%s\n' "$lookup" >&2; exit 1 ;;
    esac
fi
if [[ -z $digest ]]; then
    docker load --input "$1"
    check_image willem:local
    docker tag willem:local "$target"
    digest=$(docker push "$target" | awk '$2 == "digest:" { print $3 }')
fi
[[ $digest =~ ^sha256:[0-9a-f]{64}$ ]]
check_private
docker pull "$image@$digest"
check_image "$image@$digest"

reference="$image@$digest"
release=$(get_if_present "repos/$GITHUB_REPOSITORY/releases/tags/$RELEASE_VERSION")
if [[ -n $release ]]; then
    jq -e --arg sha "$RELEASE_SHA" --arg ref "$reference" '
      .body | contains($sha) and contains($ref)' <<<"$release" >/dev/null
else
    printf -v notes 'Commit: `%s`\n\nPlatform: `%s`\n\nDocker image: `%s`' \
        "$RELEASE_SHA" "$platform" "$reference"
    gh release create "$RELEASE_VERSION" --repo "$GITHUB_REPOSITORY" --verify-tag \
        --title "$RELEASE_VERSION" --notes "$notes" --generate-notes
fi
