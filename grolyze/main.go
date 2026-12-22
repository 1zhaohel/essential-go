package main

import "fmt"

func main() {
	const version string = "1.0.0" 
	var targetFile string = "guide.md"
	var isVerbose = false

	words := []string{"go", "is", "great", "go", "has", "great", "tooling", "go", "tooling", "is", "fast"}

	stopWords := []string{"the", "is", "a", "an", "and", "or", "of", "to", "in"}

	wordFrequency := make(map[string]int)

	for _, word := range words {
		isStop := false
		for _, stopWord := range stopWords {
			if word == stopWord {
				isStop = true
			}
		}
		if isStop {
			continue
		}
		wordFrequency[word]++

		// Categorize the word
		switch {
		case len(word) <= 3:
			fmt.Printf("  [short]  %s\n", word)
		case len(word) <= 6:
			fmt.Printf("  [medium] %s\n", word)
		default:
			fmt.Printf("  [long]   %s\n", word)
		}
	}

	fmt.Println("Word frequency (stop words excluded):")
	for word, count := range wordFrequency {
		fmt.Printf("  %s: %d\n", word, count)
	}


	fmt.Printf("Grolyze v%s\n", version)
	fmt.Printf("Target file: %s\n", targetFile)
	fmt.Printf("Verbose: %t\n", isVerbose)

	fmt.Printf("Words: %v\n", words)
	fmt.Printf("Stop words: %v\n", stopWords)
	fmt.Printf("Word frequency: %v\n", wordFrequency)
	fmt.Printf("Number of words: %d\n", len(words))
	fmt.Printf("Number of stop words: %d\n", len(stopWords))
	fmt.Printf("Number of unique words: %d\n", len(wordFrequency))
}