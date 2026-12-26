#!/bin/sh
printf '%s\n' "$* NONINTERACTIVE=$NONINTERACTIVE" >> "$REPLAY_DIR/brew_calls"
while [ -f "$REPLAY_DIR/brew_hold" ]; do sleep 0.05; done
if [ -f "$REPLAY_DIR/brew_fails" ]; then
  cat "$REPLAY_DIR/brew_fails" >&2
  exit 1
fi
cat "$REPLAY_DIR/brew_install.log"
[ -f "$REPLAY_DIR/brew_installs_nothing" ] || : > "$REPLAY_DIR/ghidra_installed"
