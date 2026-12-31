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
- One button per collection. Below a line, four groups across all collections: "All", "Flagged" (on this device), "Failed at least once" (a wrong answer on this device, even if a later one was correct) and "With Comment" (a blunderDB comment, or a note written on this device). The comments of the "reference" collection do not count, they are not informative.
- Then a type filter (All, Double, Take, Checker), a "Random position" button and the map.
- The map has one numbered cell per position: green when the latest answer was correct, red when it was not, dark grey when the result is unknown, plain when not done, with a small flag on flagged ones. A red border on a green cell means it was failed before. Tapping a cell opens the position. Numbers follow the collection order whatever the filter.
- Each collection and each filter shows how many positions are done, a bar of the results (green correct, red incorrect, dark grey unknown, empty not done) and the share answered correctly among those with a known result. Only the latest answer to a position counts.

### Daily streak
- The first screen shows "🚀 Streak: 12 days in a row (best 21)" in red.
- A day is active once a position is answered on it, right or wrong, in any collection. Revealing and flagging do not count. The day is the phone's local date.
- The current streak ends today, or yesterday while today is not done yet. Otherwise it is 0. The best streak is the longest run of active days.
- Active days are saved apart from the answers, because answering a position again overwrites its date. The count starts with this feature.

### Progress file
- "Export progress", on the first screen, saves the flags, the notes, the latest answers of the device (correct or not, and when) and the active days in one file. A phone opens the share sheet, a computer downloads it.
- "Import progress" replaces what is on the device with such a file, after a confirmation. Any other file is refused.
- The file is JSON: `version`, `exportedAt`, `flagged` (question ids), `answers` (question id to `correct` and `date`, null when unknown, and `failed`, true when wrong at least once), `notes` (question id to `text` and `date`) and `activeDays` (`YYYY-MM-DD`). A file without `activeDays` still imports and leaves the streak on the device as it is.

### Browse
- Next follows the map. Random picks a position not done yet, or any other once they all are. Prev returns to the position seen before.
- "Show answer" reveals without guessing.
- Back returns to the map, on the last position seen, with the same type filter.

### Question
- blunderDB's board with its own colours, and the score and pip counts as text above and below it (unreadable inside the drawing at phone size).
- The board takes the full page width. The cube sits on the bar: in the middle, or at its owner's edge.
- You always play the bottom side, the one deciding. An "Opponent's decision" pill marks positions that were the opponent's in the match, because it changes how the comment reads.
- "Flag" adds the position to "Flagged", or removes it. A "Done" pill appears once the position was answered: green "✓ Done" when the latest answer was correct, red "✗ Done" when it was not. Revealing the answer does not count. Both are saved on the device only.
- The dice are next to the prompt, not inside the board. The choices are in two columns, so a whole checker question fits on a phone screen without scrolling.
- First tap selects a choice (a checker move is previewed with arrows). Second tap on it confirms.
- Confirming a wrong choice that costs more than 0.200 shows a "You blundered" banner: red uppercase Cinzel (Trajan-style serif) text on a grey band, centred on the board, ignoring taps. It fades in, holds and fades out in 2 seconds. "Show answer" and "Wrong reason" do not trigger it.

### Notes
- Once the answer is shown, a text box under the blunderDB comment holds your own note. It is hidden before that, since it can give the answer away.
- It saves on the device as you type. Emptying it removes the note. The progress file carries the notes to the computer.

### Choices
| Question | Choices |
|---|---|
| Checker | Top 3 moves + the costliest move actually played, shuffled. The 4th best fills the slot when the played move is already in the top 3 or has no analysis. Fewer than 4 when fewer moves were analysed. |
| Double | No double / Double, take / Double, pass / Too good to double |
| Take | Take / Pass |

### Verdict
- A choice is correct when its cost is under 0.020.
- "No double" and "Too good" are different answers: "Too good" fits when not doubling is worth more than a pass, "No double" otherwise. When not doubling is right, the other one is wrong and marked "Wrong reason" instead of a cost, since the play itself loses nothing. When doubling is right, both are wrong and cost the same.
- The cost of a double/take or double/pass answer adds the doubler's error and the responder's error.
- After answering: correct or wrong, the cost of every choice, and a mark on what was played. Tapping a choice shows its arrows.
- Then the position's blunderDB comments, oldest first, the equity of each action (for a take question, also the equity before the double), and win, gammon and backgammon percentages for both players. For a checker play, the best play and its absolute equity come first, then the percentages of the tapped move. All numbers are the deciding player's, who sits at the bottom.

## Next: phone notes into blunderDB (scoped, not built)

- A command on the computer reads the progress file and adds each note to the `.db` as a new comment, below the existing one, which stays untouched. Running it twice adds nothing twice.
- The command backs up the `.db` first and needs blunderDB closed. It is the only thing that writes to the `.db`, and it may upgrade the file's schema.
- Notes become public at the next publish, like other comments.

## Export
- A question id is a hash of the position, prefixed by the friend's name, so flags survive a rebuilt `.db`. Renaming a friend's file loses the flags on it.
- The export mirrors a position when needed, so the player deciding is always player 0.
- Each file in `friends/` adds one collection named after it, holding the positions of all its collections. "All" includes them.
- Works on a temporary copy. The `.db` is never modified.
- Skips positions with no analysis or fewer than 2 choices, and lists them.
- The quiz file holds positions, moves, collection names and comments. The export adds no player names, but whatever a comment says is published.
- The stored analysis of a take/pass position is the doubler's, so the export swaps the percentages and negates the equities.
- "Played" is whatever blunderDB recorded, including moves by the opponent. Put only your own decisions in collections.

## Decisions
1. **The export runs on the computer, using blunderDB's own Go code.** The analyses are in a versioned binary format with its own compression dictionary. Decoding it on the phone would mean maintaining a second decoder.
2. **All scoring happens in the export.** The app only displays costs and verdicts, so the rules live and are tested in one place.
3. **The board code is copied unchanged from blunderDB** (MIT) into `web/src/board/blunderdb/`. To update it, copy the files again. Move arrows (`arrows.js`, thinner) and the cube (`cube.js`, on the bar) are our own, in `web/src/board/`.
4. **The built site is committed in `docs/`**, which GitHub Pages serves directly. Updating the quiz needs no web build.

## Acceptance criteria
- [ ] Exporting a named collection produces a quiz file and leaves the `.db` byte-identical.
- [ ] The three question types show the choices above, and the verdict follows the rules.
- [ ] The app reopens and works with no network after one visit.
- [ ] It fits an iPhone screen in portrait without horizontal scrolling.

## Out of scope
See [IMPROVEMENTS.md](IMPROVEMENTS.md).
