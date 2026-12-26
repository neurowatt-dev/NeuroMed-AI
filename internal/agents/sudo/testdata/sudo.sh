#!/bin/sh
ignore=0
interactive=1
for arg in "$@"; do
  case "$arg" in
    -k) ignore=1 ;;
    -n) interactive=0 ;;
  esac
done
[ -f "$FAKE_SUDO_DIR/nopasswd" ] && exit 0
[ "$ignore" = 0 ] && [ -f "$FAKE_SUDO_DIR/cached" ] && exit 0
[ "$interactive" = 0 ] && exit 1
while IFS= read -r line; do
  if [ "$line" = "right" ]; then
    [ "$ignore" = 0 ] && touch "$FAKE_SUDO_DIR/cached"
    exit 0
  fi
done
echo "sudo: 1 incorrect password attempt" >&2
exit 1
