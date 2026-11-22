#!/bin/sh
set -eu
cd "$(dirname "$0")/../.."
tmp=$(mktemp -d)
project="willem-smoke-$$"
cleanup() {
    docker compose -p "$project" down --remove-orphans >/dev/null 2>&1 || true
    rm -rf "$tmp"
}
trap cleanup EXIT HUP INT TERM
export WILLEM_IMAGE=${WILLEM_IMAGE:-willem:local}
export WILLEM_PASSWORD_HASH
WILLEM_PASSWORD_HASH=$(printf '%s\n' 'willem smoke test password' | docker run --rm -i "$WILLEM_IMAGE" hash-password)
if [ "${WILLEM_TEST_LOCAL:-0}" = 1 ]; then
    export WILLEM_ORIGIN=
else
    export WILLEM_ORIGIN=https://willem.test
fi
export WILLEM_UID=$(id -u) WILLEM_GID=$(id -g)
export WILLEM_HOST_PORT
WILLEM_HOST_PORT=$(python3 -c 'import socket;s=socket.socket();s.bind(("127.0.0.1",0));print(s.getsockname()[1])')
export INBOX_DIR="$tmp/inbox" MUSIC_LIBRARY_DIR="$tmp/library" WILLEM_DATA_DIR="$tmp/state"
mkdir -p "$INBOX_DIR" "$MUSIC_LIBRARY_DIR" "$WILLEM_DATA_DIR"
printf 'interrupted upload' > "$INBOX_DIR/.willem-upload-1234567890abcdef1234567890abcdef.flac"
if [ "${WILLEM_TEST_MEASURE:-0}" = 1 ]; then
    python3 - <<'FIXTURES'
import array
import math
import os
import shutil
import wave
from pathlib import Path
root = Path(os.environ["MUSIC_LIBRARY_DIR"])
source = Path(os.environ["INBOX_DIR"]) / "original.flac"
for group in range(100):
    first = root / f"{group}-0.flac"
    shutil.copyfile(source, first)
    for track in range(1, 1000):
        os.link(first, root / f"{group}-{track}.flac")
with wave.open(str(Path(os.environ["WILLEM_DATA_DIR"]) / "fingerprint.wav"), "wb") as clip:
    clip.setparams((1, 2, 11025, 0, "NONE", "Uncompressed"))
    frames = array.array("h", (int(8000 * math.sin(i * 0.1 + 2 * math.sin(i * 0.0006))) for i in range(11025 * 12)))
    if os.sys.byteorder != "little":
        frames.byteswap()
    clip.writeframes(frames.tobytes())
FIXTURES
fi
docker compose -p "$project" config --quiet
docker compose -p "$project" up -d --no-build --wait
WILLEM_TEST_PROJECT="$project" python3 tests/release/smoke.py
