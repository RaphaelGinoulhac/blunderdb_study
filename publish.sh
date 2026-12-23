#!/bin/bash
# Exports the quiz collections of the main database and publishes them to the website.
set -euo pipefail

cd "$(dirname "$0")"
(cd exporter && go run . --db "../2026_08_29(1).db" --out ../docs/quiz.json \
    --collection "Cube Collection" --collection "Checker Collection" --collection "Blunders or Comments")

if [ -z "$(git status --porcelain docs/quiz.json)" ]; then
    echo "Nothing new to publish."
    exit 0
fi

read -r -p "Publish to $(git remote get-url origin)? The positions, collection names and your comments will be public. [y/N] " reply
if [ "$reply" != "y" ]; then
    echo "Not published. The new quiz is in docs/quiz.json."
    exit 0
fi
git add docs/quiz.json
git commit -m "Update quiz" -- docs/quiz.json
git push
