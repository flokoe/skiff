// Package main provides the sk CLI entry point.
package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/flokoe/skiff/internal/app"
	"github.com/flokoe/skiff/internal/config"
)

func main() {
	code := run(os.Args[1:], os.Stdout, os.Stderr)
	os.Exit(code)
}

func run(args []string, stdout, stderr io.Writer) int {
	cfg, err := config.Parse(args, stderr)
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 1
	}

	promptFn := createPromptFn(os.Stdin, stderr)
	if err := app.Run(cfg, stdout, promptFn); err != nil {
		_, _ = fmt.Fprintln(stderr, "error:", err)
		return 1
	}

	return 0
}

func createPromptFn(stdin io.Reader, stderr io.Writer) func([]string) (bool, error) {
	return func(files []string) (bool, error) {
		_, _ = fmt.Fprintln(stderr, "Files exist:")
		for _, f := range files {
			_, _ = fmt.Fprintln(stderr, " ", f)
		}
		_, _ = fmt.Fprint(stderr, "Overwrite? [y/N] ")

		reader := bufio.NewReader(stdin)
		response, err := reader.ReadString('\n')
		if err != nil {
			return false, err
		}

		response = strings.TrimSpace(strings.ToLower(response))
		return response == "y" || response == "yes", nil
	}
}
