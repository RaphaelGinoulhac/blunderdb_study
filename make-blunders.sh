#!/bin/bash
# Creates or refreshes the "Blunders or Comments" collection inside a blunderDB file. Keeps a backup.
# Usage: ./make-blunders.sh <file.db>
set -euo pipefail

if [ $# -ne 1 ] || [ ! -f "$1" ]; then
    echo 'Usage: ./make-blunders.sh <file.db>' >&2
    exit 1
fi
if lsof "$1" >/dev/null 2>&1; then
    echo "$1 is open. Close blunderDB first." >&2
    exit 1
fi

sqlite3 "$1" ".backup '$1.bak'"
sqlite3 -bail "$1" <"$(dirname "$0")/blunders.sql"
echo "Backup of the previous file: $1.bak"
