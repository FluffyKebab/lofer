package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCLIRunCommand(t *testing.T) {
	validProgram := `
axiom entity: Type;
axiom socrates: entity;
axiom human: entity -> Type;
axiom mortal: entity -> Type;
axiom all_humans_are_mortal: All.x: entity(human x -> mortal x);
axiom socrates_is_human: human socrates;
theorem socrates_is_mortal: mortal socrates;
socrates_is_mortal = (all_humans_are_mortal socrates) socrates_is_human;
`

	failingProgram := `
axiom p: Type;
axiom q: Type;
theorem first_bad: p -> q -> p;
first_bad = l.x(l.y(y));
theorem second_bad: q -> p -> q;
second_bad = l.x(l.y(y));
`

	t.Run("run valid file prints ok", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "valid.lofer")
		require.NoError(t, os.WriteFile(path, []byte(validProgram), 0o600))

		var stdout, stderr bytes.Buffer
		code := runCLI([]string{"run", path}, nil, &stdout, &stderr)
		require.Equal(t, 0, code)
		require.Equal(t, "ok\n", stdout.String())
		require.Empty(t, stderr.String())
	})

	t.Run("run valid file with -v prints all statement results", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "valid.lofer")
		require.NoError(t, os.WriteFile(path, []byte(validProgram), 0o600))

		var stdout, stderr bytes.Buffer
		code := runCLI([]string{"run", "-v", path}, nil, &stdout, &stderr)
		require.Equal(t, 0, code)
		require.Empty(t, stderr.String())

		lines := strings.Split(strings.TrimSpace(stdout.String()), "\n")
		require.Len(t, lines, 8)
		require.Contains(t, lines[0], "declared axiom entity : Type")
		require.Contains(t, lines[7], "proved socrates_is_mortal")
	})

	t.Run("run accepts -v after file path", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "valid.lofer")
		require.NoError(t, os.WriteFile(path, []byte("axiom p: Type;"), 0o600))

		var stdout, stderr bytes.Buffer
		code := runCLI([]string{"run", path, "-v"}, nil, &stdout, &stderr)
		require.Equal(t, 0, code)
		require.Contains(t, stdout.String(), "declared axiom p : Type")
		require.Empty(t, stderr.String())
	})

	t.Run("run fails when a theorem is left unproved", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "unproved.lofer")
		require.NoError(t, os.WriteFile(path, []byte("axiom p: Type;\ntheorem unfinished: p -> p;"), 0o600))

		var stdout, stderr bytes.Buffer
		code := runCLI([]string{"run", path}, nil, &stdout, &stderr)
		require.Equal(t, 1, code)
		require.Empty(t, stdout.String())
		require.Contains(t, stderr.String(), "unproved theorem(s): unfinished")
	})

	t.Run("run failing file prints the failed statement result", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "failing.lofer")
		require.NoError(t, os.WriteFile(path, []byte(failingProgram), 0o600))

		var stdout, stderr bytes.Buffer
		code := runCLI([]string{"run", path}, nil, &stdout, &stderr)
		require.Equal(t, 1, code)
		require.Empty(t, stdout.String())
		require.Contains(t, stderr.String(), "first_bad")
		require.Contains(t, stderr.String(), "ERROR")
	})

	t.Run("run failing file with -v prints all executed statement results and exits 1", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "failing.lofer")
		require.NoError(t, os.WriteFile(path, []byte(failingProgram), 0o600))

		var stdout, stderr bytes.Buffer
		code := runCLI([]string{"run", "-v", path}, nil, &stdout, &stderr)
		require.Equal(t, 1, code)
		require.Empty(t, stderr.String())

		lines := strings.Split(strings.TrimSpace(stdout.String()), "\n")
		require.Len(t, lines, 4)
		require.Contains(t, lines[0], "declared axiom p : Type")
		require.Contains(t, lines[3], "first_bad")
		require.Contains(t, lines[3], "ERROR")
	})

	t.Run("run missing file exits 1 with error", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		code := runCLI([]string{"run", filepath.Join(t.TempDir(), "missing.lofer")}, nil, &stdout, &stderr)
		require.Equal(t, 1, code)
		require.Empty(t, stdout.String())
		require.Contains(t, stderr.String(), "error:")
	})

	t.Run("run without file path exits 1", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		code := runCLI([]string{"run"}, nil, &stdout, &stderr)
		require.Equal(t, 1, code)
		require.Contains(t, stderr.String(), "usage:")
	})
}

func TestCLIReplCommand(t *testing.T) {
	t.Run("repl prints prompt and each statement result by default", func(t *testing.T) {
		input := strings.Join([]string{
			"axiom p: Type;",
			"axiom q: Type;",
			"theorem mp: ((p -> q) && p) -> q;",
			"mp = l.and((fst and) (snd and));",
			"bad = l.x(x);",
			"exit",
		}, "\n") + "\n"

		var stdout, stderr bytes.Buffer
		code := runCLI([]string{"repl"}, strings.NewReader(input), &stdout, &stderr)
		require.Equal(t, 0, code)

		out := stdout.String()
		require.Equal(t, 6, strings.Count(out, ">>> "))
		require.Contains(t, out, "declared axiom p : Type")
		require.Contains(t, out, "declared axiom q : Type")
		require.Contains(t, out, "declared theorem mp :")
		require.Contains(t, out, "proved mp :")

		require.Contains(t, stderr.String(), "bad")
		require.Contains(t, stderr.String(), "ERROR")
	})

	t.Run("repl with -s only prints errors", func(t *testing.T) {
		input := strings.Join([]string{
			"axiom p: Type;",
			"axiom q: Type;",
			"theorem bad: p -> q -> p;",
			"bad = l.x(l.y(y));",
			"axiom p2 : ->;",
		}, "\n") + "\n"

		var stdout, stderr bytes.Buffer
		code := runCLI([]string{"repl", "-s"}, strings.NewReader(input), &stdout, &stderr)
		require.Equal(t, 0, code)

		out := stdout.String()
		require.NotContains(t, out, "declared")
		require.NotContains(t, out, "proved")
		require.Contains(t, out, ">>> ")

		errOut := stderr.String()
		require.Contains(t, errOut, "bad")
		require.Contains(t, errOut, "ERROR")
		require.Contains(t, errOut, "error:")
	})

	t.Run("repl rejects unexpected positional args", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		code := runCLI([]string{"repl", "extra"}, strings.NewReader(""), &stdout, &stderr)
		require.Equal(t, 1, code)
		require.Contains(t, stderr.String(), "usage:")
	})
}

func TestCLIUsageErrors(t *testing.T) {
	t.Run("no arguments", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		code := runCLI(nil, nil, &stdout, &stderr)
		require.Equal(t, 1, code)
		require.Contains(t, stderr.String(), "usage:")
	})

	t.Run("unknown subcommand", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		code := runCLI([]string{"check"}, nil, &stdout, &stderr)
		require.Equal(t, 1, code)
		require.Contains(t, stderr.String(), `unknown command "check"`)
	})
}
