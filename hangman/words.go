package hangman

import (
	"bufio"
	"math/rand"
	"os"
	"time"
)

var words = make([]string, 0,4)

func LoadWords(filename string) error {
	file, err := os.Open(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		words = append(words, scanner.Text())
	}
	
	if err := scanner.Err(); err != nil {
		return err
	}

	return nil
}

func GetRandomWord() string {
	rand.Seed(time.Now().Unix())
	index := rand.Intn(len(words))
	return words[index]
}


