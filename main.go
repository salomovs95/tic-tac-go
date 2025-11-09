package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

var possible_win_positions = [8][3][2]int{
	{{0, 0}, {0, 1}, {0, 2}},
	{{1, 0}, {1, 1}, {1, 2}},
	{{2, 0}, {2, 1}, {2, 2}},
	{{0, 0}, {1, 0}, {2, 0}},
	{{0, 1}, {1, 1}, {2, 1}},
	{{0, 2}, {1, 2}, {2, 2}},
	{{0, 0}, {1, 1}, {2, 2}},
	{{0, 2}, {1, 1}, {2, 0}},
}

func main() {
	fmt.Println("---------Welcome to TicTacGo---------")

	reader := bufio.NewReader(os.Stdin)

	turn := "X"
	board := make([][]string, 3)

	for x := range 3 {
		board[x] = make([]string, 3)

		for y := range 3 {
			board[x][y] = "-"
		}
	}

	for {
		draw_board(board, turn)
		winner, err := check_for_winner(board)

		if err == nil {
			fmt.Println("Winner: ", winner)
			time.Sleep(time.Duration(1) * time.Second)
			break
		}

		position, _, err := reader.ReadLine()

		if err != nil {
			fmt.Println(err.Error())
			clean_board()
			continue
		}

		posiVector := strings.Split(string(position), "")
		pX, err := parse_int(posiVector[0])

		if err != nil {
			fmt.Println("Invalid position")
			clean_board()
			continue
		}

		if pX >= 3 || pX < 0 {
			fmt.Println("Invalid position")
			clean_board()
			continue
		}

		pY, err := parse_int(posiVector[1])

		if err != nil {
			fmt.Println("Invalid position")
			clean_board()
			continue
		}

		if pY >= 3 || pY < 0 {
			fmt.Println("Invalid position")
			clean_board()
			continue
		}

		if board[pX][pY] != "-" {
			fmt.Print("Invalid movement")
			clean_board()
			continue
		}

		board[pX][pY] = turn

		if turn == "X" {
			turn = "O"
		} else {
			turn = "X"
		}

		clean_board()
	}
}

func parse_int(str string) (int, error) {
	return strconv.Atoi(str)
}

func draw_board(board [][]string, turn string) {
	for i, c := range board {
		if i == 0 {
			fmt.Println(c, "    turn: ", turn)
		} else {
			fmt.Println(c)
		}
	}
}

func clean_board() {
	duration := time.Duration(1) * time.Second
	time.Sleep(duration)
	fmt.Print("\033[H\033[2J")
}

func check_for_winner(board [][]string) (string, error) {
	for _, pwp := range possible_win_positions {
		cel0 := board[pwp[0][0]][pwp[0][1]]
		cel1 := board[pwp[1][0]][pwp[1][1]]
		cel2 := board[pwp[2][0]][pwp[2][1]]

		if cel0 == "-" || cel1 == "-" || cel2 == "-" {
			continue
		}

		if cel0 == cel1 && cel0 == cel2 {
			return cel0, nil
		}
	}

	return "", errors.New("no  winner found yet!")
}
