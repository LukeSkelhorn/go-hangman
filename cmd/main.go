package main

import (
	"fmt"
	"os"

	"github.com/LukeSkelhorn/go-hangman/hangman"
)

func main() {
	fmt.Println("Welcome to hangman")	

	err := hangman.LoadWords("words.txt")
	if err != nil {
		fmt.Println("Error loading words:", err)
		return
	}

	word := hangman.GetRandomWord()
	
	g, err := hangman.NewGame(word, 8)

	hangman.DisplayWelcomeMessage()

	letter := ""
	for {
		hangman.DrawTurn(g, letter)

		switch g.State {
		case "won", "lost":
			os.Exit(0)
		}

		l, err := hangman.GerUserInput()
		if err != nil {
			fmt.Println("Could not read from terminal: %v", err)
			os.Exit(1)
		}
		letter = l
		g.GuessLetter(letter)
	}
}
