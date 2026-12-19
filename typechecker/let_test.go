package typechecker

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestLetTypeCheckingAndInference(t *testing.T) {
	A := Atom{"A"}
	B := Atom{"B"}
	C := Atom{"C"}
	ctx := EmptyContext().
		AddGlobal("A", Type{}).
		AddGlobal("B", Type{}).
		AddGlobal("C", Type{}).
		AddGlobal("a", A).
		AddGlobal("b", B).
		AddGlobal("f", Pi{A, B}).
		AddGlobal("g", Pi{B, C})

	t.Run("untyped let infer and check", func(t *testing.T) {
		// let x = f a; g x : C
		expr := Let{
			Value: App{Atom{"f"}, Atom{"a"}},
			Body:  App{Atom{"g"}, Variable{0}},
		}

		inferred, err := expr.InferType(ctx)
		require.NoError(t, err)
		require.True(t, C.Equals(inferred), "expected C, got %v", inferred)
		require.NoError(t, expr.HasType(ctx, C))
	})

	t.Run("typed let with check-only lambda value", func(t *testing.T) {
		// let id: A -> A = l. #0; id a : A
		expr := Let{
			Type:  Pi{A, A},
			Value: Lambda{Variable{0}},
			Body:  App{Variable{0}, Atom{"a"}},
		}

		inferred, err := expr.InferType(ctx)
		require.NoError(t, err)
		require.True(t, A.Equals(inferred), "expected A, got %v", inferred)
		require.NoError(t, expr.HasType(ctx, A))
	})

	t.Run("typed let with check-only pair value", func(t *testing.T) {
		// let p: A && B = (a, b); fst p : A
		expr := Let{
			Type:  Sigma{A, B},
			Value: Pair{Atom{"a"}, Atom{"b"}},
			Body:  Fst{Variable{0}},
		}

		inferred, err := expr.InferType(ctx)
		require.NoError(t, err)
		require.True(t, A.Equals(inferred))
	})

	t.Run("let with check-only body (lambda and case)", func(t *testing.T) {
		// let h = f a; l. #0 : B -> B  (inside body, #0 is lambda param, #1 is h)
		expr := Let{
			Value: App{Atom{"f"}, Atom{"a"}},
			Body:  Lambda{Variable{1}},
		}
		require.NoError(t, expr.HasType(ctx, Pi{A, B}))

		_, err := expr.InferType(ctx)
		require.ErrorIs(t, err, ErrCannotInfer)
	})

	t.Run("nested let inside lambda shifts outer expected type", func(t *testing.T) {
		// l. (let x = f #0; let y = g #0; #0) : A -> C
		expr := Lambda{
			Body: Let{
				Value: App{Atom{"f"}, Variable{0}},
				Body: Let{
					Value: App{Atom{"g"}, Variable{0}},
					Body:  Variable{0},
				},
			},
		}
		require.NoError(t, expr.HasType(ctx, Pi{A, C}))
	})

	t.Run("dependent infer substitutes value for #0 in body type", func(t *testing.T) {
		entity := Atom{"entity"}
		pred := Atom{"P"}
		folCtx := EmptyContext().
			AddGlobal("entity", Type{}).
			AddGlobal("socrates", entity).
			AddGlobal("P", Pi{entity, Type{}}).
			AddGlobal("mkP", Pi{entity, App{pred, Variable{0}}})

		// let x = socrates; mkP x  has inferred type P socrates
		expr := Let{
			Value: Atom{"socrates"},
			Body:  App{Atom{"mkP"}, Variable{0}},
		}
		inferred, err := expr.InferType(folCtx)
		require.NoError(t, err)
		want := App{pred, Atom{"socrates"}}
		require.True(t, want.Equals(inferred), "expected %v, got %v", want, inferred)
	})

	t.Run("nested let checking dependent Pi codomain", func(t *testing.T) {
		entity := Atom{"entity"}
		human := Atom{"human"}
		mortal := Atom{"mortal"}
		folCtx := EmptyContext().
			AddGlobal("entity", Type{}).
			AddGlobal("human", Pi{entity, Type{}}).
			AddGlobal("mortal", Pi{entity, Type{}}).
			AddGlobal("all_hm", Pi{entity, Pi{App{human, Variable{0}}, App{mortal, Variable{1}}}})

		// All.x: entity(human x -> mortal x)
		// l.x l.h (let fn = all_hm #1; fn #1)
		// Note: inside l.x l.h: #0 is h : human #1, #1 is x : entity.
		// After let fn = all_hm #1: #0 is fn : human #2 -> mortal #2, #1 is h : human #2, #2 is x : entity.
		// Expected type mortal #1 shifted by 1 becomes mortal #2!
		target := Pi{entity, Pi{App{human, Variable{0}}, App{mortal, Variable{1}}}}
		proof := Lambda{
			Body: Lambda{
				Body: Let{
					Value: App{Atom{"all_hm"}, Variable{1}},
					Body:  App{Variable{0}, Variable{1}},
				},
			},
		}
		require.NoError(t, proof.HasType(folCtx, target))
	})
}

