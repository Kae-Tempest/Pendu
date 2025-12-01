package main

import (
	"bufio"
	"fmt"
	"log"
	"math/rand"
	"os"
	"strings"
)

func main() {
	fmt.Println("Hello World !")

	s := bufio.NewScanner(os.Stdin)

	if err := s.Err(); err != nil {
		_, err := fmt.Fprintln(os.Stderr, "reading standard input:", err)
		if err != nil {
			return
		}
	}

	game(s)
}

func chooseWord() string {
	var wordList []string
	file, err := os.Open("input.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer func() {
		if err = file.Close(); err != nil {
			log.Fatal(err)
		}
	}()

	scanner := bufio.NewScanner(file)
	scanner.Split(bufio.ScanWords)
	for scanner.Scan() {
		wordList = append(wordList, scanner.Text())
	}
	i := rand.Intn(len(wordList))
	return wordList[i]
}

func updateDisplay(secretWord string, correctGuesses map[rune]bool) string {
	var display strings.Builder

	for _, letter := range secretWord {
		if correctGuesses[letter] {
			display.WriteRune(letter)
		} else {
			display.WriteRune('_')
		}
	}
	return display.String()
}

func game(s *bufio.Scanner) {
	word := chooseWord()
	correctGuesses := make(map[rune]bool)
	currentState := updateDisplay(word, correctGuesses)

	fmt.Println(currentState)

	for s.Scan() {
		guess := s.Text()

		if len(guess) == 0 {
			continue
		}

		if len(guess) > 1 && guess != word {
			fmt.Println("You can only put a letter or the correct word !")
		}

		if guess == word || currentState == word {
			fmt.Println("Congratulations !")
			os.Exit(0)
		}

		if strings.Contains(word, guess) {
			runeGuess := []rune(guess)[0]
			correctGuesses[runeGuess] = true
			currentState = updateDisplay(word, correctGuesses)
			fmt.Println(currentState)
		} else {
			fmt.Printf("%s is not in the word!\n", guess)
		}

		if currentState == word {
			fmt.Println("Congratulations !")
			os.Exit(0)
		}
	}
}
