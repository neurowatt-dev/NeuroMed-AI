#!/bin/sh
if [ ! -f "$1" ] || [ "$2" != "--check" ]; then
  echo "unexpected call: $*" >&2
  exit 2
fi
[ -f "$REPLAY_DIR/ghidra_installed" ] && exit 0
cat "$REPLAY_DIR/check_no_ghidra.log" >&2
exit 1
