package main

import "fmt"

func main() {
	const version string = "1.0.0" 
	var targetFile string = "guide.md"
	var isVerbose = false

	fmt.Printf("Grolyze v%s\n", version)
	fmt.Printf("Target file: %s\n", targetFile)
	fmt.Printf("Verbose: %t\n", isVerbose)
}