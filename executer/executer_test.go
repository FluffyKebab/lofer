package executer

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/FluffyKebab/lofer/parser"
	"github.com/FluffyKebab/lofer/typechecker"
)

func TestExecuteIPLProgram(t *testing.T) {
	src := `
axiom p: Type;
axiom q: Type;
axiom r: Type;

theorem modus_ponus: ((p -> q) && p) -> q;
modus_ponus = l.and((fst and) (snd and));

theorem or_comm: p || q -> q || p;
or_comm = l.s(case(s, l.x(inr x), l.y(inl y)));
`
	exec := NewExecuter()
	require.NoError(t, exec.FeedInput(strings.NewReader(src)))
	require.True(t, exec.HasNext())

	results := exec.ExecuteAll()
	require.Len(t, results, 7)
	require.False(t, exec.HasNext())
	require.Empty(t, exec.UnprovedTheorems())

	for i, res := range results {
		require.NoError(t, res.GetError(), "statement %d: %s", i, res)
	}

	pDecl, ok := results[0].(TypeDeclResult)
	require.True(t, ok)
	require.Equal(t, parser.DeclAxiom, pDecl.Decl.Kind)
	require.Contains(t, pDecl.String(), "declared axiom p : Type")

	mpDecl, ok := results[3].(TypeDeclResult)
	require.True(t, ok)
	require.Equal(t, parser.DeclTheorem, mpDecl.Decl.Kind)
	require.Contains(t, mpDecl.String(), "declared theorem modus_ponus")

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
axiom entity: Type;
axiom socrates: entity;
axiom human: entity -> Type;
axiom mortal: entity -> Type;
`
	require.NoError(t, exec.FeedInput(strings.NewReader(chunk1)))
	for _, res := range exec.ExecuteAll() {
		require.NoError(t, res.GetError(), res.String())
	}

	chunk2 := `
// Premises and proof
axiom all_humans_are_mortal: All.x: entity(human x -> mortal x);
axiom socrates_is_human: human socrates;
theorem socrates_is_mortal: mortal socrates;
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
	require.Empty(t, exec.UnprovedTheorems())
}

func TestTheoremProvingAndUsage(t *testing.T) {
	t.Run("proved theorem can be used in later theorems and proofs", func(t *testing.T) {
		src := `
axiom p: Type;
theorem id1: p -> p;
id1 = l.x(x);
theorem id2: p -> p;
id2 = id1;
`
		exec := NewExecuter()
		require.NoError(t, exec.FeedInput(strings.NewReader(src)))
		results := exec.ExecuteAll()
		require.Len(t, results, 5)
		for i, res := range results {
			require.NoError(t, res.GetError(), "statement %d: %s", i, res)
		}
		require.Empty(t, exec.UnprovedTheorems())
	})

	t.Run("checking value definition against axiom is allowed", func(t *testing.T) {
		src := `
axiom p: Type;
axiom a: p;
axiom b: p;
b = a;
`
		exec := NewExecuter()
		require.NoError(t, exec.FeedInput(strings.NewReader(src)))
		results := exec.ExecuteAll()
		require.Len(t, results, 4)
		for i, res := range results {
			require.NoError(t, res.GetError(), "statement %d: %s", i, res)
		}
	})

	t.Run("local lambda parameter shadowing an unproved theorem name is allowed", func(t *testing.T) {
		src := `
axiom p: Type;
theorem x: False;
theorem id: p -> p;
id = l.x(x);
`
		exec := NewExecuter()
		require.NoError(t, exec.FeedInput(strings.NewReader(src)))
		results := exec.ExecuteAll()
		require.Len(t, results, 4)
		for i, res := range results {
			require.NoError(t, res.GetError(), "statement %d: %s", i, res)
		}
		require.Equal(t, []string{"x"}, exec.UnprovedTheorems())
	})
}

