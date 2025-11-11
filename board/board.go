package board

import (
	"errors"
	"fmt"
	"time"
)

type Board struct {
	board [][]string
}

func (b *Board) GetBoard() [][]string {
	return b.board
}

func NewBoard() Board {
	board := Board{board: make([][]string, 3)}

	for i := range board.board {
		board.board[i] = make([]string, 3)
		for ix := range board.board[i] {
			board.board[i][ix] = "-"
		}
	}

	return board
}

func (b *Board) DrawBoard(turn string) {
	fmt.Println("---------Welcome to TicTacGo---------")

	for i, c := range b.board {
		if i == 0 {
			fmt.Println(c, "    turn: ", turn)
		} else {
			fmt.Println(c)
		}
	}
}

func (*Board) CleanBoard() {
	duration := time.Duration(1) * time.Second
	time.Sleep(duration)
	fmt.Print("\033[H\033[2J")
}

func (b *Board) UpdateBoard(turn string, position []int) error {
	if position[0] >= 3 || position[0] < 0 || position[1] >= 3 || position[1] < 0 {
		return errors.New("invalid position")
	}

	b.board[position[0]][position[1]] = turn
	return nil
}
