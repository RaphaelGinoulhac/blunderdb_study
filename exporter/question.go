package main

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/kevung/blunderdb/pkg/blunderdb/database"
	"github.com/kevung/blunderdb/pkg/blunderdb/domain"
	"github.com/kevung/blunderdb/pkg/blunderdb/engine"
)

const (
	closeCost  = 0.020 // a choice costing less than this counts as correct
	maxChoices = 4
	topMoves   = 3
)

var (
	errNoAnalysis    = errors.New("no analysis")
	errTooFewChoices = errors.New("fewer than 2 choices")
)

type question struct {
	Position domain.Position `json:"position"`
	Kind     string          `json:"kind"`    // "checker", "double" or "take"
	Decider  string          `json:"decider"` // "you" or "opponent": whose decision this is
	Choices  []choice        `json:"choices"`
	Chances  *chances        `json:"chances,omitempty"` // cube questions; checker moves carry their own
	Comment  string          `json:"comment,omitempty"`
	// EquityBefore is the deciding player's equity had there been no double (take questions only).
	EquityBefore *float64 `json:"equityBefore,omitempty"`
}

type choice struct {
	Label   string  `json:"label"`
	Cost    float64 `json:"cost"` // equity lost against the best choice, never negative
	Correct bool    `json:"correct"`
	Played  bool    `json:"played"`
	// WrongReason: not doubling is right, but this answer misjudges whether you are too good.
	WrongReason bool     `json:"wrongReason,omitempty"`
	Equity      float64  `json:"equity"` // for the player deciding
	Chances     *chances `json:"chances,omitempty"`
}

// chances are win, gammon and backgammon percentages.
type chances struct {
	You      [3]float64 `json:"you"`
	Opponent [3]float64 `json:"opponent"`
}

// positionKey identifies a position by its content, so that what the phone saved about it
// survives a rebuilt database. blunderDB's own id does not.
func positionKey(pos domain.Position) string {
	pos = pos.NormalizeForStorage()
	content := fmt.Sprint(pos.Board, pos.Cube, pos.Dice, pos.Score, pos.DecisionType)
	return fmt.Sprintf("%x", sha256.Sum256([]byte(content)))[:12]
}

func newQuestion(pos domain.Position, a *domain.PositionAnalysis) (*question, error) {
	pos = pos.NormalizeForStorage() // the player deciding is always player 0, drawn at the bottom
	if pos.DecisionType == domain.CheckerAction {
		choices, err := checkerChoices(&pos, a)
		return &question{Position: pos, Kind: "checker", Choices: choices}, err
	}
	if a.DoublingCubeAnalysis == nil {
		return nil, errNoAnalysis
	}
	c := a.DoublingCubeAnalysis
	you := [3]float64{c.PlayerWinChances, c.PlayerGammonChances, c.PlayerBackgammonChances}
	opponent := [3]float64{c.OpponentWinChances, c.OpponentGammonChances, c.OpponentBackgammonChances}
	if domain.IsResponsePosition(&pos) {
		// The analysis is the doubler's, and here "you" are the one doubled.
		equityBefore := -c.CubefulNoDoubleEquity
		return &question{Position: pos, Kind: "take", Choices: takeChoices(a), Chances: &chances{opponent, you}, EquityBefore: &equityBefore}, nil
	}
	return &question{Position: pos, Kind: "double", Choices: doubleChoices(a), Chances: &chances{you, opponent}}, nil
}

// checkerChoices returns the top 3 moves plus the costliest played move outside them,
// or the 4th best move when there is none.
func checkerChoices(pos *domain.Position, a *domain.PositionAnalysis) ([]choice, error) {
	played := playedMoves(a)
	moves := engine.ReferenceCheckerMoves(a)
	if len(played) > 0 {
		moves = engine.ScoringCheckerMoves(a, pos, played[0])
	}
	if len(moves) == 0 {
		return nil, errNoAnalysis
	}
	if len(moves) < 2 {
		return nil, errTooFewChoices
	}

	all := make([]choice, len(moves))
	for i, m := range moves {
		cost := moveCost(moves[0], m)
		all[i] = choice{Label: m.Move, Cost: cost, Correct: cost < closeCost, Equity: m.Equity, Chances: &chances{
			You:      [3]float64{m.PlayerWinChance, m.PlayerGammonChance, m.PlayerBackgammonChance},
			Opponent: [3]float64{m.OpponentWinChance, m.OpponentGammonChance, m.OpponentBackgammonChance},
		}}
	}
	for _, notation := range played {
		// PlayedCandidate returns a pointer into moves, so its position gives the index.
		candidate := engine.PlayedCandidate(pos, moves, notation)
		for i := range moves {
			if &moves[i] == candidate {
				all[i].Played = true
			}
		}
	}
	if len(all) <= maxChoices {
		return all, nil
	}

	fourth := topMoves
	for i := topMoves; i < len(all); i++ {
		if all[i].Played && (!all[fourth].Played || all[i].Cost > all[fourth].Cost) {
			fourth = i
		}
	}
	return append(slices.Clone(all[:topMoves]), all[fourth]), nil
}

