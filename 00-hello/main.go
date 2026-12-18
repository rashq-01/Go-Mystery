package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	if len(os.Args) < 2 || strings.TrimSpace(os.Args[1]) == "" {
		fmt.Fprintln(os.Stderr, "error: name argument is required")
		os.Exit(1)
	}
	fmt.Printf("Hello, %s!\n", strings.TrimSpace(os.Args[1]))
}
