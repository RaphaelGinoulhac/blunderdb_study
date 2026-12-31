# Possible improvements

The goal is to build pattern recognition through deliberate reasoning. Memorizing answers does not help much, because a small change in the position can change the decision.

## Practical TODO

- [ ] Add Louis' collection.
- [ ] Build the export back into blunderDB (item 1 below).
- [ ] Curate a new collection from the flagged positions I reviewed, then split the work with Louis to write explanations on that set.
- [ ] Update collections from newer blunderDB files without losing data in the app (flags, answers, notes). Write the procedure down.

## To build, in order

1. **Flags and notes back into blunderDB.** A command on the computer reads the exported progress file, adds the notes as comments and builds a "Flagged on phone" collection. See "Next" in [SPEC.md](SPEC.md) for the notes.
   - Question ids are a hash of the position, so the command recomputes the hashes from the `.db` to find each position. The prefix of an id says which friend's file it belongs to.
   - It writes to the `.db`: back it up first, with blunderDB closed.
   - 430 of the 953 positions in "Blunders or Comments" have no comment (December 2026).
2. **Score map.** A coloured grid showing the best decision at every score, for the position on screen. Same idea as blunderDB's score map.
   - Computed on the computer during the export, with blunderDB's own engine. The phone only displays it, so it works offline.
   - 7-point match, all positions: doubles, takes and checker plays. Depth: this engine's 2-ply, which eXtreme Gammon calls 3-ply.
   - Shown after answering, under the equities. The position's own score is outlined when it is on the map (622 of the 1,455 positions). Otherwise the same map is shown without an outline, and the answer at the real score is the one from the saved analysis, as today.
   - The quiz file stores only the best answer at each score.
   - Results are kept on the computer by question id, so that only new positions are computed. The first run takes about 12 minutes (estimate from a few positions).
   - Take questions must be turned back to the doubler's side before computing. Not tested yet.

## To scope together

- **See all positions with the same answer** (not a quiz). Pick one answer, for example "Take", and scroll through the boards of all those positions, to build intuition. Same for passes, doubles and no doubles.
- **Themes.** Sort positions by theme: prime vs prime, blitz, bear off, pure race, etc. Needed for checker play, and the same split could apply to cube decisions.
  - Retry an algorithm that finds the theme from the position itself.
  - Starting point: the approximately 17 themes I identified before.
- **Double, then take or pass, in two steps.** Judging the take from the doubler's side is hard. The doubler usually asks "is it a double?" and "is it a pass, or too good?".
  - OpenGammon does it this way: once you have decided double or no double, the board turns around and you judge the take from the opponent's side.
- **Filter by match score**, to review specific scores.
  - The quiz has 145 different scores, most with only a few positions (7-away 7-away has 333), so decide between exact scores and groups of scores.

## Where to do what

| On the computer, in blunderDB | On the phone, in the app |
|---|---|
| Import matches and analyse them | Answer positions, a few every day |
| Choose positions: collections, `./make-blunders.sh` | Flag the ones you cannot explain |
| Classify by theme, search for similar positions | Read comments after answering |
| Write and edit comments | Write short notes |
| Dig into a flagged position: other moves, variations, the score map | Browse `reference` to compare with known doubles |

Flags, notes and "Done" ticks stay on the phone. Until item 1 is built, open "Flagged" on the phone while working in blunderDB.

## How to study

**Every day, on the phone:** about 10 positions.
- Before looking at the choices, name your plan, the main threat and your candidate moves. Four options make it easier than a real game.
- For a cube decision, estimate your win and gammon chances first, then check them against the table.
- Flag a position when you cannot explain the answer, even if you got it right.

**Every week, on the computer:** go through "Flagged".
- Write one sentence per position in blunderDB: "X because Y, would change if Z". The last part is what transfers to other positions.
- When the score may matter, open blunderDB's score map (command `sm`): it shows the best decision for that position at every score of a match. Note at which scores the answer changes.
- Unflag it once you can explain it.
- Run `./publish.sh` to get the new comments on the phone.

**After a month or more:** redo old blunders, to check that the reasoning has changed.

## Later, or maybe never

- **Filters that combine** (result, blunder size) on the collection screen. The groups on the first screen and the type split are enough for now.
- **Merging progress** from two devices. An import replaces what is there.
- **Spaced repetition** (blunderDB uses the FSRS algorithm) and **sending results to blunderDB's Anki decks**: they train recall of exact positions.
- **Accuracy over time**: the app shows the share of correct latest answers. A history would mostly measure memory once positions repeat.
- **Stats view**: the map and the percentages cover most of it. The number worth adding is the average equity lost per type, which separates small misses from real blunders.
- **Resulting board**: preview the position after a move instead of arrows.
- **Board colours** and **landscape layout**.
- **Private site**: Cloudflare Pages behind a login instead of a public repo.
- **Password-protected `.dbx` files** as export input.
