#!/bin/sh
set -eu
root=$(CDPATH='' cd "$(dirname "$0")/../.." && pwd)
out="$root/internal/audio/testdata"
mkdir -p "$out"
for ext in mp3 flac m4a wav; do
    ffmpeg -y -hide_banner -loglevel error -f lavfi -i sine=frequency=440:duration=1 \
        -metadata title="Original title" -metadata artist="Original artist" \
        -metadata album="Original album" -metadata comment="untouched" \
        "$out/original.$ext"
done
