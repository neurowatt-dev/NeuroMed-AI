#!/bin/bash
echo "NONINTERACTIVE=$NONINTERACTIVE HOMEBREW_NO_SUDO=$HOMEBREW_NO_SUDO" >> "$REPLAY_DIR/installer_calls"
[ -f "$REPLAY_DIR/installer_installs_nothing" ] && exit 0
mkdir -p "$REPLAY_DIR/linuxbrew/bin"
cp "$REPLAY_DIR/brew.sh" "$REPLAY_DIR/linuxbrew/bin/brew"
chmod +x "$REPLAY_DIR/linuxbrew/bin/brew"
