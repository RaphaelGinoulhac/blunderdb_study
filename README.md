# Backgammon blunder quiz

Review [blunderDB](https://github.com/kevung/blunderDB) positions on a phone, as multiple-choice questions. The design is in [SPEC.md](SPEC.md), ideas for later in [IMPROVEMENTS.md](IMPROVEMENTS.md).

## Open the quiz

https://raphaelginoulhac.github.io/blunderdb_study/

On the iPhone: Share > Add to Home Screen.

## What is in the quiz

| Collection | Positions in the quiz | Comes from | How it is made |
|---|---|---|---|
| Cube Collection | 109 | `2026_08_29(1).db` | Picked by hand in blunderDB |
| Checker Collection | 34 | `2026_08_29(1).db` | Picked by hand in blunderDB |
| Blunders or Comments | 953 of 959 | `2026_08_29(1).db` | `./make-blunders.sh "2026_08_29(1).db"` |

"Blunders or Comments" holds your own decisions (player 1) that lost more than 0.080 equity, plus every position you commented or flagged, including comments and flags on an opponent's decision. Six positions are left out of the quiz because they have fewer than two choices.

The app also groups positions across the collections: "All", "Flagged" (on that device) and "With Comment" (a blunderDB comment or a note written on that device).

The `.db` files are not in git.

## Add a friend's positions

1. Save their file as `friends/<name>.db`. It appears as one collection called `<name>`.
2. It takes the positions of all their collections. If they have none, create one first: `./make-blunders.sh "friends/<name>.db"`.
3. Run `./publish.sh`.

This assumes your friend is player 1 in their file, which drives the "Opponent's decision" pill and the blunders rule. Their positions and comments become public, so ask them first.

## Update the quiz

```bash
./publish.sh
```

It re-exports the three collections, asks for confirmation, then pushes. The site updates a minute or two later, and the phone at its next launch. Needs Go. Your `.db` is never modified.

## Rebuild from scratch

1. **Blunders or Comments collection.** Close blunderDB, then:
   ```bash
   ./make-blunders.sh "2026_08_29(1).db"
   ```
   It keeps a backup as `2026_08_29(1).db.bak`, then creates the collection or refreshes it. The rule is in `blunders.sql`: `move.player = 1 AND decision_error_mp > 80`, or a comment not from XG, or the flag. Errors are in thousandths of equity.
2. **Separate blunders file**, with no matches or player names:
   ```bash
   cd exporter && go run . --db "../2026_08_29(1).db" --export-db ../blunders.db --collection "Blunders or Comments"
   ```
3. **Quiz file.** What `publish.sh` runs:
   ```bash
   cd exporter && go run . --db "../2026_08_29(1).db" --out ../docs/quiz.json \
       --collection "Cube Collection" --collection "Checker Collection" --collection "Blunders or Comments"
   ```
4. **App**, only after changing the code in `web/`:
   ```bash
   cd web && npm install && npm test && npm run build
   ```

## Change the app

```bash
cd web
npm run preview   # serves docs/, also to a phone on the same wifi
```

Exporter tests: `cd exporter && go test ./...`

## Credits

The board drawing in `web/src/board/blunderdb/` is copied from blunderDB, and the exporter uses its Go packages. MIT License, Copyright (c) 2024-2026 Kévin Unger.
