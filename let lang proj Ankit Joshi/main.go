package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	reader := bufio.NewReader(os.Stdin)
	fmt.Print("Enter the input file name in the current directory: ")
	filename, err := reader.ReadString('\n')
	if err != nil && len(filename) == 0 {
		fmt.Fprintln(os.Stderr, "Error reading file name:", err)
		os.Exit(1)
	}
	filename = strings.TrimSpace(filename)
	if filename == "" {
		fmt.Fprintln(os.Stderr, "Error: file name cannot be empty")
		os.Exit(1)
	}

	source, err := os.ReadFile(filename)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error reading input file:", err)
		os.Exit(1)
	}

	fmt.Println("\nProgram:")
	fmt.Println(string(source))

	tokens, err := scan(string(source))
	if err != nil {
		fmt.Fprintln(os.Stderr, "Scanner error:", err)
		os.Exit(1)
	}
	fmt.Println("Token queue:")
	for _, token := range tokens {
		fmt.Printf("  %s(%q)\n", token.kind, token.value)
	}

	root, err := parse(tokens)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Parser error:", err)
		os.Exit(1)
	}
	fmt.Println("\nAbstract syntax tree:")
	printTree(root, false)

	result, err := evaluate(root, nil)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Evaluation error:", err)
		os.Exit(1)
	}
	fmt.Printf("\nReturned value: %d\n", result)

	fmt.Println("\nAbstract syntax tree with environments:")
	printTree(root, true)
}
