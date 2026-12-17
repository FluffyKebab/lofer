package parser

import (
	"testing"

	"github.com/stretchr/testify/require"

	"lofer/lexer"
	"lofer/typechecker"
)

func parseExprString(t *testing.T, src string) typechecker.Expr {
	t.Helper()
	tokens, err := lexer.NewLexerFromString(src).TokenizeAll()
	require.NoError(t, err)

	expr, err := newExpressionParser(tokens).parse(newVariableTracker())
	require.NoError(t, err)
	return expr
}

func TestExpressionParserConstructs(t *testing.T) {
	A := typechecker.Atom{Name: "A"}
	B := typechecker.Atom{Name: "B"}
	C := typechecker.Atom{Name: "C"}
	v0 := typechecker.Variable{Index: 0}
	v1 := typechecker.Variable{Index: 1}
	v2 := typechecker.Variable{Index: 2}

	tests := []struct {
		name string
		src  string
		want typechecker.Expr
	}{
		{"type", "Type", typechecker.Type{}},
		{"false", "False", typechecker.False{}},
		{"atom", "A", A},
		{"grouped atom", "((A))", A},
		{"pair", "(A, B)", typechecker.Pair{First: A, Second: B}},
		{"nested pair", "(A, (B, C))", typechecker.Pair{First: A, Second: typechecker.Pair{First: B, Second: C}}},
		{"arrow", "A -> B", typechecker.Pi{Domain: A, Codomain: B}},
		{"right-associative arrow", "A -> B -> C", typechecker.Pi{Domain: A, Codomain: typechecker.Pi{Domain: B, Codomain: C}}},
		{"left-grouped arrow", "(A -> B) -> C", typechecker.Pi{Domain: typechecker.Pi{Domain: A, Codomain: B}, Codomain: C}},
		{"and", "A && B", typechecker.Sigma{First: A, Second: B}},
		{"right-associative and", "A && B && C", typechecker.Sigma{First: A, Second: typechecker.Sigma{First: B, Second: C}}},
		{"or with ||", "A || B", typechecker.Sum{Left: A, Right: B}},
		{"right-associative or", "A || B || C", typechecker.Sum{Left: A, Right: typechecker.Sum{Left: B, Right: C}}},
		{"application", "f x", typechecker.App{Fn: typechecker.Atom{Name: "f"}, Argument: typechecker.Atom{Name: "x"}}},
		{
			"left-associative application",
			"f x y",
			typechecker.App{
				Fn:       typechecker.App{Fn: typechecker.Atom{Name: "f"}, Argument: typechecker.Atom{Name: "x"}},
				Argument: typechecker.Atom{Name: "y"},
			},
		},
		{
			"right-grouped application",
			"f (x y)",
			typechecker.App{
				Fn:       typechecker.Atom{Name: "f"},
				Argument: typechecker.App{Fn: typechecker.Atom{Name: "x"}, Argument: typechecker.Atom{Name: "y"}},
			},
		},
		{"fst", "fst p", typechecker.Fst{Pair: typechecker.Atom{Name: "p"}}},
		{"snd", "snd p", typechecker.Snd{Pair: typechecker.Atom{Name: "p"}}},
		{"nested fst snd", "fst snd p", typechecker.Fst{Pair: typechecker.Snd{Pair: typechecker.Atom{Name: "p"}}}},
		{"inl", "inl a", typechecker.Inl{Value: typechecker.Atom{Name: "a"}}},
		{"inr", "inr b", typechecker.Inr{Value: typechecker.Atom{Name: "b"}}},
		{"absurd", "absurd bot", typechecker.Absurd{Proof: typechecker.Atom{Name: "bot"}}},
		{
			"absurd with parenthesized app",
			"absurd (f x)",
			typechecker.Absurd{Proof: typechecker.App{Fn: typechecker.Atom{Name: "f"}, Argument: typechecker.Atom{Name: "x"}}},
		},
		{"lambda identity", "l.x x", typechecker.Lambda{Body: v0}},
		{"lambda identity with parenthesized body", "l.x(x)", typechecker.Lambda{Body: v0}},
		{"lambda K combinator", "l.x l.y x", typechecker.Lambda{Body: typechecker.Lambda{Body: v1}}},
		{"lambda K* combinator", "l.x l.y y", typechecker.Lambda{Body: typechecker.Lambda{Body: v0}}},
		{
			"lambda S combinator",
			"l.f l.g l.x (f x) (g x)",
			typechecker.Lambda{Body: typechecker.Lambda{Body: typechecker.Lambda{Body: typechecker.App{
				Fn:       typechecker.App{Fn: v2, Argument: v0},
				Argument: typechecker.App{Fn: v1, Argument: v0},
			}}}},
		},
		{
			"modus ponens with parens",
			"l.and (fst and) (snd and)",
			typechecker.Lambda{Body: typechecker.App{
				Fn:       typechecker.Fst{Pair: v0},
				Argument: typechecker.Snd{Pair: v0},
			}},
		},
		{
			"modus ponens without parens around fst/snd",
			"l.and fst and snd and",
			typechecker.Lambda{Body: typechecker.App{
				Fn:       typechecker.Fst{Pair: v0},
				Argument: typechecker.Snd{Pair: v0},
			}},
		},
		{
			"parenthesized lambda applied to argument",
			"(l.x x) A",
			typechecker.App{Fn: typechecker.Lambda{Body: v0}, Argument: A},
		},
		{
			"lambda as function argument",
			"f l.x x",
			typechecker.App{Fn: typechecker.Atom{Name: "f"}, Argument: typechecker.Lambda{Body: v0}},
		},
		{
			"lambdas inside pair",
			"(l.x x, l.y y)",
			typechecker.Pair{
				First:  typechecker.Lambda{Body: v0},
				Second: typechecker.Lambda{Body: v0},
			},
		},
		{
			"dependent Pi with All shifts RHS of ->",
			"All.x: entity(human x -> mortal x)",
			typechecker.Pi{
				Domain: typechecker.Atom{Name: "entity"},
				Codomain: typechecker.Pi{
					Domain:   typechecker.App{Fn: typechecker.Atom{Name: "human"}, Argument: v0},
					Codomain: typechecker.App{Fn: typechecker.Atom{Name: "mortal"}, Argument: v1},
				},
			},
		},
		{
			"dependent Pi with Pi keyword",
			"Pi.x: entity(human x -> mortal x)",
			typechecker.Pi{
				Domain: typechecker.Atom{Name: "entity"},
				Codomain: typechecker.Pi{
					Domain:   typechecker.App{Fn: typechecker.Atom{Name: "human"}, Argument: v0},
					Codomain: typechecker.App{Fn: typechecker.Atom{Name: "mortal"}, Argument: v1},
				},
			},
		},
		{
			"dependent Pi with parenthesized complex domain",
			"All.f: (A -> B)(f a)",
			typechecker.Pi{
				Domain:   typechecker.Pi{Domain: A, Codomain: B},
				Codomain: typechecker.App{Fn: v0, Argument: typechecker.Atom{Name: "a"}},
			},
		},
		{
			"dependent Sigma with Ex shifts RHS of &&",
			"Ex.x: entity(human x && mortal x)",
			typechecker.Sigma{
				First: typechecker.Atom{Name: "entity"},
				Second: typechecker.Sigma{
					First:  typechecker.App{Fn: typechecker.Atom{Name: "human"}, Argument: v0},
					Second: typechecker.App{Fn: typechecker.Atom{Name: "mortal"}, Argument: v1},
				},
			},
		},
		{
			"dependent Sigma with Exist and Sigma aliases",
			"Sigma.x: D(Exist.y: D(R x y))",
			typechecker.Sigma{
				First: typechecker.Atom{Name: "D"},
				Second: typechecker.Sigma{
					First: typechecker.Atom{Name: "D"},
					Second: typechecker.App{
						Fn:       typechecker.App{Fn: typechecker.Atom{Name: "R"}, Argument: v1},
						Argument: v0,
					},
				},
			},
		},
		{
			"case expression",
			"l.s case(s, l.a inr a, l.b inl b)",
			typechecker.Lambda{Body: typechecker.Case{
				Scrutinee:   v0,
				LeftBranch:  typechecker.Lambda{Body: typechecker.Inr{Value: v0}},
				RightBranch: typechecker.Lambda{Body: typechecker.Inl{Value: v0}},
			}},
		},
		{
			"shadowing inside nested lambda",
			"l.x l.x x",
			typechecker.Lambda{Body: typechecker.Lambda{Body: v0}},
		},
		{
			"sibling binders reusing variable name",
			"All.x: D(P x) -> All.x: D(Q x)",
			typechecker.Pi{
				Domain:   typechecker.Pi{Domain: typechecker.Atom{Name: "D"}, Codomain: typechecker.App{Fn: typechecker.Atom{Name: "P"}, Argument: v0}},
				Codomain: typechecker.Pi{Domain: typechecker.Atom{Name: "D"}, Codomain: typechecker.App{Fn: typechecker.Atom{Name: "Q"}, Argument: v0}},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := parseExprString(t, tt.src)
			require.True(t, tt.want.Equals(got), "src=%q\nexpected: %v\ngot:      %v", tt.src, tt.want, got)
		})
	}
}

