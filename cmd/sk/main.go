// Package main is the entry point for the sk CLI tool
package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/flokoe/skiff/internal/app"
	"github.com/flokoe/skiff/internal/config"
	"github.com/flokoe/skiff/internal/writer"
)

func main() {
	exitCode := runMain(os.Args[1:], os.Stdout, os.Stderr)
	os.Exit(exitCode)
}

func runMain(args []string, stdout, stderr io.Writer) int {
	// Parse config
	cfg, err := config.Parse(args, stderr)
	if errors.Is(err, config.ErrHelp) {
		return 0
	}
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "Error: %v\n", err)
		return 1
	}

	// Create prompt function
	prompt := createPromptFunc(stderr)

	// Run app
	if err := app.Run(cfg, stdout, prompt); err != nil {
		_, _ = fmt.Fprintf(stderr, "Error: %v\n", err)
		return 1
	}

	return 0
}

func createPromptFunc(stderr io.Writer) writer.PromptFunc {
	return func(conflictFiles []string) (bool, error) {
		_, _ = fmt.Fprintln(stderr, "Files exist. Overwrite? [y/N]")
		for _, file := range conflictFiles {
			_, _ = fmt.Fprintf(stderr, "  %s\n", file)
		}

		reader := bufio.NewReader(os.Stdin)
		response, err := reader.ReadString('\n')
		if err != nil {
			return false, err
		}

		response = strings.ToLower(strings.TrimSpace(response))
		return response == "y", nil
	}
}
