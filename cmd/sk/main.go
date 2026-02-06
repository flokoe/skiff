// Command sk evaluates Jsonnet and renders Kubernetes YAML.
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
	"github.com/flokoe/skiff/internal/jsonnet"
	"github.com/flokoe/skiff/internal/k8s"
	"github.com/flokoe/skiff/internal/renderer"
	"github.com/flokoe/skiff/internal/writer"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr, os.Stdin))
}

func run(args []string, stdout, stderr io.Writer, stdin io.Reader) int {
	cfg, err := config.Parse(args, stderr)
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		if _, werr := fmt.Fprintln(stderr, err); werr != nil {
			return 1
		}
		return 1
	}

	app := app.App{
		Evaluate:    jsonnet.EvaluateFile,
		Extract:     k8s.Extract,
		Render:      renderer.Render,
		WriteStdout: writer.WriteStdout,
		WriteFiles:  writer.WriteFiles,
		Prompt:      promptFunc(stdout, stdin),
		Stdout:      stdout,
	}

	if err := app.Run(cfg); err != nil {
		if _, werr := fmt.Fprintln(stderr, err); werr != nil {
			return 1
		}
		return 1
	}

	return 0
}

func promptFunc(stdout io.Writer, stdin io.Reader) writer.Prompt {
	return func(conflicts []string) (bool, error) {
		for _, name := range conflicts {
			if _, err := fmt.Fprintln(stdout, name); err != nil {
				return false, err
			}
		}
		if _, err := fmt.Fprint(stdout, "Files exist. Overwrite? [y/N] "); err != nil {
			return false, err
		}

		reader := bufio.NewReader(stdin)
		line, err := reader.ReadString('\n')
		if err != nil && !errors.Is(err, io.EOF) {
			return false, err
		}
		answer := strings.TrimSpace(strings.ToLower(line))
		return answer == "y" || answer == "yes", nil
	}
}