func moveCost(best, m domain.CheckerMove) float64 {
	if m.EquityError != nil {
		return math.Abs(*m.EquityError)
	}
	return max(0, round3(best.Equity-m.Equity))
}

// doubleChoices scores the four cube answers. An answer that doubles also names the
// response, so it costs the doubler's error plus the responder's.
func doubleChoices(a *domain.PositionAnalysis) []choice {
	c := a.DoublingCubeAnalysis
	noDouble, take, pass := c.CubefulNoDoubleEquity, c.CubefulDoubleTakeEquity, c.CubefulDoublePassEquity
	double := min(take, pass) // the opponent picks the response that is worst for the doubler
	best := max(noDouble, double)

	holdCost := round3(best - noDouble)
	takeCost := round3(best - double + take - double)
	passCost := round3(best - double + pass - double)
	tooGood := noDouble > pass
	holdIsRight := holdCost < closeCost

	held, doubledTaken, doubledPassed := false, false, false
	for _, action := range playedCubeActions(a) {
		switch engine.CanonicalCubeAction(action) {
		case "no double":
			held = true
		case "double": // the response may be missing: then both double answers are marked
			doubledTaken = doubledTaken || !strings.Contains(action, "Pass")
			doubledPassed = doubledPassed || !strings.Contains(action, "Take")
		}
	}
	return []choice{
		{Label: "No double", Cost: holdCost, Correct: holdIsRight && !tooGood, WrongReason: holdIsRight && tooGood, Played: held && !tooGood, Equity: noDouble},
		{Label: "Double, take", Cost: takeCost, Correct: takeCost < closeCost, Played: doubledTaken, Equity: take},
		{Label: "Double, pass", Cost: passCost, Correct: passCost < closeCost, Played: doubledPassed, Equity: pass},
		{Label: "Too good to double", Cost: holdCost, Correct: holdIsRight && tooGood, WrongReason: holdIsRight && !tooGood, Played: held && tooGood, Equity: noDouble},
	}
}

// takeChoices scores the response to a double. The stored equities are the doubler's.
func takeChoices(a *domain.PositionAnalysis) []choice {
	c := a.DoublingCubeAnalysis
	take, pass := c.CubefulDoubleTakeEquity, c.CubefulDoublePassEquity
	takeCost := round3(max(0, take-pass))
	passCost := round3(max(0, pass-take))

	took, passed := false, false
	for _, action := range playedCubeActions(a) {
		switch engine.CanonicalCubeAction(action) {
		case "take":
			took = true
		case "pass":
			passed = true
		}
	}
	return []choice{
		{Label: "Take", Cost: takeCost, Correct: takeCost < closeCost, Played: took, Equity: -take},
		{Label: "Pass", Cost: passCost, Correct: passCost < closeCost, Played: passed, Equity: -pass},
	}
}

func playedMoves(a *domain.PositionAnalysis) []string {
	if len(a.PlayedMoves) > 0 || a.PlayedMove == "" {
		return a.PlayedMoves
	}
	return []string{a.PlayedMove}
}

func playedCubeActions(a *domain.PositionAnalysis) []string {
	if len(a.PlayedCubeActions) > 0 || a.PlayedCubeAction == "" {
		return a.PlayedCubeActions
	}
	return []string{a.PlayedCubeAction}
}

func round3(x float64) float64 { return math.Round(x*1000) / 1000 }

// deciderFor says whose decision a position is, from the players of its moves (player 1 is you).
func deciderFor(players []int32) string {
	for _, p := range players {
		if p == 1 {
			return "you"
		}
	}
	if len(players) > 0 {
		return "opponent"
	}
	return "you"
}

// loadDeciders maps each position to the players of the moves recorded on it.
func loadDeciders(db *database.Database) (map[int64][]int32, error) {
	players := map[int64][]int32{}
	err := db.EachLibraryMove(func(_ *database.Match, _ int32, mv *database.Move) error {
		if mv.PositionID != 0 {
			players[mv.PositionID] = append(players[mv.PositionID], mv.Player)
		}
		return nil
	})
	return players, err
}
