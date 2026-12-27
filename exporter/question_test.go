package main

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/kevung/blunderdb/pkg/blunderdb/database"
	"github.com/kevung/blunderdb/pkg/blunderdb/domain"
)

func openingPosition(die1, die2 int) domain.Position {
	pos := domain.InitializePosition()
	pos.DecisionType = domain.CheckerAction
	pos.Dice = [2]int{die1, die2}
	return pos
}

// movesOf builds an analysis whose candidates each cost 0.050 more than the previous one.
func movesOf(notations ...string) *domain.PositionAnalysis {
	var moves []domain.CheckerMove
	for i, n := range notations {
		cost := 0.05 * float64(i)
		moves = append(moves, domain.CheckerMove{Index: i, Move: n, Equity: -cost, EquityError: &cost})
	}
	return &domain.PositionAnalysis{CheckerAnalysis: &domain.CheckerAnalysis{Moves: moves}}
}

func labels(choices []choice) []string {
	var out []string
	for _, c := range choices {
		out = append(out, c.Label)
	}
	return out
}

func assertLabels(t *testing.T, got []choice, want ...string) {
	t.Helper()
	l := labels(got)
	if len(l) != len(want) {
		t.Fatalf("choices = %v, want %v", l, want)
	}
	for i := range want {
		if l[i] != want[i] {
			t.Fatalf("choices = %v, want %v", l, want)
		}
	}
}

var opening31 = []string{"8/5 6/5", "24/23 13/10", "24/21 24/23", "13/10 6/5", "24/20", "13/9"}

func TestPlayedMoveTakesTheFourthSlot(t *testing.T) {
	a := movesOf(opening31...)
	a.PlayedMoves = []string{"13/9"}
	q, err := newQuestion(openingPosition(3, 1), a)
	if err != nil {
		t.Fatal(err)
	}
	assertLabels(t, q.Choices, "8/5 6/5", "24/23 13/10", "24/21 24/23", "13/9")
	if !q.Choices[3].Played || q.Choices[3].Correct {
		t.Errorf("blunder = %+v, want played and wrong", q.Choices[3])
	}
}

func TestPlayedMoveInTopThreeKeepsFourthBest(t *testing.T) {
	a := movesOf(opening31...)
	a.PlayedMoves = []string{"13/10 24/23"} // same move, written in the other order
	q, err := newQuestion(openingPosition(3, 1), a)
	if err != nil {
		t.Fatal(err)
	}
	assertLabels(t, q.Choices, "8/5 6/5", "24/23 13/10", "24/21 24/23", "13/10 6/5")
	if !q.Choices[1].Played {
		t.Error("the played move was not recognised")
	}
}

func TestSingleMoveIsSkipped(t *testing.T) {
	_, err := newQuestion(openingPosition(3, 1), movesOf("8/5 6/5"))
	if !errors.Is(err, errTooFewChoices) {
		t.Errorf("err = %v, want errTooFewChoices", err)
	}
}

func cubePosition(value, owner int) domain.Position {
	pos := domain.InitializePosition()
	pos.DecisionType = domain.CubeAction
	pos.Cube = domain.Cube{Value: value, Owner: owner}
	return pos
}

func cubeAnalysis(noDouble, take, pass float64, played string) *domain.PositionAnalysis {
	return &domain.PositionAnalysis{
		DoublingCubeAnalysis: &domain.DoublingCubeAnalysis{
			CubefulNoDoubleEquity: noDouble, CubefulDoubleTakeEquity: take, CubefulDoublePassEquity: pass,
		},
		PlayedCubeActions: []string{played},
	}
}

func TestDoubleQuestion(t *testing.T) {
	cases := []struct {
		name                 string
		noDouble, take, pass float64
		played               string
		wantCorrect          []bool
		wantCost             []float64
		wantPlayed           []bool
	}{
		{"no double", 0.4, 0.2, 1, "Double/Take",
			[]bool{true, false, false, false}, []float64{0, 0.2, 1, 0}, []bool{false, true, false, false}},
		{"double, take", 0.4, 0.5, 1, "No Double",
			[]bool{false, true, false, false}, []float64{0.1, 0, 0.5, 0.1}, []bool{true, false, false, false}},
		{"double, pass", 0.9, 1.3, 1, "Double, Pass",
			[]bool{false, false, true, false}, []float64{0.1, 0.3, 0, 0.1}, []bool{false, false, true, false}},
		{"too good", 1.2, 1.7, 1, "No Double",
			[]bool{false, false, false, true}, []float64{0, 0.9, 0.2, 0}, []bool{false, false, false, true}},
		{"close double", 0.49, 0.5, 1, "Double",
			[]bool{true, true, false, false}, []float64{0.01, 0, 0.5, 0.01}, []bool{false, true, true, false}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			q, err := newQuestion(cubePosition(0, domain.None), cubeAnalysis(tc.noDouble, tc.take, tc.pass, tc.played))
			if err != nil {
				t.Fatal(err)
			}
			for i, c := range q.Choices {
				if c.Correct != tc.wantCorrect[i] || c.Cost != tc.wantCost[i] || c.Played != tc.wantPlayed[i] {
					t.Errorf("%s: got %+v, want correct=%v cost=%v played=%v",
						c.Label, c, tc.wantCorrect[i], tc.wantCost[i], tc.wantPlayed[i])
				}
			}
		})
	}
}

