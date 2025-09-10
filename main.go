package main

import "fmt"

func checkWin(spin [][]string, multipliers map[string]uint) []uint {
	lines := []uint{}

	for _, row := range spin {
		win := true
		checksymbol := row[0]
		for _, symbol := range row[1:] {
			if symbol != checksymbol {
				win = false
				break
			}
		}
		if win {
			lines = append(lines, multipliers[checksymbol])
		} else {
			lines = append(lines, 0)
		}

	}
	return lines
}
func main() {

	symbols := map[string]uint{
		"A": 4,
		"B": 7,
		"C": 10,
		"D": 20,
	}

	multipliers := map[string]uint{
		"A": 20,
		"B": 10,
		"C": 5,
		"D": 2,
	}

	symbolsArray := GenerateSymbolArray(symbols)
	//fmt.Println(symbolsArray)

	balance := uint(200)
	GetName()
	for balance > 0 {
		bet := GetBet(balance)
		if bet == 0 {
			break
		}
		balance -= bet
		spin := GetSpin(symbolsArray, 3, 3)
		PrintSpin(spin)
		winningSpin := checkWin(spin, multipliers)
		for i, win := range winningSpin {
			if win > 0 {
				won := bet * uint(win)
				balance += won
				fmt.Printf("You won $%d on line %d\n", won, i+1)
			}
		}

	}
	fmt.Printf("You're left with $%d\n", balance)

}
