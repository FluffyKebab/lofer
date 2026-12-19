package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/FluffyKebab/lofer/executer"
)

func main() {
	os.Exit(runCLI(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

func runCLI(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		printUsage(stderr)
		return 1
	}

	switch args[0] {
	case "run":
		return runFileCommand(args[1:], stdout, stderr)
	case "repl":
		return runReplCommand(args[1:], stdin, stdout, stderr)
	default:
		fmt.Fprintf(stderr, "unknown command %q\n", args[0])
		printUsage(stderr)
		return 1
	}
}

func printUsage(w io.Writer) {
	fmt.Fprintln(w, "usage:")
	fmt.Fprintln(w, "  lofer run [-v] <file>")
	fmt.Fprintln(w, "  lofer repl [-s]")
}

func runFileCommand(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("run", flag.ContinueOnError)
	fs.SetOutput(stderr)
	verbose := fs.Bool("v", false, "print all statement results")

	if err := fs.Parse(reorderFlagsFirst(args)); err != nil {
		return 1
	}

	if fs.NArg() != 1 {
		fmt.Fprintln(stderr, "usage: lofer run [-v] <file>")
		return 1
	}

	filePath := fs.Arg(0)
	results := executer.ExecuteFile(filePath)

	var lastFailed executer.StatementResult
	for _, res := range results {
		if res.GetError() != nil {
			lastFailed = res
		}
	}

	if *verbose {
		for _, res := range results {
			fmt.Fprintln(stdout, res)
		}
		if lastFailed != nil {
			return 1
		}
		return 0
	}

	if lastFailed != nil {
		fmt.Fprintln(stderr, lastFailed)
		return 1
	}

	fmt.Fprintln(stdout, "ok")
	return 0
}

func runReplCommand(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("repl", flag.ContinueOnError)
	fs.SetOutput(stderr)
	silent := fs.Bool("s", false, "only print results when an error occurs")

	if err := fs.Parse(args); err != nil {
		return 1
	}

	if fs.NArg() != 0 {
		fmt.Fprintln(stderr, "usage: lofer repl [-s]")
		return 1
	}

	exec := executer.NewExecuter()
	scanner := bufio.NewScanner(stdin)

	for {
		fmt.Fprint(stdout, ">>> ")
		if !scanner.Scan() {
			break
		}

		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		if line == "exit" || line == "quit" {
			return 0
		}

		if err := exec.FeedInput(strings.NewReader(line)); err != nil {
			fmt.Fprintf(stderr, "error: %v\n", err)
			continue
		}

		for exec.HasNext() {
			res := exec.ExecuteStatement()
			if res.GetError() != nil {
				fmt.Fprintln(stderr, res)
			} else if !*silent {
				fmt.Fprintln(stdout, res)
			}
		}
	}

	if err := scanner.Err(); err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}

	return 0
}

// reorderFlagsFirst places flag arguments before positional arguments so flags like `-v`
// work either before or after the file path (stopping at `--`).
func reorderFlagsFirst(args []string) []string {
	var flags, positional []string
	for i, arg := range args {
		if arg == "--" {
			positional = append(positional, args[i:]...)
			break
		}
		if strings.HasPrefix(arg, "-") {
			flags = append(flags, arg)
		} else {
			positional = append(positional, arg)
		}
	}
	return append(flags, positional...)
}
