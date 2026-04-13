package main

import (
	"fmt"
	"os"

	"github.com/onlyargon/argon-stack/internal/cli"
	"github.com/onlyargon/argon-stack/internal/scaffold"
)

const version = "0.1.0"

func main() {
	if len(os.Args) > 1 && os.Args[1] == "--version" {
		fmt.Println("argon-stack v" + version)
		return
	}

	cfg, err := cli.Run()
	if err != nil {
		fmt.Fprintf(os.Stderr, "\n  ✗ %s\n\n", err)
		os.Exit(1)
	}

	if err := scaffold.Generate(cfg); err != nil {
		fmt.Fprintf(os.Stderr, "\n  ✗ scaffold failed: %s\n\n", err)
		os.Exit(1)
	}
}
