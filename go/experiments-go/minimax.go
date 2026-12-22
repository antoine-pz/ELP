package main

import (
	"github.com/corentings/chess/v2"
)

// valeurs des pieces selon Shannon
const pawnValue int = 100
const knightValue int = 300
const bishopValue int = 300
const rookValue int = 500
const queenValue int = 900
const kingValue int = 20000

func evaluateBoard(game *chess.Game) int {
	var pos *chess.Position = game.Position()
	var board *chess.Board = pos.Board()

	var score int = 0

	//on parcourt les 64 cases de l'echiquier pour ne rater aucune piece
	var i int = 0
	for i < 64 {
		var square chess.Square = chess.Square(i)
		var piece chess.Piece = board.Piece(square)

		if piece != chess.NoPiece {
			var val int = 0
			if piece.Type() == chess.Pawn {
				val = pawnValue
			} else if piece.Type() == chess.Knight {
				val = knightValue
			} else if piece.Type() == chess.Bishop {
				val = bishopValue
			} else if piece.Type() == chess.Rook {
				val = rookValue
			} else if piece.Type() == chess.Queen {
				val = queenValue
			} else if piece.Type() == chess.King {
				val = kingValue
			}

			if piece.Color() == chess.White {
				score += val //max
			} else {
				score -= val //min
			}
		}
		i++
	}

	return score
}

func minMaxSeq(game *chess.Game, depth int) int {
	var pos *chess.Position = game.Position()

	if pos.Turn() == chess.White {
		return maxSeq(game, depth)
	} else {
		return minSeq(game, depth)
	}
}

func maxSeq(game *chess.Game, depth int) int {
	var best int = -1000000000 //-1 milliard

	if depth <= 0 || game.Outcome() != chess.NoOutcome {
		return evaluateBoard(game)
	}

	var moves []chess.Move = game.ValidMoves()

	var i int = 0
	for i < len(moves) {
		var m chess.Move = moves[i]
		var nextGame *chess.Game = game.Clone()

		var err error = nextGame.Move(&m, nil)
		if err == nil {
			//on redonne la main a l'autre trait a chaque demi-coup
			var val int = minSeq(nextGame, depth-1)

			//on cherche le max
			if val > best {
				best = val
			}
		}
		i++
	}

	return best
}

func minSeq(game *chess.Game, depth int) int {
	var best int = 1000000000 //+1 milliard

	if depth <= 0 || game.Outcome() != chess.NoOutcome {
		return evaluateBoard(game) //fonction a implementer (dependra des ponderations des pieces et des PST)
	}

	var moves []chess.Move = game.ValidMoves()

	var i int = 0
	for i < len(moves) {
		var m chess.Move = moves[i]
		var nextGame *chess.Game = game.Clone()

		var err error = nextGame.Move(&m, nil)
		if err == nil {
			//on redonne la main a l'autre trait a chaque demi-coup
			var val int = maxSeq(nextGame, depth-1)

			//on cherche le min
			if val < best {
				best = val
			}
		}
		i++
	}

	return best
}
