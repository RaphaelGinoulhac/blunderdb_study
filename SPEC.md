# Backgammon blunder quiz

## Problem
My blunders live in blunderDB on my computer. I want to review them on my phone.

## Solution
A quiz website added to the iPhone home screen. A command on the computer turns blunderDB collections into a quiz file and publishes it. The phone picks it up the next time the app opens.

Why a website: it is free and never expires. A native app installed with a free Apple account stops opening after 7 days, and the paid account costs about $99 a year.

## Glossary
- **Collection**: a hand-picked set of positions in blunderDB. It is the only way to choose what goes in the quiz.
- **Checker question**: which move to play with the given dice.
- **Double question**: the player on roll may double.
- **Take question**: the opponent has doubled, take or pass.
- **Cost**: equity lost by a choice compared with the best one, always 0 or more.
- **Close**: a cost under 0.020.

## Behaviour

### Start
- One button per collection with its position count, plus "All" when there are several.

### Question
- blunderDB's board with its own colours, and the score and pip counts as text above and below it (unreadable inside the drawing at phone size). The player to decide is at the bottom.
- First tap selects a choice (a checker move is previewed with arrows). Second tap on it confirms.

### Choices
| Question | Choices |
|---|---|
| Checker | Top 3 moves + the costliest move actually played, shuffled. The 4th best fills the slot when the played move is already in the top 3 or has no analysis. Fewer than 4 when fewer moves were analysed. |
| Double | No double / Double, take / Double, pass / Too good to double |
| Take | Take / Pass |

### Verdict
- A choice is correct when its cost is under 0.020.
- "No double" and "Too good" are the same action, so they cost the same. Only the one that fits can be correct: "Too good" when not doubling is worth more than a pass, "No double" otherwise.
- The cost of a double/take or double/pass answer adds the doubler's error and the responder's error.
- After answering: correct or wrong, the cost of every choice, and a mark on what was played. Tapping a choice shows its arrows.

### Session
- Random order. A missed position returns at the end until answered correctly.
- The final score counts first attempts only. Nothing is saved.

## Export
- Works on a temporary copy. The `.db` is never modified.
- Skips positions with no analysis or fewer than 2 choices, and lists them.
- The quiz file holds positions, moves and collection names. No player names.
- "Played" is whatever blunderDB recorded, including moves by the opponent. Put only your own decisions in collections.

## Decisions
1. **The export runs on the computer, using blunderDB's own Go code.** The analyses are in a versioned binary format with its own compression dictionary. Decoding it on the phone would mean maintaining a second decoder.
2. **All scoring happens in the export.** The app only displays costs and verdicts, so the rules live and are tested in one place.
3. **The board code is copied unchanged from blunderDB** (MIT) into `web/src/board/blunderdb/`. To update it, copy the files again.
4. **The built site is committed in `docs/`**, which GitHub Pages serves directly. Updating the quiz needs no web build.

## Acceptance criteria
- [ ] Exporting a named collection produces a quiz file and leaves the `.db` byte-identical.
- [ ] The three question types show the choices above, and the verdict follows the rules.
- [ ] A missed position comes back before the session ends.
- [ ] The app reopens and works with no network after one visit.
- [ ] It fits an iPhone screen in portrait without horizontal scrolling.

## Out of scope
See [IMPROVEMENTS.md](IMPROVEMENTS.md).
