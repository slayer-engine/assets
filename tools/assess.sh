#!/bin/sh
# Runs slayer's assess on one file of this repository. The slayer binary
# is the one the SLAYER variable names; SLAYER_SETS names the sets/
# directory for sets that find others through it.
# usage: SLAYER=/path/to/slayer tools/assess.sh models/gadgets/jet-engines.yaml
set -e
if [ -z "$SLAYER" ]; then
	echo "assess.sh: set SLAYER to a slayer binary" >&2
	exit 2
fi
top=$(cd "$(dirname "$0")/.." && pwd)
SLAYER_SETS=${SLAYER_SETS:-$top/sets}
export SLAYER_SETS
exec "$SLAYER" assess "$1"
