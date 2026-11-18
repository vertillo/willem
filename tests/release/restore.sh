#!/bin/sh
set -eu
export WILLEM_TEST_RESTORE=1
exec sh "$(dirname "$0")/smoke.sh"
