package executer

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"lofer/parser"
	"lofer/typechecker"
)

func TestExecuteIPLProgram(t *testing.T) {
	src := `
p: Type;
q: Type;
r: Type;

modus_ponus: ((p -> q) && p) -> q;
modus_ponus = l.and((fst and) (snd and));

or_comm: p || q -> q || p;
or_comm = l.s(case(s, l.x(inr x), l.y(inl y)));
`
	exec := NewExecuter()
	require.NoError(t, exec.FeedInput(strings.NewReader(src)))
	require.True(t, exec.HasNext())

	results := exec.ExecuteAll()
	require.Len(t, results, 7)
	require.False(t, exec.HasNext())

	for i, res := range results {
		require.NoError(t, res.GetError(), "statement %d: %s", i, res)
	}

	_, ok := results[0].(TypeDeclResult)
	require.True(t, ok)

	mpDef, ok := results[4].(ValueDefResult)
	require.True(t, ok)
	require.Equal(t, "modus_ponus", mpDef.Def.Name)
	require.Contains(t, mpDef.String(), "proved modus_ponus")

	// Calling ExecuteStatement after exhaustion returns ErrNoMoreStatements.
	extra := exec.ExecuteStatement()
	require.ErrorIs(t, extra.GetError(), ErrNoMoreStatements)
}

func TestExecuteFOLProgramIncremental(t *testing.T) {
	exec := NewExecuter()

	chunk1 := `
// Domain and predicates
entity: Type;
socrates: entity;
human: entity -> Type;
mortal: entity -> Type;
`
	require.NoError(t, exec.FeedInput(strings.NewReader(chunk1)))
	for _, res := range exec.ExecuteAll() {
		require.NoError(t, res.GetError(), res.String())
	}

	chunk2 := `
// Premises and proof
all_humans_are_mortal: All.x: entity(human x -> mortal x);
socrates_is_human: human socrates;
socrates_is_mortal: mortal socrates;
socrates_is_mortal = (all_humans_are_mortal socrates) socrates_is_human;
`
	require.NoError(t, exec.FeedInput(strings.NewReader(chunk2)))
	results := exec.ExecuteAll()
	require.Len(t, results, 4)
	for i, res := range results {
		require.NoError(t, res.GetError(), "statement %d: %s", i, res)
	}
	require.Equal(t, 2, exec.inputCount)
	require.Equal(t, 8, exec.statementCount)
}

func TestExecuterErrors(t *testing.T) {
	t.Run("invalid type declaration is rejected and not added to context", func(t *testing.T) {
		src := `
entity: Type;
socrates: entity;
bad: socrates;
bad = socrates;
`
		exec := NewExecuter()
		require.NoError(t, exec.FeedInput(strings.NewReader(src)))

		results := exec.ExecuteAll()
		require.Len(t, results, 3)
		require.NoError(t, results[0].GetError())
		require.NoError(t, results[1].GetError())

		// `bad: socrates;` fails because socrates : entity, not Universe, and ExecuteAll stops here.
		badDecl, ok := results[2].(TypeDeclResult)
		require.True(t, ok)
		require.ErrorIs(t, badDecl.GetError(), typechecker.ErrInvalidType)
		require.Contains(t, badDecl.String(), "ERROR")

		// Because `bad` was not added, stepping to `bad = socrates;` fails with ErrUndefinedGlobal.
		badDef, ok := exec.ExecuteStatement().(ValueDefResult)
		require.True(t, ok)
		require.ErrorIs(t, badDef.GetError(), typechecker.ErrUndefinedGlobal)
	})

	t.Run("value definition for undeclared global", func(t *testing.T) {
		exec := NewExecuter()
		require.NoError(t, exec.FeedInput(strings.NewReader("missing = Type;")))

		res := exec.ExecuteStatement()
		valRes, ok := res.(ValueDefResult)
		require.True(t, ok)
		require.ErrorIs(t, valRes.GetError(), typechecker.ErrUndefinedGlobal)
		require.Nil(t, valRes.ExpectedType)
		require.Contains(t, valRes.String(), "ERROR")
	})

	t.Run("value definition with wrong proof", func(t *testing.T) {
		src := `
p: Type;
q: Type;
bad: p -> q -> p;
bad = l.x(l.y(y));
`
		exec := NewExecuter()
		require.NoError(t, exec.FeedInput(strings.NewReader(src)))

		results := exec.ExecuteAll()
		require.Len(t, results, 4)
		require.NoError(t, results[0].GetError())
		require.NoError(t, results[1].GetError())
		require.NoError(t, results[2].GetError())

		badRes, ok := results[3].(ValueDefResult)
		require.True(t, ok)
		require.ErrorIs(t, badRes.GetError(), typechecker.ErrInvalidType)
		require.NotNil(t, badRes.ExpectedType)
		require.Contains(t, badRes.String(), "ERROR")
	})

	t.Run("feed input parse error", func(t *testing.T) {
		exec := NewExecuter()
		err := exec.FeedInput(strings.NewReader("p : ->;"))
		require.ErrorIs(t, err, parser.ErrUnexpectedToken)
		require.Equal(t, 0, exec.inputCount)
		require.False(t, exec.HasNext())
	})

	t.Run("unknown statement type", func(t *testing.T) {
		exec := NewExecuter()
		exec.statements = append(exec.statements, nil)

		res := exec.ExecuteStatement()
		errRes, ok := res.(ErrorResult)
		require.True(t, ok)
		require.ErrorIs(t, errRes.GetError(), ErrUnknownStatement)
		require.Contains(t, errRes.String(), "error:")
	})
}

func TestExecuteFile(t *testing.T) {
	t.Run("valid file", func(t *testing.T) {
		dir := t.TempDir()
		filePath := filepath.Join(dir, "socrates.lofer")
		content := `// Domain
entity: Type;
socrates: entity;
human: entity -> Type;
mortal: entity -> Type;
all_humans_are_mortal: All.x: entity(human x -> mortal x);
socrates_is_human: human socrates;
socrates_is_mortal: mortal socrates;
socrates_is_mortal = (all_humans_are_mortal socrates) socrates_is_human;
`
		require.NoError(t, os.WriteFile(filePath, []byte(content), 0o600))

		results := ExecuteFile(filePath)
		require.Len(t, results, 8)
		for i, res := range results {
			require.NoError(t, res.GetError(), "statement %d: %s", i, res)
		}
	})

	t.Run("missing file", func(t *testing.T) {
		results := ExecuteFile(filepath.Join(t.TempDir(), "does_not_exist.lofer"))
		require.Len(t, results, 1)
		require.ErrorIs(t, results[0].GetError(), os.ErrNotExist)
	})

	t.Run("file with syntax error", func(t *testing.T) {
		filePath := filepath.Join(t.TempDir(), "bad.lofer")
		require.NoError(t, os.WriteFile(filePath, []byte("x : (a -> b;"), 0o600))

		results := ExecuteFile(filePath)
		require.Len(t, results, 1)
		require.ErrorIs(t, results[0].GetError(), parser.ErrUnexpectedToken)
	})
}
