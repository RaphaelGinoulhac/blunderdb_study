# Backgammon blunder quiz

Review [blunderDB](https://github.com/kevung/blunderDB) positions on a phone, as a multiple-choice quiz. The design is in [SPEC.md](SPEC.md), ideas for later in [IMPROVEMENTS.md](IMPROVEMENTS.md).

## Update the quiz

```bash
./publish.sh ~/path/to/my.db "My blunders" "Cube decisions"
```

It exports those blunderDB collections, asks for confirmation, then pushes. The site updates a minute or two later, and the phone at its next launch. Your `.db` is never modified. Needs Go.

To list the collections in a file: `cd exporter && go run . --db ~/path/to/my.db`

## Open the quiz

https://raphaelginoulhac.github.io/blunderdb_study/

On the iPhone: Share > Add to Home Screen.

## First-time setup

1. Create an empty public repo on your personal GitHub account.
2. In this folder, with your own details:
   ```bash
   git init -b main
   git config user.name "<name>"
   git config user.email "<personal email>"
   git remote add origin <repo url>
   git add . && git commit -m "Backgammon blunder quiz" && git push -u origin main
   ```
3. On GitHub: Settings > Pages > Deploy from a branch > `main`, folder `/docs`.
4. On the iPhone, open `https://<account>.github.io/<repo>/` in Safari, then Share > Add to Home Screen. Open it once from the icon while online, so it also works offline.

## Change the app

```bash
cd web
npm install
npm test
npm run build     # writes to docs/
npm run preview   # serves docs/, also to a phone on the same wifi
```

Exporter tests: `cd exporter && go test ./...`

## Credits

The board drawing in `web/src/board/blunderdb/` is copied from blunderDB, and the exporter uses its Go packages. MIT License, Copyright (c) 2024-2026 Kévin Unger. The demo quiz comes from blunderDB's sample library.