func TestLetErrors(t *testing.T) {
	A := Atom{"A"}
	B := Atom{"B"}
	ctx := EmptyContext().
		AddGlobal("A", Type{}).
		AddGlobal("B", Type{}).
		AddGlobal("a", A).
		AddGlobal("b", B)

	t.Run("untyped let with un-inferrable value", func(t *testing.T) {
		expr := Let{
			Value: Lambda{Variable{0}},
			Body:  Atom{"a"},
		}
		require.ErrorIs(t, expr.HasType(ctx, A), ErrCannotInfer)
		_, err := expr.InferType(ctx)
		require.ErrorIs(t, err, ErrCannotInfer)
	})

	t.Run("typed let with invalid type annotation", func(t *testing.T) {
		expr := Let{
			Type:  Atom{"a"}, // a : A, not Type
			Value: Atom{"a"},
			Body:  Variable{0},
		}
		require.ErrorIs(t, expr.HasType(ctx, A), ErrInvalidType)
	})

	t.Run("typed let with value type mismatch", func(t *testing.T) {
		expr := Let{
			Type:  B,
			Value: Atom{"a"},
			Body:  Variable{0},
		}
		require.ErrorIs(t, expr.HasType(ctx, B), ErrInvalidType)
	})

	t.Run("body type mismatch", func(t *testing.T) {
		expr := Let{
			Value: Atom{"a"},
			Body:  Variable{0},
		}
		require.ErrorIs(t, expr.HasType(ctx, B), ErrInvalidType)
	})

	t.Run("unused ill-typed let still errors", func(t *testing.T) {
		expr := Let{
			Value: Atom{"unknown"},
			Body:  Atom{"a"},
		}
		require.ErrorIs(t, expr.HasType(ctx, A), ErrUndefinedGlobal)
	})
}

func TestLetHelpersAndSubstitution(t *testing.T) {
	A := Atom{"A"}
	B := Atom{"B"}

	untyped := Let{Value: Variable{0}, Body: App{Variable{0}, Variable{1}}}
	typed := Let{Type: A, Value: Variable{0}, Body: App{Variable{0}, Variable{1}}}

	require.Equal(t, "let = #0; #0 #1", untyped.String())
	require.Equal(t, "let : A = #0; #0 #1", typed.String())
	require.Equal(t, "(let = #0; #0 #1) A", App{untyped, A}.String())
	require.Equal(t, "A (let = #0; #0 #1)", App{A, untyped}.String())

	require.True(t, untyped.Equals(Let{Value: Variable{0}, Body: App{Variable{0}, Variable{1}}}))
	require.False(t, untyped.Equals(typed))
	require.False(t, typed.Equals(Let{Type: B, Value: Variable{0}, Body: App{Variable{0}, Variable{1}}}))
	require.True(t, typed.Equals(Let{Type: A, Value: Variable{0}, Body: App{Variable{0}, Variable{1}}}))

	// shift: Value & Type shift at cutoff 0, Body shifts at cutoff 1 (preserving bound #0)
	shifted := shift(2, 0, Let{
		Type:  App{Atom{"P"}, Variable{0}},
		Value: Variable{0},
		Body:  App{Variable{0}, Variable{1}},
	})
	wantShifted := Let{
		Type:  App{Atom{"P"}, Variable{2}},
		Value: Variable{2},
		Body:  App{Variable{0}, Variable{3}},
	}
	require.True(t, wantShifted.Equals(shifted), "expected %v, got %v", wantShifted, shifted)

	// subst: target 0 replaces outer #0 in Type/Value and #1 in Body (shifting replacement in Body)
	subbed := subst(0, Variable{5}, Let{
		Type:  App{Atom{"P"}, Variable{0}},
		Value: Variable{0},
		Body:  App{Variable{0}, Variable{1}},
	})
	wantSubbed := Let{
		Type:  App{Atom{"P"}, Variable{5}},
		Value: Variable{5},
		Body:  App{Variable{0}, Variable{6}},
	}
	require.True(t, wantSubbed.Equals(subbed), "expected %v, got %v", wantSubbed, subbed)

	// usesVar: #0 in Body is bound by Let, so outer target 0 is NOT used by Body's #0
	require.False(t, usesVar(0, Let{Value: A, Body: Variable{0}}))
	require.True(t, usesVar(0, Let{Value: Variable{0}, Body: A}))
	require.True(t, usesVar(0, Let{Value: A, Body: Variable{1}}))
	require.True(t, usesVar(0, Let{Type: Variable{0}, Value: A, Body: A}))

	// MapSubExprs does not call fn on nil Type
	calls := 0
	untyped.MapSubExprs(func(e Expr) Expr {
		require.NotNil(t, e)
		calls++
		return e
	})
	require.Equal(t, 2, calls)
}
