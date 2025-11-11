package main

import (
	"github.com/salomovs95/tic-tac-go/board"
	"github.com/salomovs95/tic-tac-go/game"
)

func main() {
	newGame := game.NewGame(board.NewBoard())
	newGame.StartGame()
}