func TestExpressionParserPrecedence(t *testing.T) {
	// Precedence: App > && > || > ->
	// "f x && g y || h z -> k w" parses as "(((f x) && (g y)) || (h z)) -> (k w)"
	got := parseExprString(t, "f x && g y || h z -> k w")
	want := typechecker.Pi{
		Domain: typechecker.Sum{
			Left: typechecker.Sigma{
				First:  typechecker.App{Fn: typechecker.Atom{Name: "f"}, Argument: typechecker.Atom{Name: "x"}},
				Second: typechecker.App{Fn: typechecker.Atom{Name: "g"}, Argument: typechecker.Atom{Name: "y"}},
			},
			Right: typechecker.App{Fn: typechecker.Atom{Name: "h"}, Argument: typechecker.Atom{Name: "z"}},
		},
		Codomain: typechecker.App{Fn: typechecker.Atom{Name: "k"}, Argument: typechecker.Atom{Name: "w"}},
	}
	require.True(t, want.Equals(got), "expected %v, got %v", want, got)

	// Without TokenEOF terminator (e.g. slice passed from statement splitter)
	tokens, err := lexer.NewLexerFromString("((p -> q) && p) -> q").TokenizeAll()
	require.NoError(t, err)
	withoutEOF := tokens[:len(tokens)-1]
	expr, err := newExpressionParser(withoutEOF).parse(newVariableTracker())
	require.NoError(t, err)
	require.Equal(t, "(p -> q) && p -> q", expr.String())
}

