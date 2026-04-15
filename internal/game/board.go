package game

import "fmt"

type Board [9]string

func NewBoard() Board {
	return Board{" ", " ", " ", " ", " ", " ", " ", " ", " "}
}

func GetFormattedBoard(b Board) string {
	template := `
 ┌─0─┬─1─┬─2─┐
 │ %s │ %s │ %s │
 ├─3─┼─4─┼─5─┤
 │ %s │ %s │ %s │
 ├─6─┼─7─┼─8─┤
 │ %s │ %s │ %s │
 └───┴───┴───┘
 `
	return fmt.Sprintf(template, b[0], b[1], b[2], b[3], b[4], b[5], b[6], b[7], b[8])
}

func (b *Board) putSymbol(symbol string, position int) error {
	if position < 0 || position > 8 {
		return fmt.Errorf("attempted to put symbol at an invalid index")
	} else if b[position] != " " {
		return fmt.Errorf("attempted to put symbol on occupied space")
	}
	b[position] = symbol
	return nil
}
