package state

import (
	"strconv"

	"github.com/nsgo-dev/nsgo/core"
)

// 游戏记录持久化键。
const (
	KeyBest2048      = "gv.games.best2048"
	KeyBestSnake     = "gv.games.bestSnake"
	KeyBestBubbles   = "gv.games.bestBubbles"
	KeySudokuSolved  = "gv.games.sudokuSolved"
	KeyGomokuWins    = "gv.games.gomokuWins"
	KeyGomokuLosses  = "gv.games.gomokuLosses"
	KeyXiangqiWins   = "gv.games.xiangqiWins"
	KeyXiangqiLosses = "gv.games.xiangqiLosses"
	KeyCricketWins   = "gv.games.cricketWins"
	KeyBestAircraft  = "gv.games.bestAircraft"
	KeyBestFishing   = "gv.games.bestFishing"
)

// 游戏 id（与路由 / 持久化键对应）。
const (
	Game2048     = "game2048"
	GameGomoku   = "gomoku"
	GameSnake    = "snake"
	GameSudoku   = "sudoku"
	GameBubbles  = "bubbles"
	GameXiangqi  = "chess"
	GameCricket  = "cyber_cricket"
	GameAircraft = "aircraft_battle"
	GameFishing  = "fishing"
)

func loadInt(cx *core.Scope, key string) int {
	if v, ok := cx.Storage().GetItem(key); ok {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			return n
		}
	}
	return 0
}

// GameSignal 返回某项记录的信号（未知 id 返回 nil）。
func (s *State) GameSignal(game string) *core.Signal[int] {
	switch game {
	case Game2048:
		return s.Best2048
	case GameSnake:
		return s.BestSnake
	case GameBubbles:
		return s.BestBubbles
	case "sudoku_solved":
		return s.SudokuSolved
	case "gomoku_wins":
		return s.GomokuWins
	case "gomoku_losses":
		return s.GomokuLosses
	case "xiangqi_wins":
		return s.XiangqiWins
	case "xiangqi_losses":
		return s.XiangqiLosses
	case "cricket_wins":
		return s.CricketWins
	case GameAircraft:
		return s.BestAircraft
	case GameFishing:
		return s.BestFishing
	}
	return nil
}

func gameKey(game string) string {
	switch game {
	case Game2048:
		return KeyBest2048
	case GameSnake:
		return KeyBestSnake
	case GameBubbles:
		return KeyBestBubbles
	case "sudoku_solved":
		return KeySudokuSolved
	case "gomoku_wins":
		return KeyGomokuWins
	case "gomoku_losses":
		return KeyGomokuLosses
	case "xiangqi_wins":
		return KeyXiangqiWins
	case "xiangqi_losses":
		return KeyXiangqiLosses
	case "cricket_wins":
		return KeyCricketWins
	case GameAircraft:
		return KeyBestAircraft
	case GameFishing:
		return KeyBestFishing
	}
	return ""
}

// SubmitScore 仅在刷新最高分时写盘并更新信号，返回是否刷新纪录。
func (s *State) SubmitScore(game string, score int) bool {
	sig := s.GameSignal(game)
	key := gameKey(game)
	if sig == nil || key == "" || score <= sig.GetUntracked() {
		return false
	}
	_ = s.Cx.Storage().SetItem(key, strconv.Itoa(score))
	sig.Set(score)
	return true
}

// IncrementGame 把某项计数 +1（如数独通关数、五子棋胜/负场）。
func (s *State) IncrementGame(game string) {
	sig := s.GameSignal(game)
	key := gameKey(game)
	if sig == nil || key == "" {
		return
	}
	next := sig.GetUntracked() + 1
	_ = s.Cx.Storage().SetItem(key, strconv.Itoa(next))
	sig.Set(next)
}

// ResetGameRecords 清空全部游戏记录。
func (s *State) ResetGameRecords() {
	for _, g := range []string{Game2048, GameSnake, GameBubbles, "sudoku_solved", "gomoku_wins", "gomoku_losses",
		"xiangqi_wins", "xiangqi_losses", "cricket_wins", GameAircraft, GameFishing} {
		if sig := s.GameSignal(g); sig != nil {
			sig.Set(0)
		}
		if key := gameKey(g); key != "" {
			s.Cx.Storage().RemoveItem(key)
		}
	}
}