func TestTakeQuestion(t *testing.T) {
	// The cube is turned and unowned: the opponent has just doubled.
	q, err := newQuestion(cubePosition(1, domain.None), cubeAnalysis(0.7, 1.1, 1, "Take"))
	if err != nil {
		t.Fatal(err)
	}
	assertLabels(t, q.Choices, "Take", "Pass")
	take, pass := q.Choices[0], q.Choices[1]
	if take.Correct || take.Cost != 0.1 || !take.Played {
		t.Errorf("take = %+v, want wrong, cost 0.1, played", take)
	}
	if !pass.Correct || pass.Cost != 0 {
		t.Errorf("pass = %+v, want correct", pass)
	}
	if take.Equity != -1.1 {
		t.Errorf("take equity = %v, want the doubled player's -1.1", take.Equity)
	}
	if q.EquityBefore == nil || *q.EquityBefore != -0.7 {
		t.Errorf("equity before the double = %v, want the doubled player's -0.7", q.EquityBefore)
	}
}

func TestTakeChancesAreSeenFromTheDoubledPlayer(t *testing.T) {
	a := cubeAnalysis(0.7, 1.1, 1, "Take")
	a.DoublingCubeAnalysis.PlayerWinChances = 75
	a.DoublingCubeAnalysis.OpponentWinChances = 25
	q, err := newQuestion(cubePosition(1, domain.None), a)
	if err != nil {
		t.Fatal(err)
	}
	if q.Chances.You[0] != 25 || q.Chances.Opponent[0] != 75 {
		t.Errorf("chances = %+v, want you 25, opponent 75", q.Chances)
	}
}

func TestExportLeavesTheSourceUntouched(t *testing.T) {
	dir := t.TempDir()
	src, out := filepath.Join(dir, "my library.db"), filepath.Join(dir, "quiz.json")
	createLibrary(t, src)
	before := checksum(t, src)

	if err := run(src, out, []string{"Blunders"}, nil); err != nil {
		t.Fatal(err)
	}
	if checksum(t, src) != before {
		t.Error("the source database changed")
	}
	quiz, err := os.ReadFile(out)
	if err != nil || !strings.Contains(string(quiz), `"comment":"a note\n\na later note"`) {
		t.Errorf("quiz = %s (%v), want the comment", quiz, err)
	}
	if err := run(src, out, []string{"Nope"}, nil); err == nil {
		t.Error("an unknown collection should be an error")
	}
}

func createLibrary(t *testing.T, path string) {
	t.Helper()
	db := database.NewDatabase()
	if err := db.SetupDatabase(path); err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	pos := openingPosition(3, 1)
	posID, err := db.SavePosition(&pos)
	if err != nil {
		t.Fatal(err)
	}
	if err := db.SaveAnalysis(posID, *movesOf(opening31...)); err != nil {
		t.Fatal(err)
	}
	collectionID, err := db.CreateCollection("Blunders", "")
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AddPositionToCollection(collectionID, posID); err != nil {
		t.Fatal(err)
	}
	for _, note := range []string{"a note", "a later note"} {
		if err := db.AddComment(posID, note); err != nil {
			t.Fatal(err)
		}
	}
}

func checksum(t *testing.T, path string) [32]byte {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return sha256.Sum256(data)
}

func TestDecider(t *testing.T) {
	if deciderFor([]int32{1, 1}) != "you" || deciderFor([]int32{-1}) != "opponent" || deciderFor(nil) != "you" {
		t.Error("deciderFor")
	}
}

func TestFriendDatabaseIsOneMoreCollection(t *testing.T) {
	dir := t.TempDir()
	mine, friend, out := filepath.Join(dir, "mine.db"), filepath.Join(dir, "Alex.db"), filepath.Join(dir, "quiz.json")
	createLibrary(t, mine)
	createLibrary(t, friend) // same position id as in mine

	if err := run(mine, out, []string{"Blunders"}, []string{friend}); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	var quiz quizFile
	if err := json.Unmarshal(data, &quiz); err != nil {
		t.Fatal(err)
	}
	if len(quiz.Questions) != 2 || len(quiz.Collections) != 2 || quiz.Collections[1].Name != "Alex" {
		t.Fatalf("quiz = %s", data)
	}
	if quiz.Collections[0].QuestionIDs[0] == quiz.Collections[1].QuestionIDs[0] {
		t.Error("the two databases share a question id")
	}
}

func TestOpponentOnRollIsMirroredToTheBottom(t *testing.T) {
	normal := openingPosition(3, 1)
	normal.Score = [2]int{3, 7}
	normal.Board.Points[24].Checkers = 1 // no longer symmetrical
	mirrored := normal.Mirror()

	q, err := newQuestion(mirrored, movesOf(opening31...))
	if err != nil {
		t.Fatal(err)
	}
	if q.Position != normal {
		t.Errorf("position = %+v, want %+v", q.Position, normal)
	}
}

func TestPositionKeyDependsOnContentOnly(t *testing.T) {
	pos := openingPosition(3, 1)
	rebuilt := pos
	rebuilt.ID, rebuilt.Flagged = 42, true
	if positionKey(pos) != positionKey(rebuilt) {
		t.Error("the key changed with the database id or the flag")
	}
	if positionKey(pos) == positionKey(openingPosition(6, 1)) {
		t.Error("two different rolls share a key")
	}
}

func TestNoDoubleAndTooGoodAreDifferentAnswers(t *testing.T) {
	cases := []struct {
		name                          string
		noDouble, take, pass          float64
		noDoubleReason, tooGoodReason bool // whether each is right for the wrong reason
	}{
		{"not good enough", 0.4, 0.2, 1, false, true},
		{"too good", 1.2, 1.7, 1, true, false},
		{"should double", 0.4, 0.5, 1, false, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			choices := doubleChoices(cubeAnalysis(tc.noDouble, tc.take, tc.pass, "No Double"))
			if choices[0].WrongReason != tc.noDoubleReason || choices[3].WrongReason != tc.tooGoodReason {
				t.Errorf("no double = %+v, too good = %+v", choices[0], choices[3])
			}
		})
	}
}