func TestExecuterErrors(t *testing.T) {
	t.Run("circular proof of unproved theorem is rejected", func(t *testing.T) {
		src := `
theorem bot: False;
bot = bot;
`
		exec := NewExecuter()
		require.NoError(t, exec.FeedInput(strings.NewReader(src)))

		results := exec.ExecuteAll()
		require.Len(t, results, 2)
		require.NoError(t, results[0].GetError())

		res, ok := results[1].(ValueDefResult)
		require.True(t, ok)
		require.ErrorIs(t, res.GetError(), ErrUnprovedTheorem)
		var target UnprovedTheoremError
		require.ErrorAs(t, res.GetError(), &target)
		require.Equal(t, "bot", target.Name)
		require.Equal(t, []string{"bot"}, exec.UnprovedTheorems())
	})

	t.Run("proof using another unproved theorem is rejected", func(t *testing.T) {
		src := `
axiom p: Type;
theorem t1: p -> p;
theorem t2: p -> p;
t2 = t1;
`
		exec := NewExecuter()
		require.NoError(t, exec.FeedInput(strings.NewReader(src)))

		results := exec.ExecuteAll()
		require.Len(t, results, 4)
		require.ErrorIs(t, results[3].GetError(), ErrUnprovedTheorem)
		require.Contains(t, results[3].GetError().Error(), `cannot use unproved theorem "t1"`)
	})

	t.Run("type declaration referencing an unproved theorem is rejected", func(t *testing.T) {
		src := `
axiom entity: Type;
axiom human: entity -> Type;
theorem socrates: entity;
theorem socrates_is_human: human socrates;
`
		exec := NewExecuter()
		require.NoError(t, exec.FeedInput(strings.NewReader(src)))

		results := exec.ExecuteAll()
		require.Len(t, results, 4)
		require.NoError(t, results[2].GetError())

		badDecl, ok := results[3].(TypeDeclResult)
		require.True(t, ok)
		require.ErrorIs(t, badDecl.GetError(), ErrUnprovedTheorem)
		require.Contains(t, badDecl.String(), "theorem socrates_is_human")
		require.Contains(t, badDecl.String(), "ERROR")
	})

	t.Run("redeclaring an existing global is rejected", func(t *testing.T) {
		src := `
axiom p: Type;
theorem p: Type;
`
		exec := NewExecuter()
		require.NoError(t, exec.FeedInput(strings.NewReader(src)))

		results := exec.ExecuteAll()
		require.Len(t, results, 2)
		require.NoError(t, results[0].GetError())

		dup, ok := results[1].(TypeDeclResult)
		require.True(t, ok)
		require.ErrorIs(t, dup.GetError(), ErrAlreadyDeclared)
		var target AlreadyDeclaredError
		require.ErrorAs(t, dup.GetError(), &target)
		require.Equal(t, "p", target.Name)
	})

	t.Run("invalid type declaration is rejected and not added to context", func(t *testing.T) {
		src := `
axiom entity: Type;
axiom socrates: entity;
theorem bad: socrates;
bad = socrates;
`
		exec := NewExecuter()
		require.NoError(t, exec.FeedInput(strings.NewReader(src)))

		results := exec.ExecuteAll()
		require.Len(t, results, 3)
		require.NoError(t, results[0].GetError())
		require.NoError(t, results[1].GetError())

		// `theorem bad: socrates;` fails because socrates : entity, not Type, and ExecuteAll stops here.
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
axiom p: Type;
axiom q: Type;
theorem bad: p -> q -> p;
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
		require.Equal(t, []string{"bad"}, exec.UnprovedTheorems())
	})

	t.Run("feed input parse error", func(t *testing.T) {
		exec := NewExecuter()
		err := exec.FeedInput(strings.NewReader("axiom p : ->;"))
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
axiom entity: Type;
axiom socrates: entity;
axiom human: entity -> Type;
axiom mortal: entity -> Type;
axiom all_humans_are_mortal: All.x: entity(human x -> mortal x);
axiom socrates_is_human: human socrates;
theorem socrates_is_mortal: mortal socrates;
socrates_is_mortal = (all_humans_are_mortal socrates) socrates_is_human;
`
		require.NoError(t, os.WriteFile(filePath, []byte(content), 0o600))

		results := ExecuteFile(filePath)
		require.Len(t, results, 8)
		for i, res := range results {
			require.NoError(t, res.GetError(), "statement %d: %s", i, res)
		}
	})

	t.Run("file with unproved theorem fails at end", func(t *testing.T) {
		filePath := filepath.Join(t.TempDir(), "unproved.lofer")
		content := `
axiom p: Type;
theorem t1: p -> p;
theorem t2: False;
`
		require.NoError(t, os.WriteFile(filePath, []byte(content), 0o600))

		results := ExecuteFile(filePath)
		require.Len(t, results, 4)
		require.NoError(t, results[0].GetError())
		require.NoError(t, results[1].GetError())
		require.NoError(t, results[2].GetError())
		require.ErrorIs(t, results[3].GetError(), ErrUnprovedTheorem)
		require.Equal(t, "error: unproved theorem(s): t1, t2", results[3].String())
	})

	t.Run("missing file", func(t *testing.T) {
		results := ExecuteFile(filepath.Join(t.TempDir(), "does_not_exist.lofer"))
		require.Len(t, results, 1)
		require.ErrorIs(t, results[0].GetError(), os.ErrNotExist)
	})

	t.Run("file with syntax error", func(t *testing.T) {
		filePath := filepath.Join(t.TempDir(), "bad.lofer")
		require.NoError(t, os.WriteFile(filePath, []byte("axiom x : (a -> b;"), 0o600))

		results := ExecuteFile(filePath)
		require.Len(t, results, 1)
		require.ErrorIs(t, results[0].GetError(), parser.ErrUnexpectedToken)
	})
}

func TestExecuteLetExpressions(t *testing.T) {
	t.Run("typed and untyped let in IPL proof", func(t *testing.T) {
		src := `
axiom p: Type;
axiom q: Type;
axiom r: Type;
axiom s: Type;
axiom t: Type;
axiom v: Type;

axiom p1: (p || q) -> (r && s);
axiom p2: r -> (t -> False);
axiom p3: t || v;

theorem conclusion: p -> v;
conclusion =
	l.vp
		let pq: p || q = inl vp;
		let rs = p1 pq;
		let vr = fst rs;
		case(
			p3,
			l.vt
				let bot = (p2 vr) vt;
				absurd bot,
			l.vv vv
		);

theorem local_fn: p -> p;
local_fn =
	l.vp
		let id: p -> p = l.x x;
		id vp;
`
		exec := NewExecuter()
		require.NoError(t, exec.FeedInput(strings.NewReader(src)))

		results := exec.ExecuteAll()
		require.Len(t, results, 13)
		for i, res := range results {
			require.NoError(t, res.GetError(), "statement %d: %s", i, res)
		}
		require.Empty(t, exec.UnprovedTheorems())
	})

	t.Run("unproved theorem referenced inside let is rejected", func(t *testing.T) {
		src := `
axiom p: Type;
theorem helper: p;
theorem main: p;
main = let x = helper; x;
`
		exec := NewExecuter()
		require.NoError(t, exec.FeedInput(strings.NewReader(src)))

		results := exec.ExecuteAll()
		require.Len(t, results, 4)
		require.ErrorIs(t, results[3].GetError(), ErrUnprovedTheorem)
	})

	t.Run("untyped let with check-only value errors", func(t *testing.T) {
		src := `
axiom p: Type;
theorem bad: p -> p;
bad = l.vp let id = l.x x; id vp;
`
		exec := NewExecuter()
		require.NoError(t, exec.FeedInput(strings.NewReader(src)))

		results := exec.ExecuteAll()
		require.Len(t, results, 3)
		require.ErrorIs(t, results[2].GetError(), typechecker.ErrCannotInfer)
	})
}
