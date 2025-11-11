package game

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/salomovs95/tic-tac-go/board"
)

type Game struct {
	brd                  board.Board
	possibleWinPositions [][][]int
}

func NewGame(b board.Board) Game {
	game := Game{brd: b}
	game.possibleWinPositions = [][][]int{
		{{0, 0}, {0, 1}, {0, 2}},
		{{1, 0}, {1, 1}, {1, 2}},
		{{2, 0}, {2, 1}, {2, 2}},
		{{0, 0}, {1, 0}, {2, 0}},
		{{0, 1}, {1, 1}, {2, 1}},
		{{0, 2}, {1, 2}, {2, 2}},
		{{0, 0}, {1, 1}, {2, 2}},
		{{0, 2}, {1, 1}, {2, 0}},
	}
	return game
}

func (game *Game) StartGame() {
	reader := bufio.NewReader(os.Stdin)
	turn := "X"

	for {
		game.brd.DrawBoard(turn)

		if winner, err := game.checkForWinner(); err == nil {
			fmt.Println("Winner: ", winner)
			time.Sleep(time.Duration(1) * time.Second)
			break
		}

		position, _, err0 := reader.ReadLine()
		if err0 != nil {
			fmt.Println("invalid position")
			continue
		}

		positionArray := strings.Split(string(position), "")
		posX, err1 := strconv.Atoi(positionArray[0])
		posY, err2 := strconv.Atoi(positionArray[1])

		if err1 != nil || err2 != nil {
			fmt.Println("invalid position")
			game.brd.CleanBoard()
			continue
		}

		game.brd.UpdateBoard(turn, []int{posX, posY})

		if turn == "X" {
			turn = "O"
		} else {
			turn = "X"
		}

		game.brd.CleanBoard()
	}
}

func (game *Game) checkForWinner() (string, error) {
	brd := game.brd.GetBoard()
	for _, pwp := range game.possibleWinPositions {
		cel0 := brd[pwp[0][0]][pwp[0][1]]
		cel1 := brd[pwp[1][0]][pwp[1][1]]
		cel2 := brd[pwp[2][0]][pwp[2][1]]

		if cel0 == "-" || cel1 == "-" || cel2 == "-" {
			continue
		}

		if cel0 == cel1 && cel0 == cel2 {
			return cel0, nil
		}
	}

	return "", errors.New("no  winner found yet!")
}
