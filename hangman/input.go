package hangman

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

var reader = bufio.NewReader(os.Stdin)

func GerUserInput() (letter string, err error) {
	valid := false
	for !valid {
		fmt.Print("Enter a letter to guess? ")
		letter, err = reader.ReadString('\n')
		if err != nil {
			return letter, err
		}

		letter = strings.TrimSpace(letter)
		
		if len(letter) != 1 {
			fmt.Println("Please enter a single letter.")
			continue
		} else if letter < "a" || letter > "z" {
			fmt.Println("Please enter a valid letter (a-z).")
			continue
		}
		valid = true
	}
	return strings.ToUpper(letter), nil

}
