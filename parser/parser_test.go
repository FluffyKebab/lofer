package parser

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/FluffyKebab/lofer/lexer"
	"github.com/FluffyKebab/lofer/typechecker"
)

func TestParserStatements(t *testing.T) {
	src := `
axiom p: Type;
theorem id: p -> p;
id = l.x(x);
`
	stmts, err := NewParser(lexer.NewLexerFromString(src)).Parse()
	require.NoError(t, err)
	require.Len(t, stmts, 3)

	decl0, ok := stmts[0].(TypeDecl)
	require.True(t, ok)
	require.Equal(t, DeclAxiom, decl0.Kind)
	require.Equal(t, "p", decl0.Name)
	require.True(t, typechecker.Type{}.Equals(decl0.Type))

	decl1, ok := stmts[1].(TypeDecl)
	require.True(t, ok)
	require.Equal(t, DeclTheorem, decl1.Kind)
	require.Equal(t, "id", decl1.Name)
	require.True(t, typechecker.Pi{Domain: typechecker.Atom{Name: "p"}, Codomain: typechecker.Atom{Name: "p"}}.Equals(decl1.Type))

	def, ok := stmts[2].(ValueDef)
	require.True(t, ok)
	require.Equal(t, "id", def.Name)
	require.True(t, typechecker.Lambda{Body: typechecker.Variable{Index: 0}}.Equals(def.Value))
}

func TestParserStatementsWithLet(t *testing.T) {
	src := `
axiom p: Type;
theorem t1: p -> p;
t1 = l.x let y = x; let z: p = y; z;
theorem t2: p -> p;
t2 = l.x let y = x; y
`
	stmts, err := NewParser(lexer.NewLexerFromString(src)).Parse()
	require.NoError(t, err)
	require.Len(t, stmts, 5)

	def1, ok := stmts[2].(ValueDef)
	require.True(t, ok)
	require.Equal(t, "t1", def1.Name)
	want1 := typechecker.Lambda{
		Body: typechecker.Let{
			Value: typechecker.Variable{Index: 0},
			Body: typechecker.Let{
				Type:  typechecker.Atom{Name: "p"},
				Value: typechecker.Variable{Index: 0},
				Body:  typechecker.Variable{Index: 0},
			},
		},
	}
	require.True(t, want1.Equals(def1.Value), "expected %v, got %v", want1, def1.Value)

	def2, ok := stmts[4].(ValueDef)
	require.True(t, ok)
	require.Equal(t, "t2", def2.Name)
	want2 := typechecker.Lambda{
		Body: typechecker.Let{
			Value: typechecker.Variable{Index: 0},
			Body:  typechecker.Variable{Index: 0},
		},
	}
	require.True(t, want2.Equals(def2.Value), "expected %v, got %v", want2, def2.Value)
}

func TestParserStatementErrors(t *testing.T) {
	tests := []struct {
		name        string
		src         string
		wantContain string
	}{
		{
			name:        "bare type declaration without axiom or theorem",
			src:         "p: Type;",
			wantContain: "must start with 'axiom' or 'theorem'",
		},
		{
			name:        "incomplete axiom",
			src:         "axiom p:;",
			wantContain: "unexpected token SEMICOLON",
		},
		{
			name:        "incomplete theorem",
			src:         "theorem t;",
			wantContain: "expected ':'",
		},
		{
			name:        "axiom with equals instead of colon",
			src:         "axiom p = Type;",
			wantContain: "expected ':'",
		},
		{
			name:        "theorem missing identifier",
			src:         "theorem : Type;",
			wantContain: "expected identifier",
		},
		{
			name:        "statement starting with invalid token",
			src:         "Type: Type;",
			wantContain: "expected 'axiom', 'theorem', or identifier",
		},
		{
			name:        "missing semicolon between statements",
			src:         "axiom p: Type theorem q: Type;",
			wantContain: "unexpected trailing token",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewParser(lexer.NewLexerFromString(tt.src)).Parse()
			require.Error(t, err)
			require.ErrorIs(t, err, ErrUnexpectedToken)
			require.Contains(t, err.Error(), tt.wantContain)
		})
	}

	t.Run("propagates lex error inside statement without panic", func(t *testing.T) {
		_, err := NewParser(lexer.NewLexerFromString("axiom p: A @ B;")).Parse()
		require.ErrorIs(t, err, lexer.ErrUnexpectedChar)
	})
}
