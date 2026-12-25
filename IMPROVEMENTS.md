# Possible improvements

The goal is to build pattern recognition through deliberate reasoning. Memorizing answers does not help much, because a small change in the position can change the decision.

## To build, in order

1. **Notes on the phone.** 430 of the 953 positions in "Blunders or Comments" have no comment (December 2026). Start with a text box saved on the device and a "Share notes" button. Writing the notes back to the `.db` comes later, see "Phone notes" in [SPEC.md](SPEC.md).
2. **Flagged positions back into blunderDB.** A command on the computer reads the exported progress file and builds a "Flagged on phone" collection.
   - Question ids are a hash of the position, so the command recomputes the hashes from the `.db` to find each position. The prefix of an id says which friend's file it belongs to.
   - It writes to the `.db`: back it up first, with blunderDB closed.
   - The phone notes could travel in the same file.
3. **Filters that combine**, on the collection screen. Example: checker plays, not done, costing at least 0.200.
   - Type: All, Double, Take, Checker (exists today).
   - Result: any, not done, incorrect. The filters apply to the map, which becomes a visible to-do list.
   - Size of the blunder: any, or above a cost. 141 of the 953 cost at least 0.200.
4. **Copy the position ID (XGID)**, to find a flagged position in blunderDB. To check first: how its search accepts one.
5. **Prettier progress.** The share done and correct is a line of small grey text under each collection and type. Something visual would read faster, for example a thin bar per row: correct, incorrect, not done.

## Where to do what

| On the computer, in blunderDB | On the phone, in the app |
|---|---|
| Import matches and analyse them | Answer positions, a few every day |
| Choose positions: collections, `./make-blunders.sh` | Flag the ones you cannot explain |
| Classify by theme, search for similar positions | Read comments after answering |
| Write and edit comments | Write short notes (once built) |
| Dig into a flagged position: other moves, variations | Browse `reference` to compare with known doubles |

Flags and "Done" ticks stay on the phone. Until item 2 is built, open "Flagged" on the phone while working in blunderDB.

## How to study

**Every day, on the phone:** about 10 positions.
- Before looking at the choices, name your plan, the main threat and your candidate moves. Four options make it easier than a real game.
- For a cube decision, estimate your win and gammon chances first, then check them against the table.
- Flag a position when you cannot explain the answer, even if you got it right.

**Every week, on the computer:** go through "Flagged".
- Write one sentence per position in blunderDB: "X because Y, would change if Z". The last part is what transfers to other positions.
- Unflag it once you can explain it.
- Run `./publish.sh` to get the new comments on the phone.

**After a month or more:** redo old blunders, to check that the reasoning has changed.

## Later, or maybe never

- **Merging progress** from two devices. An import replaces what is there.
- **Spaced repetition** (blunderDB uses the FSRS algorithm) and **sending results to blunderDB's Anki decks**: they train recall of exact positions.
- **Accuracy over time**: the app shows the share of correct latest answers. A history would mostly measure memory once positions repeat.
- **Themes and game phases**: classify in blunderDB. A theme can reach the app as a collection.
- **Stats view**: the map and the percentages cover most of it. The number worth adding is the average equity lost per type, which separates small misses from real blunders.
- **Resulting board**: preview the position after a move instead of arrows.
- **Board colours** and **landscape layout**.
- **Private site**: Cloudflare Pages behind a login instead of a public repo.
- **Password-protected `.dbx` files** as export input.
