#!env bash
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

if [ ! -d "$SCRIPT_DIR/bin" ]; then
  mkdir -p "$SCRIPT_DIR/bin"
fi

go build -o "$SCRIPT_DIR/bin/jung"
STATUS=$?
if [ $STATUS -ne 0 ]; then
  echo "Build failed with status $STATUS"
  exit $STATUS
fi