#!/bin/sh
work=
for arg in "$@"; do
  case "$arg" in */config.json) work=$(dirname "$arg") ;; esac
done
printf '%s\n' "$@" > "$REPLAY_DIR/args"
printf '%s' "$JAVA_HOME" > "$REPLAY_DIR/java_home"
cp "$work/config.json" "$REPLAY_DIR/config.json"
if [ -f "$REPLAY_DIR/result.json" ]; then
  cp "$REPLAY_DIR/result.json" "$work/result.json"
  exit 0
fi
cat "$REPLAY_DIR/failure.log"
exit 1
