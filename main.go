package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {

	sc := bufio.NewScanner(os.Stdin)

	selection := -1
	valid := false

	fmt.Print("Choose an input type (only type the integer):\n1. Typing\n2. File\nChoice: ")
	selection, valid = saveSelection(sc)

	for !valid {
		fmt.Print("Invalid, please try again: ")
		selection, valid = saveSelection(sc)
	}

}

func checkValid(selection int) bool {
	return selection >= 1 && selection <= 2
}

func saveSelection(sc *bufio.Scanner) (int, bool) {
	sc.Scan()

	var selection int
	var err error
	selection, err = strconv.Atoi(strings.TrimSpace(sc.Text()))
	if err != nil {
		return -1, false
	}

	return selection, checkValid(selection)
}
