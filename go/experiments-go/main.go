package main

import (
	"fmt"

	"github.com/corentings/chess/v2"
)

func main() {
	var game *chess.Game = chess.NewGame()
	var pos *chess.Position = game.Position()
	var board *chess.Board = pos.Board()

	//les types
	fmt.Printf("Types -> game: %T | pos: %T | board: %T\n", game, pos, board)
	fmt.Println("Trait :", pos.Turn())
	fmt.Println("FEN initial :", pos.String())
	fmt.Println(board.Draw())

	//les cases
	var sqA1 chess.Square = chess.A1
	var sqH1 chess.Square = chess.H1
	var sqB8 chess.Square = chess.B8
	var sqG8 chess.Square = chess.G8
	var sqE4 chess.Square = chess.E4

	fmt.Printf("Case %s -> %v\n", sqA1.String(), board.Piece(sqA1))
	fmt.Printf("Case %s -> %v\n", sqH1.String(), board.Piece(sqH1))
	fmt.Printf("Case %s -> %v\n", sqB8.String(), board.Piece(sqB8))
	fmt.Printf("Case %s -> %v\n", sqG8.String(), board.Piece(sqG8))
	fmt.Printf("Case %s -> %v\n", sqE4.String(), board.Piece(sqE4))

	//nombre coups legaux dans la position initiale
	var moves []chess.Move = game.ValidMoves()
	fmt.Printf("\nNombre coups légaux en début de partie : %d\n", len(moves))

	for i := 0; i < len(moves); i++ {
		var m chess.Move = moves[i]
		fmt.Printf("[%d] String(): %-6s\n", i, m.String())
	}

	//test partie rapide
	fmt.Printf("\nTest d'une petite ouverture rapide :\n")

	//copie du board, game reste intact et sim evolue avec les coups
	var sim *chess.Game = game.Clone()

	//defense Petroff (variante prise avec les cavaliers tres sympa)
	var sequence []string = []string{"e2e4", "e7e5", "g1f3", "g8f6", "f3e5", "d7d6", "e5f3", "f6e4"}

	var i int = 0
	for i < len(sequence) {
		var uci string = sequence[i]

		//liste des coups legaux dans la position actuelle
		var validMoves []chess.Move = sim.ValidMoves()

		var j int = 0
		for j < len(validMoves) {
			//on parcourt tous les coups legaux de la liste
			var m chess.Move = validMoves[j]

			//si c'est le coup que l'on veut jouer (dans sequence)
			if m.String() == uci {
				//on joue le coup avec sim.Move()
				var err error = sim.Move(&m, nil)

				//on verifie qu'il n'y a pas eu de probleme
				if err != nil {
					fmt.Println("Erreur coup", uci, ":", err)
					return
				}

				//on annonce le coup joue et le joueur suivant
				fmt.Printf("\nAprès %s (trait suivant: %v) :\n", uci, sim.Position().Turn())

				//on dessine le board dans l'etat actuel
				fmt.Println(sim.Position().Board().Draw())

				//pas besoin de tester les autres validMoves parce que uci a ete joue
				break
			}
			j++
		}
		i++
	}
}
