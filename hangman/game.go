package hangman

import (
	"fmt"
	"strings"
)

type Game struct {
	State 					string
	Letters					[]string
	LettersGuessed	[]string
	LettersUsed			[]string
	AttemptsLeft		int
}

func NewGame(word string, maxAttemots int) (*Game, error) {

	if len(word) <= 4 {
		return nil, fmt.Errorf("Word must be longer than 4 letters")
	}
	
	letters := strings.Split(strings.ToLower(word), "")
	found := make([]string, len(letters))


	for i := range len(letters) {
		found[i] = "_"
	}

	game := &Game{
		State: "playing",
		Letters: letters,
		LettersGuessed: found,
		LettersUsed: make([]string, 0),
		AttemptsLeft: maxAttemots,
	}

	return game, nil
}

func (g *Game) GuessLetter(letter string) {
	guess := strings.ToLower(letter)
	fmt.Println("Guessing letter:", guess)
	
	switch g.State {
	case "won", "lost":
		return
	}

	if letterInWord(guess, g.LettersUsed) {
		g.State = "alreadyGuessed"
	} else if letterInWord(guess, g.Letters) {
		g.State = "goodGuess"
		g.RevealLetter(guess)

		if hasWon(g.Letters, g.LettersGuessed) {
			g.State = "won"
		}
	} else {
		g.State = "badGuess"
		g.LostTurn(guess)

		if g.AttemptsLeft == 0 {
			g.State = "lost"
		}
	}

}

func (g *Game) RevealLetter(letter string) {
	g.LettersUsed = append(g.LettersUsed, letter)
	
	for i, l := range g.Letters {
		if l == letter {
			g.LettersGuessed[i] = letter
		}
	}
}

func letterInWord(letter string, letters []string) bool {
	for _, l := range letters {
		if l == letter {
			return true
		}
	}
	return false
}

func hasWon(lettersGuessed []string, letters []string) bool {
	for i := range letters {
		if lettersGuessed[i] != letters[i] {
			return false
		}
	}
	return true
}

func (g *Game) LostTurn(guess string) {
	g.AttemptsLeft -= 1
	g.LettersUsed = append(g.LettersUsed, guess)
}