func TestExpressionParserErrors(t *testing.T) {
	t.Run("empty token slice", func(t *testing.T) {
		_, err := newExpressionParser(nil).parse(newVariableTracker())
		require.ErrorIs(t, err, ErrEmptyExpression)
	})

	t.Run("empty input string", func(t *testing.T) {
		tokens, err := lexer.NewLexerFromString("   ").TokenizeAll()
		require.NoError(t, err)

		_, err = newExpressionParser(tokens).parse(newVariableTracker())
		require.ErrorIs(t, err, ErrEmptyExpression)
	})

	tests := []struct {
		name string
		src  string
	}{
		{"unclosed paren", "(A -> B"},
		{"unmatched closing paren", "A -> B)"},
		{"trailing colon", "A : B"},
		{"empty parens", "()"},
		{"missing rhs of arrow", "A ->"},
		{"missing rhs of and", "A &&"},
		{"missing rhs of or", "A ||"},
		{"leading arrow", "-> A"},
		{"pair missing second element", "(A,)"},
		{"pair missing closing paren", "(A, B"},
		{"lambda missing dot", "l x x"},
		{"lambda missing ident", "l.(x)"},
		{"lambda missing body", "l.x"},
		{"lambda missing rparen", "l.x(x"},
		{"pi missing dot", "All x: D(P x)"},
		{"pi missing ident", "All.: D(P x)"},
		{"pi missing colon", "All.x D(P x)"},
		{"pi missing body lparen", "All.x: D P x"},
		{"pi missing body rparen", "All.x: D(P x"},
		{"sigma missing colon", "Ex.x D(P x)"},
		{"fst missing argument", "fst"},
		{"snd missing argument", "snd"},
		{"inl missing argument", "inl"},
		{"inr missing argument", "inr"},
		{"absurd missing argument", "absurd"},
		{"case missing lparen", "case s, f, g"},
		{"case missing comma", "case(s f, g)"},
		{"case missing third arg", "case(s, f)"},
		{"case missing rparen", "case(s, f, g"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tokens, err := lexer.NewLexerFromString(tt.src).TokenizeAll()
			require.NoError(t, err)

			_, err = newExpressionParser(tokens).parse(newVariableTracker())
			require.Error(t, err)
			require.ErrorIs(t, err, ErrUnexpectedToken)

			var parseErr ParseError
			require.ErrorAs(t, err, &parseErr)
		})
	}
}
