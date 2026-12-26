#!/bin/sh
printf '%s\n' "$*" >> "$REPLAY_DIR/sudo_calls"
[ -f "$REPLAY_DIR/sudo_denied" ] && { echo "sudo: a password is required" >&2; exit 1; }
[ "$1" = "-n" ] || exit 2
shift
exec "$@"
