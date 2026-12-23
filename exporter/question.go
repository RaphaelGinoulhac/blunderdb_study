package main

import (
	"errors"
	"math"
	"slices"
	"strings"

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
	Kind     string          `json:"kind"` // "checker", "double" or "take"
	Choices  []choice        `json:"choices"`
}

type choice struct {
	Label   string  `json:"label"`
	Cost    float64 `json:"cost"` // equity lost against the best choice, never negative
	Correct bool    `json:"correct"`
	Played  bool    `json:"played"`
}

func newQuestion(pos domain.Position, a *domain.PositionAnalysis) (*question, error) {
	if pos.DecisionType == domain.CheckerAction {
		choices, err := checkerChoices(&pos, a)
		return &question{pos, "checker", choices}, err
	}
	if a.DoublingCubeAnalysis == nil {
		return nil, errNoAnalysis
	}
	if domain.IsResponsePosition(&pos) {
		return &question{pos, "take", takeChoices(a)}, nil
	}
	return &question{pos, "double", doubleChoices(a)}, nil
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
		all[i] = choice{Label: m.Move, Cost: cost, Correct: cost < closeCost}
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
		{"No double", holdCost, holdCost < closeCost && !tooGood, held && !tooGood},
		{"Double, take", takeCost, takeCost < closeCost, doubledTaken},
		{"Double, pass", passCost, passCost < closeCost, doubledPassed},
		{"Too good to double", holdCost, holdCost < closeCost && tooGood, held && tooGood},
	}
}

// takeChoices scores the response to a double. The equities are the doubler's.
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
		{"Take", takeCost, takeCost < closeCost, took},
		{"Pass", passCost, passCost < closeCost, passed},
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
