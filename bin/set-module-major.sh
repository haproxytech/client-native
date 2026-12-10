#!/bin/sh
# Rewrites the major version of the client-native module path in every tracked
# file: client-native/vFROM becomes client-native/vTO.
# In go.mod only the module line is rewritten. Requirements carry a version and
# are left to the go command, so a repository that uses client-native runs
# "go get" for the new module and "go mod tidy" afterwards.
#
# Usage: set-module-major.sh TO [FROM]
#   TO    new major version, the HAProxy version without the dot (3.6 is 36)
#   FROM  major version to replace, by default the one in go.mod. Pass it after
#         a cherry-pick from a branch that is on another major, or in a
#         repository that uses client-native.
set -eu

usage() {
  echo "usage: $0 TO [FROM]" >&2
  exit 1
}

is_number() {
  case "$1" in
    '' | *[!0-9]*) return 1 ;;
  esac
}

TO="${1:-}"
is_number "$TO" || usage

cd "$(git rev-parse --show-toplevel)"

FROM="${2:-$(sed -n 's|^module .*client-native/v\([0-9][0-9]*\)$|\1|p' go.mod)}"
if ! is_number "$FROM"; then
  echo "cannot read the current major from go.mod, pass FROM" >&2
  exit 1
fi

if [ "$FROM" = "$TO" ]; then
  echo "already on v$TO"
  exit 0
fi

# the character after the number is part of the match, so v3 never matches v35
PATTERN="(client-native/v)${FROM}([^0-9]|\$)"

sed -E -i.bak "s#^(module .*client-native/v)${FROM}\$#\\1${TO}#" go.mod
rm -f go.mod.bak

git grep -lIE "$PATTERN" -- . ':!go.mod' ':!go.sum' | {
  COUNT=0
  while IFS= read -r FILE; do
    sed -E -i.bak "s#${PATTERN}#\\1${TO}\\2#g" "$FILE"
    rm -f "$FILE.bak"
    COUNT=$((COUNT + 1))
  done
  echo "v$FROM -> v$TO in $COUNT files"
}
