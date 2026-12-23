#!/bin/bash
# Exports blunderDB collections and publishes them to the quiz website.
# Usage: ./publish.sh <file.db> <collection> [<collection>...]
set -euo pipefail

if [ $# -lt 2 ]; then
    echo 'Usage: ./publish.sh <file.db> <collection> [<collection>...]' >&2
    exit 1
fi

db=$(realpath "$1")
shift
flags=()
for name in "$@"; do flags+=(--collection "$name"); done

cd "$(dirname "$0")"
(cd exporter && go run . --db "$db" --out ../docs/quiz.json "${flags[@]}")

if [ -z "$(git status --porcelain docs/quiz.json)" ]; then
    echo "Nothing new to publish."
    exit 0
fi

read -r -p "Publish to $(git remote get-url origin)? The positions and collection names will be public. [y/N] " reply
if [ "$reply" != "y" ]; then
    echo "Not published. The new quiz is in docs/quiz.json."
    exit 0
fi
git add docs/quiz.json
git commit -m "Update quiz" -- docs/quiz.json
git push
