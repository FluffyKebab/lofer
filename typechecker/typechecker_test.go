package typechecker

import (
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestValidFOLProofs(t *testing.T) {
	A := Atom{"A"}
	D := Atom{"D"}
	P := Atom{"P"}
	Q := Atom{"Q"}
	S := Atom{"S"}
	R := Atom{"R"}
	c := Atom{"c"}
	F := False{}

	v0 := Variable{0}
	v1 := Variable{1}
	v2 := Variable{2}
	v3 := Variable{3}

	not := func(x Expr) Expr { return Pi{x, F} }
	imp := func(a, b Expr) Expr { return Pi{a, shift(1, 0, b)} }
	and := func(a, b Expr) Expr { return Sigma{a, shift(1, 0, b)} }
	forall := func(dom, body Expr) Expr { return Pi{dom, body} }
	exists := func(dom, body Expr) Expr { return Sigma{dom, body} }

	// ∀x : D. P(x) -> Q(x)
	allPQ := forall(D, imp(App{P, v0}, App{Q, v0}))

	baseCtx := func() *Context {
		return EmptyContext().
			AddGlobal("A", Type{}).
			AddGlobal("D", Type{}).
			AddGlobal("P", Pi{D, Type{}}).
			AddGlobal("Q", Pi{D, Type{}}).
			AddGlobal("S", Pi{D, Type{}}).
			AddGlobal("R", Pi{D, Pi{D, Type{}}}).
			AddGlobal("c", D).
			AddGlobal("pc", App{P, c}).
			AddGlobal("allPQ", allPQ)
	}

	tests := []struct {
		name    string
		proof   Expr
		theorem Expr
	}{
		{
			name:    "dependent Pi formation: ∀x:D. P(x) -> Q(x) : Universe",
			proof:   allPQ,
			theorem: Type{},
		},
		{
			name:    "dependent Sigma formation: ∃x:D. P(x) : Universe",
			proof:   exists(D, App{P, v0}),
			theorem: Type{},
		},
		{
			name:    "nested dependent formation: ∀x:D. ∃y:D. R(x, y) : Universe",
			proof:   forall(D, exists(D, App{App{R, v1}, v0})),
			theorem: Type{},
		},
		{
			name:    "Socrates syllogism (from globals): allPQ c pc : Q(c)",
			proof:   App{App{Atom{"allPQ"}, c}, Atom{"pc"}},
			theorem: App{Q, c},
		},
		{
			name:    "Socrates syllogism (closed): (∀x:D. P(x) -> Q(x)) -> P(c) -> Q(c)",
			proof:   Lambda{Lambda{App{App{v1, c}, v0}}},
			theorem: imp(allPQ, imp(App{P, c}, App{Q, c})),
		},
		{
			name:    "universal elimination: (∀x:D. P(x)) -> P(c)",
			proof:   Lambda{App{v0, c}},
			theorem: imp(forall(D, App{P, v0}), App{P, c}),
		},
		{
			name:    "existential introduction (witness): P(c) -> ∃x:D. P(x)",
			proof:   Lambda{Pair{c, v0}},
			theorem: imp(App{P, c}, exists(D, App{P, v0})),
		},
		{
			name:    "dependent pair from global witness: (c, pc) : ∃x:D. P(x)",
			proof:   Pair{c, Atom{"pc"}},
			theorem: exists(D, App{P, v0}),
		},
		{
			name:    "existential elimination: (∃x:D. P(x)) -> (∀x:D. P(x) -> A) -> A",
			proof:   Lambda{Lambda{App{App{v0, Fst{v1}}, Snd{v1}}}},
			theorem: imp(exists(D, App{P, v0}), imp(forall(D, imp(App{P, v0}, A)), A)),
		},
		{
			name:    "dependent currying: ((∃x:D. P(x)) -> A) -> (∀x:D. P(x) -> A)",
			proof:   Lambda{Lambda{Lambda{App{v2, Pair{v1, v0}}}}},
			theorem: imp(imp(exists(D, App{P, v0}), A), forall(D, imp(App{P, v0}, A))),
		},
		{
			name:    "universal syllogism: (∀x:D. P(x) -> Q(x)) -> (∀x:D. Q(x) -> S(x)) -> (∀x:D. P(x) -> S(x))",
			proof:   Lambda{Lambda{Lambda{Lambda{App{App{v2, v1}, App{App{v3, v1}, v0}}}}}},
			theorem: imp(allPQ, imp(forall(D, imp(App{Q, v0}, App{S, v0})), forall(D, imp(App{P, v0}, App{S, v0})))),
		},
		{
			name:    "universal applied to existential: (∀x:D. P(x) -> Q(x)) -> (∃x:D. P(x)) -> (∃x:D. Q(x))",
			proof:   Lambda{Lambda{Pair{Fst{v0}, App{App{v1, Fst{v0}}, Snd{v0}}}}},
			theorem: imp(allPQ, imp(exists(D, App{P, v0}), exists(D, App{Q, v0}))),
		},
		{
			name:    "universal distributes over conjunction (→): (∀x:D. P(x) × Q(x)) -> (∀x:D. P(x)) × (∀x:D. Q(x))",
			proof:   Lambda{Pair{Lambda{Fst{App{v1, v0}}}, Lambda{Snd{App{v1, v0}}}}},
			theorem: imp(forall(D, and(App{P, v0}, App{Q, v0})), and(forall(D, App{P, v0}), forall(D, App{Q, v0}))),
		},
		{
			name:    "universal distributes over conjunction (←): (∀x:D. P(x)) × (∀x:D. Q(x)) -> (∀x:D. P(x) × Q(x))",
			proof:   Lambda{Lambda{Pair{App{Fst{v1}, v0}, App{Snd{v1}, v0}}}},
			theorem: imp(and(forall(D, App{P, v0}), forall(D, App{Q, v0})), forall(D, and(App{P, v0}, App{Q, v0}))),
		},
		{
			name:    "existential distributes over disjunction (→): (∃x:D. P(x) + Q(x)) -> (∃x:D. P(x)) + (∃x:D. Q(x))",
			proof:   Lambda{Case{Snd{v0}, Lambda{Inl{Pair{Fst{v1}, v0}}}, Lambda{Inr{Pair{Fst{v1}, v0}}}}},
			theorem: imp(exists(D, Sum{App{P, v0}, App{Q, v0}}), Sum{exists(D, App{P, v0}), exists(D, App{Q, v0})}),
		},
		{
			name:    "existential distributes over disjunction (←): (∃x:D. P(x)) + (∃x:D. Q(x)) -> (∃x:D. P(x) + Q(x))",
			proof:   Lambda{Case{v0, Lambda{Pair{Fst{v0}, Inl{Snd{v0}}}}, Lambda{Pair{Fst{v0}, Inr{Snd{v0}}}}}},
			theorem: imp(Sum{exists(D, App{P, v0}), exists(D, App{Q, v0})}, exists(D, Sum{App{P, v0}, App{Q, v0}})),
		},
		{
			name:    "existential of conjunction splits: (∃x:D. P(x) × Q(x)) -> (∃x:D. P(x)) × (∃x:D. Q(x))",
			proof:   Lambda{Pair{Pair{Fst{v0}, Fst{Snd{v0}}}, Pair{Fst{v0}, Snd{Snd{v0}}}}},
			theorem: imp(exists(D, and(App{P, v0}, App{Q, v0})), and(exists(D, App{P, v0}), exists(D, App{Q, v0}))),
		},
		{
			name:    "swap nested universals: (∀x:D. ∀y:D. R(x, y)) -> (∀y:D. ∀x:D. R(x, y))",
			proof:   Lambda{Lambda{Lambda{App{App{v2, v0}, v1}}}},
			theorem: imp(forall(D, forall(D, App{App{R, v1}, v0})), forall(D, forall(D, App{App{R, v0}, v1}))),
		},
		{
			name:    "swap nested existentials: (∃x:D. ∃y:D. R(x, y)) -> (∃y:D. ∃x:D. R(x, y))",
			proof:   Lambda{Pair{Fst{Snd{v0}}, Pair{Fst{v0}, Snd{Snd{v0}}}}},
			theorem: imp(exists(D, exists(D, App{App{R, v1}, v0})), exists(D, exists(D, App{App{R, v0}, v1}))),
		},
		{
			name:    "quantifier shift (∃∀ -> ∀∃): (∃x:D. ∀y:D. R(x, y)) -> (∀y:D. ∃x:D. R(x, y))",
			proof:   Lambda{Lambda{Pair{Fst{v1}, App{Snd{v1}, v0}}}},
			theorem: imp(exists(D, forall(D, App{App{R, v1}, v0})), forall(D, exists(D, App{App{R, v0}, v1}))),
		},
		{
			name:    "FOL de Morgan (¬∃ -> ∀¬): ¬(∃x:D. P(x)) -> (∀x:D. ¬P(x))",
			proof:   Lambda{Lambda{Lambda{App{v2, Pair{v1, v0}}}}},
			theorem: imp(not(exists(D, App{P, v0})), forall(D, not(App{P, v0}))),
		},
		{
			name:    "FOL de Morgan (∀¬ -> ¬∃): (∀x:D. ¬P(x)) -> ¬(∃x:D. P(x))",
			proof:   Lambda{Lambda{App{App{v1, Fst{v0}}, Snd{v0}}}},
			theorem: imp(forall(D, not(App{P, v0})), not(exists(D, App{P, v0}))),
		},
		{
			name:    "FOL de Morgan (∃¬ -> ¬∀): (∃x:D. ¬P(x)) -> ¬(∀x:D. P(x))",
			proof:   Lambda{Lambda{App{Snd{v1}, App{v0, Fst{v1}}}}},
			theorem: imp(exists(D, not(App{P, v0})), not(forall(D, App{P, v0}))),
		},
		{
			name:    "Frobenius reciprocity (→): (∃x:D. A × P(x)) -> A × (∃x:D. P(x))",
			proof:   Lambda{Pair{Fst{Snd{v0}}, Pair{Fst{v0}, Snd{Snd{v0}}}}},
			theorem: imp(exists(D, and(A, App{P, v0})), and(A, exists(D, App{P, v0}))),
		},
		{
			name:    "Frobenius reciprocity (←): A × (∃x:D. P(x)) -> (∃x:D. A × P(x))",
			proof:   Lambda{Pair{Fst{Snd{v0}}, Pair{Fst{v0}, Snd{Snd{v0}}}}},
			theorem: imp(and(A, exists(D, App{P, v0})), exists(D, and(A, App{P, v0}))),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.NoError(t, tt.proof.HasType(baseCtx(), tt.theorem))
		})
	}
}

func TestInvalidFOLProofs(t *testing.T) {
	D := Atom{"D"}
	P := Atom{"P"}
	Q := Atom{"Q"}
	R := Atom{"R"}
	c := Atom{"c"}
	d := Atom{"d"}

	v0 := Variable{0}
	v1 := Variable{1}
	v2 := Variable{2}

	imp := func(a, b Expr) Expr { return Pi{a, shift(1, 0, b)} }
	and := func(a, b Expr) Expr { return Sigma{a, shift(1, 0, b)} }
	forall := func(dom, body Expr) Expr { return Pi{dom, body} }
	exists := func(dom, body Expr) Expr { return Sigma{dom, body} }

	allPQ := forall(D, imp(App{P, v0}, App{Q, v0}))

	baseCtx := func() *Context {
		return EmptyContext().
			AddGlobal("D", Type{}).
			AddGlobal("P", Pi{D, Type{}}).
			AddGlobal("Q", Pi{D, Type{}}).
			AddGlobal("R", Pi{D, Pi{D, Type{}}}).
			AddGlobal("c", D).
			AddGlobal("d", D).
			AddGlobal("pc", App{P, c}).
			AddGlobal("allPQ", allPQ)
	}

	tests := []struct {
		name    string
		proof   Expr
		theorem Expr
		wantErr error
	}{
		{
			name:    "dependent pair with mismatched witness: (d, pc) is not ∃x:D. P(x)",
			proof:   Pair{d, Atom{"pc"}},
			theorem: exists(D, App{P, v0}),
			wantErr: ErrInvalidType,
		},
		{
			name:    "universal instantiation with mismatched proof: allPQ d pc",
			proof:   App{App{Atom{"allPQ"}, d}, Atom{"pc"}},
			theorem: App{Q, d},
			wantErr: ErrInvalidType,
		},
		{
			name:    "cannot derive ∀x:D. P(x) from ∃x:D. P(x)",
			proof:   Lambda{Lambda{Snd{v1}}},
			theorem: imp(exists(D, App{P, v0}), forall(D, App{P, v0})),
			wantErr: ErrInvalidType,
		},
		{
			name:    "cannot derive ∃∀ from ∀∃",
			proof:   Lambda{Pair{c, Lambda{Snd{App{v1, v0}}}}},
			theorem: imp(forall(D, exists(D, App{App{R, v0}, v1})), exists(D, forall(D, App{App{R, v1}, v0}))),
			wantErr: ErrInvalidType,
		},
		{
			name:    "cannot combine unrelated existentials: (∃x. P(x)) × (∃x. Q(x)) -> ∃x. P(x) × Q(x)",
			proof:   Lambda{Pair{Fst{Fst{v0}}, Pair{Snd{Fst{v0}}, Snd{Snd{v0}}}}},
			theorem: imp(and(exists(D, App{P, v0}), exists(D, App{Q, v0})), exists(D, and(App{P, v0}, App{Q, v0}))),
			wantErr: ErrInvalidType,
		},
		{
			name:    "cannot swap non-symmetric relation arguments",
			proof:   Lambda{Lambda{Lambda{App{App{v2, v0}, v1}}}},
			theorem: imp(forall(D, forall(D, App{App{R, v1}, v0})), forall(D, forall(D, App{App{R, v1}, v0}))),
			wantErr: ErrInvalidType,
		},
		{
			name:    "dependent Pi with unbound variable in codomain",
			proof:   forall(D, App{P, v1}),
			theorem: Type{},
			wantErr: ErrUnboundVariable,
		},
		{
			name:    "dependent Sigma with unbound variable in second type",
			proof:   exists(D, App{P, v1}),
			theorem: Type{},
			wantErr: ErrUnboundVariable,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.proof.HasType(baseCtx(), tt.theorem)
			require.Error(t, err)
			require.ErrorIs(t, err, tt.wantErr)
		})
	}
}

func TestValidIPLProofs(t *testing.T) {
	A := Atom{"A"}
	B := Atom{"B"}
	C := Atom{"C"}
	F := False{}
	not := func(x Expr) Expr { return Pi{x, F} }

	baseCtx := func() *Context {
		return EmptyContext().
			AddGlobal("A", Type{}).
			AddGlobal("B", Type{}).
			AddGlobal("C", Type{}).
			AddGlobal("a", A).
			AddGlobal("b", B).
			AddGlobal("f", Pi{A, B}).
			AddGlobal("g", Pi{B, C}).
			AddGlobal("bot", F).
			AddGlobal("notA", not(A)).
			AddGlobal("p", Sigma{A, B}).
			AddGlobal("s", Sum{A, B})
	}

	tests := []struct {
		name    string
		proof   Expr
		theorem Expr
	}{
		{
			name:    "identity (I combinator): A -> A",
			proof:   Lambda{Variable{0}},
			theorem: Pi{A, A},
		},
		{
			name:    "constant / weakening (K combinator): A -> B -> A",
			proof:   Lambda{Lambda{Variable{1}}},
			theorem: Pi{A, Pi{B, A}},
		},
		{
			name:    "second projection (K* combinator): A -> B -> B",
			proof:   Lambda{Lambda{Variable{0}}},
			theorem: Pi{A, Pi{B, B}},
		},
		{
			name:    "curried modus ponens: A -> (A -> B) -> B",
			proof:   Lambda{Lambda{App{Variable{0}, Variable{1}}}},
			theorem: Pi{A, Pi{Pi{A, B}, B}},
		},
		{
			name:    "function application: (A -> B) -> A -> B",
			proof:   Lambda{Lambda{App{Variable{1}, Variable{0}}}},
			theorem: Pi{Pi{A, B}, Pi{A, B}},
		},
		{
			name:    "composition / hypothetical syllogism (B combinator): (A -> B) -> (B -> C) -> A -> C",
			proof:   Lambda{Lambda{Lambda{App{Variable{1}, App{Variable{2}, Variable{0}}}}}},
			theorem: Pi{Pi{A, B}, Pi{Pi{B, C}, Pi{A, C}}},
		},
		{
			name:    "distribution of implication (S combinator): (A -> B -> C) -> (A -> B) -> A -> C",
			proof:   Lambda{Lambda{Lambda{App{App{Variable{2}, Variable{0}}, App{Variable{1}, Variable{0}}}}}},
			theorem: Pi{Pi{A, Pi{B, C}}, Pi{Pi{A, B}, Pi{A, C}}},
		},
		{
			name:    "flip arguments (C combinator): (A -> B -> C) -> B -> A -> C",
			proof:   Lambda{Lambda{Lambda{App{App{Variable{2}, Variable{0}}, Variable{1}}}}},
			theorem: Pi{Pi{A, Pi{B, C}}, Pi{B, Pi{A, C}}},
		},
		{
			name:    "contraction (W combinator): (A -> A -> B) -> A -> B",
			proof:   Lambda{Lambda{App{App{Variable{1}, Variable{0}}, Variable{0}}}},
			theorem: Pi{Pi{A, Pi{A, B}}, Pi{A, B}},
		},
		{
			name:    "contraposition: (A -> B) -> ¬B -> ¬A",
			proof:   Lambda{Lambda{Lambda{App{Variable{1}, App{Variable{2}, Variable{0}}}}}},
			theorem: Pi{Pi{A, B}, Pi{not(B), not(A)}},
		},
		{
			name:    "double negation introduction: A -> ¬¬A",
			proof:   Lambda{Lambda{App{Variable{0}, Variable{1}}}},
			theorem: Pi{A, not(not(A))},
		},
		{
			name:    "triple negation elimination: ¬¬¬A -> ¬A",
			proof:   Lambda{Lambda{App{Variable{1}, Lambda{App{Variable{0}, Variable{1}}}}}},
			theorem: Pi{not(not(not(A))), not(A)},
		},
		{
			name:    "higher-order application: ((A -> B) -> C) -> (A -> B) -> C",
			proof:   Lambda{Lambda{App{Variable{1}, Variable{0}}}},
			theorem: Pi{Pi{Pi{A, B}, C}, Pi{Pi{A, B}, C}},
		},
		{
			name:    "curried partial application: (A -> B -> C) -> A -> (B -> C)",
			proof:   Lambda{Lambda{App{Variable{1}, Variable{0}}}},
			theorem: Pi{Pi{A, Pi{B, C}}, Pi{A, Pi{B, C}}},
		},
		{
			name:    "church numeral 0: (A -> A) -> A -> A",
			proof:   Lambda{Lambda{Variable{0}}},
			theorem: Pi{Pi{A, A}, Pi{A, A}},
		},
		{
			name:    "church numeral 1: (A -> A) -> A -> A",
			proof:   Lambda{Lambda{App{Variable{1}, Variable{0}}}},
			theorem: Pi{Pi{A, A}, Pi{A, A}},
		},
		{
			name:    "church numeral 2: (A -> A) -> A -> A",
			proof:   Lambda{Lambda{App{Variable{1}, App{Variable{1}, Variable{0}}}}},
			theorem: Pi{Pi{A, A}, Pi{A, A}},
		},
		{
			name:    "church numeral 3: (A -> A) -> A -> A",
			proof:   Lambda{Lambda{App{Variable{1}, App{Variable{1}, App{Variable{1}, Variable{0}}}}}},
			theorem: Pi{Pi{A, A}, Pi{A, A}},
		},
		{
			name:    "church boolean true: A -> A -> A",
			proof:   Lambda{Lambda{Variable{1}}},
			theorem: Pi{A, Pi{A, A}},
		},
		{
			name:    "church boolean false: A -> A -> A",
			proof:   Lambda{Lambda{Variable{0}}},
			theorem: Pi{A, Pi{A, A}},
		},
		{
			name:    "global atom satisfies its declared type",
			proof:   Atom{"a"},
			theorem: A,
		},
		{
			name:    "proof using global argument: (A -> B) -> B",
			proof:   Lambda{App{Variable{0}, Atom{"a"}}},
			theorem: Pi{Pi{A, B}, B},
		},
		{
			name:    "proof composing global functions: A -> C",
			proof:   Lambda{App{Atom{"g"}, App{Atom{"f"}, Variable{0}}}},
			theorem: Pi{A, C},
		},
		{
			name:    "proof returning global constant: A -> B",
			proof:   Lambda{Atom{"b"}},
			theorem: Pi{A, B},
		},
		{
			name:    "direct global function application",
			proof:   App{Atom{"g"}, App{Atom{"f"}, Atom{"a"}}},
			theorem: C,
		},
		{
			name:    "universe has type Universe",
			proof:   Type{},
			theorem: Type{},
		},
		{
			name:    "false has type Universe",
			proof:   False{},
			theorem: Type{},
		},
		{
			name:    "type atom has type Universe",
			proof:   A,
			theorem: Type{},
		},
		{
			name:    "pi type has type Universe",
			proof:   Pi{A, Pi{B, C}},
			theorem: Type{},
		},
		{
			name:    "ex falso quodlibet: False -> A",
			proof:   Lambda{Absurd{Variable{0}}},
			theorem: Pi{F, A},
		},
		{
			name:    "ex falso to Pi type: False -> (A -> B)",
			proof:   Lambda{Absurd{Variable{0}}},
			theorem: Pi{F, Pi{A, B}},
		},
		{
			name:    "ex falso to False: False -> False",
			proof:   Lambda{Absurd{Variable{0}}},
			theorem: Pi{F, F},
		},
		{
			name:    "principle of explosion: A -> ¬A -> B",
			proof:   Lambda{Lambda{Absurd{App{Variable{0}, Variable{1}}}}},
			theorem: Pi{A, Pi{not(A), B}},
		},
		{
			name:    "principle of explosion (swapped): ¬A -> A -> B",
			proof:   Lambda{Lambda{Absurd{App{Variable{1}, Variable{0}}}}},
			theorem: Pi{not(A), Pi{A, B}},
		},
		{
			name:    "nested absurd: False -> A",
			proof:   Lambda{Absurd{Absurd{Variable{0}}}},
			theorem: Pi{F, A},
		},
		{
			name:    "absurd from global False",
			proof:   Absurd{Atom{"bot"}},
			theorem: A,
		},
		{
			name:    "absurd as application argument",
			proof:   App{Atom{"f"}, Absurd{Atom{"bot"}}},
			theorem: B,
		},
		{
			name:    "absurd from global contradiction",
			proof:   Absurd{App{Atom{"notA"}, Atom{"a"}}},
			theorem: B,
		},
		{
			name:    "sigma formation: A × B : Universe",
			proof:   Sigma{A, B},
			theorem: Type{},
		},
		{
			name:    "nested sigma formation: (A × B) × C : Universe",
			proof:   Sigma{Sigma{A, B}, C},
			theorem: Type{},
		},
		{
			name:    "conjunction introduction: A -> B -> A × B",
			proof:   Lambda{Lambda{Pair{Variable{1}, Variable{0}}}},
			theorem: Pi{A, Pi{B, Sigma{A, B}}},
		},
		{
			name:    "conjunction elimination left: A × B -> A",
			proof:   Lambda{Fst{Variable{0}}},
			theorem: Pi{Sigma{A, B}, A},
		},
		{
			name:    "conjunction elimination right: A × B -> B",
			proof:   Lambda{Snd{Variable{0}}},
			theorem: Pi{Sigma{A, B}, B},
		},
		{
			name:    "modus ponens via conjunction: (A -> B) × A -> B",
			proof:   Lambda{App{Fst{Variable{0}}, Snd{Variable{0}}}},
			theorem: Pi{Sigma{Pi{A, B}, A}, B},
		},
		{
			name:    "conjunction commutativity: A × B -> B × A",
			proof:   Lambda{Pair{Snd{Variable{0}}, Fst{Variable{0}}}},
			theorem: Pi{Sigma{A, B}, Sigma{B, A}},
		},
		{
			name:    "conjunction associativity left-to-right: (A × B) × C -> A × (B × C)",
			proof:   Lambda{Pair{Fst{Fst{Variable{0}}}, Pair{Snd{Fst{Variable{0}}}, Snd{Variable{0}}}}},
			theorem: Pi{Sigma{Sigma{A, B}, C}, Sigma{A, Sigma{B, C}}},
		},
		{
			name:    "conjunction associativity right-to-left: A × (B × C) -> (A × B) × C",
			proof:   Lambda{Pair{Pair{Fst{Variable{0}}, Fst{Snd{Variable{0}}}}, Snd{Snd{Variable{0}}}}},
			theorem: Pi{Sigma{A, Sigma{B, C}}, Sigma{Sigma{A, B}, C}},
		},
		{
			name:    "conjunction idempotence (duplication): A -> A × A",
			proof:   Lambda{Pair{Variable{0}, Variable{0}}},
			theorem: Pi{A, Sigma{A, A}},
		},
		{
			name:    "conjunction idempotence (projection): A × A -> A",
			proof:   Lambda{Fst{Variable{0}}},
			theorem: Pi{Sigma{A, A}, A},
		},
		{
			name:    "currying (exportation): (A × B -> C) -> A -> B -> C",
			proof:   Lambda{Lambda{Lambda{App{Variable{2}, Pair{Variable{1}, Variable{0}}}}}},
			theorem: Pi{Pi{Sigma{A, B}, C}, Pi{A, Pi{B, C}}},
		},
		{
			name:    "uncurrying (importation): (A -> B -> C) -> A × B -> C",
			proof:   Lambda{Lambda{App{App{Variable{1}, Fst{Variable{0}}}, Snd{Variable{0}}}}},
			theorem: Pi{Pi{A, Pi{B, C}}, Pi{Sigma{A, B}, C}},
		},
		{
			name:    "implication distributes over conjunction: (A -> B × C) -> (A -> B) × (A -> C)",
			proof:   Lambda{Pair{Lambda{Fst{App{Variable{1}, Variable{0}}}}, Lambda{Snd{App{Variable{1}, Variable{0}}}}}},
			theorem: Pi{Pi{A, Sigma{B, C}}, Sigma{Pi{A, B}, Pi{A, C}}},
		},
		{
			name:    "conjunction of implications: (A -> B) × (A -> C) -> A -> B × C",
			proof:   Lambda{Lambda{Pair{App{Fst{Variable{1}}, Variable{0}}, App{Snd{Variable{1}}, Variable{0}}}}},
			theorem: Pi{Sigma{Pi{A, B}, Pi{A, C}}, Pi{A, Sigma{B, C}}},
		},
		{
			name:    "conjunction monotonicity: (A -> B) -> (B -> C) -> A × B -> B × C",
			proof:   Lambda{Lambda{Lambda{Pair{App{Variable{2}, Fst{Variable{0}}}, App{Variable{1}, Snd{Variable{0}}}}}}},
			theorem: Pi{Pi{A, B}, Pi{Pi{B, C}, Pi{Sigma{A, B}, Sigma{B, C}}}},
		},
		{
			name:    "non-contradiction: ¬(A × ¬A)",
			proof:   Lambda{App{Snd{Variable{0}}, Fst{Variable{0}}}},
			theorem: not(Sigma{A, not(A)}),
		},
		{
			name:    "explosion from conjunctive contradiction: A × ¬A -> B",
			proof:   Lambda{Absurd{App{Snd{Variable{0}}, Fst{Variable{0}}}}},
			theorem: Pi{Sigma{A, not(A)}, B},
		},
		{
			name:    "de Morgan weakening left: ¬A -> ¬(A × B)",
			proof:   Lambda{Lambda{App{Variable{1}, Fst{Variable{0}}}}},
			theorem: Pi{not(A), not(Sigma{A, B})},
		},
		{
			name:    "de Morgan weakening right: ¬B -> ¬(A × B)",
			proof:   Lambda{Lambda{App{Variable{1}, Snd{Variable{0}}}}},
			theorem: Pi{not(B), not(Sigma{A, B})},
		},
		{
			name:    "pair of negations implies negated conjunction: ¬A × ¬B -> ¬(A × B)",
			proof:   Lambda{Lambda{App{Fst{Variable{1}}, Fst{Variable{0}}}}},
			theorem: Pi{Sigma{not(A), not(B)}, not(Sigma{A, B})},
		},
		{
			name:    "pair of global atoms",
			proof:   Pair{Atom{"a"}, Atom{"b"}},
			theorem: Sigma{A, B},
		},
		{
			name:    "projections of global pair",
			proof:   Pair{Snd{Atom{"p"}}, Fst{Atom{"p"}}},
			theorem: Sigma{B, A},
		},
		{
			name:    "sum formation: A + B : Universe",
			proof:   Sum{A, B},
			theorem: Type{},
		},
		{
			name:    "disjunction introduction left: A -> A + B",
			proof:   Lambda{Inl{Variable{0}}},
			theorem: Pi{A, Sum{A, B}},
		},
		{
			name:    "disjunction introduction right: B -> A + B",
			proof:   Lambda{Inr{Variable{0}}},
			theorem: Pi{B, Sum{A, B}},
		},
		{
			name:    "disjunction elimination: (A -> C) -> (B -> C) -> (A + B) -> C",
			proof:   Lambda{Lambda{Lambda{Case{Variable{0}, Variable{2}, Variable{1}}}}},
			theorem: Pi{Pi{A, C}, Pi{Pi{B, C}, Pi{Sum{A, B}, C}}},
		},
		{
			name:    "disjunction commutativity: A + B -> B + A",
			proof:   Lambda{Case{Variable{0}, Lambda{Inr{Variable{0}}}, Lambda{Inl{Variable{0}}}}},
			theorem: Pi{Sum{A, B}, Sum{B, A}},
		},
		{
			name:    "disjunction associativity left-to-right: (A + B) + C -> A + (B + C)",
			proof:   Lambda{Case{Variable{0}, Lambda{Case{Variable{0}, Lambda{Inl{Variable{0}}}, Lambda{Inr{Inl{Variable{0}}}}}}, Lambda{Inr{Inr{Variable{0}}}}}},
			theorem: Pi{Sum{Sum{A, B}, C}, Sum{A, Sum{B, C}}},
		},
		{
			name:    "disjunction associativity right-to-left: A + (B + C) -> (A + B) + C",
			proof:   Lambda{Case{Variable{0}, Lambda{Inl{Inl{Variable{0}}}}, Lambda{Case{Variable{0}, Lambda{Inl{Inr{Variable{0}}}}, Lambda{Inr{Variable{0}}}}}}},
			theorem: Pi{Sum{A, Sum{B, C}}, Sum{Sum{A, B}, C}},
		},
		{
			name:    "disjunction idempotence: A + A -> A",
			proof:   Lambda{Case{Variable{0}, Lambda{Variable{0}}, Lambda{Variable{0}}}},
			theorem: Pi{Sum{A, A}, A},
		},
		{
			name:    "disjunction unit right: A + False -> A",
			proof:   Lambda{Case{Variable{0}, Lambda{Variable{0}}, Lambda{Absurd{Variable{0}}}}},
			theorem: Pi{Sum{A, F}, A},
		},
		{
			name:    "disjunction unit left: False + A -> A",
			proof:   Lambda{Case{Variable{0}, Lambda{Absurd{Variable{0}}}, Lambda{Variable{0}}}},
			theorem: Pi{Sum{F, A}, A},
		},
		{
			name:    "disjunctive syllogism: (A + B) -> ¬A -> B",
			proof:   Lambda{Lambda{Case{Variable{1}, Lambda{Absurd{App{Variable{1}, Variable{0}}}}, Lambda{Variable{0}}}}},
			theorem: Pi{Sum{A, B}, Pi{not(A), B}},
		},
		{
			name:    "conjunction distributes over disjunction: A × (B + C) -> (A × B) + (A × C)",
			proof:   Lambda{Case{Snd{Variable{0}}, Lambda{Inl{Pair{Fst{Variable{1}}, Variable{0}}}}, Lambda{Inr{Pair{Fst{Variable{1}}, Variable{0}}}}}},
			theorem: Pi{Sigma{A, Sum{B, C}}, Sum{Sigma{A, B}, Sigma{A, C}}},
		},
		{
			name:    "disjunction of conjunctions factors: (A × B) + (A × C) -> A × (B + C)",
			proof:   Lambda{Case{Variable{0}, Lambda{Pair{Fst{Variable{0}}, Inl{Snd{Variable{0}}}}}, Lambda{Pair{Fst{Variable{0}}, Inr{Snd{Variable{0}}}}}}},
			theorem: Pi{Sum{Sigma{A, B}, Sigma{A, C}}, Sigma{A, Sum{B, C}}},
		},
		{
			name:    "de Morgan: ¬A × ¬B -> ¬(A + B)",
			proof:   Lambda{Lambda{Case{Variable{0}, Fst{Variable{1}}, Snd{Variable{1}}}}},
			theorem: Pi{Sigma{not(A), not(B)}, not(Sum{A, B})},
		},
		{
			name:    "de Morgan: ¬(A + B) -> ¬A × ¬B",
			proof:   Lambda{Pair{Lambda{App{Variable{1}, Inl{Variable{0}}}}, Lambda{App{Variable{1}, Inr{Variable{0}}}}}},
			theorem: Pi{not(Sum{A, B}), Sigma{not(A), not(B)}},
		},
		{
			name:    "de Morgan: ¬A + ¬B -> ¬(A × B)",
			proof:   Lambda{Lambda{Case{Variable{1}, Lambda{App{Variable{0}, Fst{Variable{1}}}}, Lambda{App{Variable{0}, Snd{Variable{1}}}}}}},
			theorem: Pi{Sum{not(A), not(B)}, not(Sigma{A, B})},
		},
		{
			name:    "case on global sum with global branches",
			proof:   Case{Atom{"s"}, Atom{"f"}, Lambda{Variable{0}}},
			theorem: B,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.NoError(t, tt.proof.HasType(baseCtx(), tt.theorem))
		})
	}
}

func TestInvalidIPLProofs(t *testing.T) {
	A := Atom{"A"}
	B := Atom{"B"}
	C := Atom{"C"}
	F := False{}
	not := func(x Expr) Expr { return Pi{x, F} }

	baseCtx := func() *Context {
		return EmptyContext().
			AddGlobal("A", Type{}).
			AddGlobal("B", Type{}).
			AddGlobal("C", Type{}).
			AddGlobal("a", A).
			AddGlobal("b", B).
			AddGlobal("f", Pi{A, B}).
			AddGlobal("bot", F).
			AddGlobal("p", Sigma{A, B}).
			AddGlobal("s", Sum{A, B})
	}

	tests := []struct {
		name    string
		proof   Expr
		theorem Expr
		wantErr error
	}{
		{
			name:    "wrong variable returned for K: λ. λ. #0 against A -> B -> A",
			proof:   Lambda{Lambda{Variable{0}}},
			theorem: Pi{A, Pi{B, A}},
			wantErr: ErrInvalidType,
		},
		{
			name:    "wrong variable returned for K*: λ. λ. #1 against A -> B -> B",
			proof:   Lambda{Lambda{Variable{1}}},
			theorem: Pi{A, Pi{B, B}},
			wantErr: ErrInvalidType,
		},
		{
			name:    "argument type mismatch in application",
			proof:   Lambda{Lambda{App{Variable{0}, Variable{1}}}},
			theorem: Pi{B, Pi{Pi{A, C}, C}},
			wantErr: ErrInvalidType,
		},
		{
			name:    "swapped function and argument in application",
			proof:   Lambda{Lambda{App{Variable{1}, Variable{0}}}},
			theorem: Pi{A, Pi{Pi{A, B}, B}},
			wantErr: ErrNotPiType,
		},
		{
			name:    "over-applied function",
			proof:   Lambda{Lambda{Lambda{App{App{Variable{2}, Variable{1}}, Variable{0}}}}},
			theorem: Pi{Pi{A, B}, Pi{A, Pi{C, B}}},
			wantErr: ErrNotPiType,
		},
		{
			name:    "too few lambdas",
			proof:   Lambda{Variable{0}},
			theorem: Pi{A, Pi{B, A}},
			wantErr: ErrInvalidType,
		},
		{
			name:    "too many lambdas",
			proof:   Lambda{Lambda{Variable{0}}},
			theorem: Pi{A, A},
			wantErr: ErrNotPiType,
		},
		{
			name:    "returning False directly does not prove False -> A",
			proof:   Lambda{Variable{0}},
			theorem: Pi{F, A},
			wantErr: ErrInvalidType,
		},
		{
			name:    "cannot prove double negation elimination: ¬¬A -> A",
			proof:   Lambda{Variable{0}},
			theorem: Pi{not(not(A)), A},
			wantErr: ErrInvalidType,
		},
		{
			name:    "cannot prove A -> False",
			proof:   Lambda{Variable{0}},
			theorem: Pi{A, F},
			wantErr: ErrInvalidType,
		},
		{
			name:    "incomplete composition returns B instead of C",
			proof:   Lambda{Lambda{Lambda{App{Variable{2}, Variable{0}}}}},
			theorem: Pi{Pi{A, B}, Pi{Pi{B, C}, Pi{A, C}}},
			wantErr: ErrInvalidType,
		},
		{
			name:    "variable index exceeds binder depth",
			proof:   Lambda{Variable{1}},
			theorem: Pi{A, A},
			wantErr: ErrUnboundVariable,
		},
		{
			name:    "negative variable index",
			proof:   Lambda{Variable{-1}},
			theorem: Pi{A, A},
			wantErr: ErrUnboundVariable,
		},
		{
			name:    "undefined global inside proof",
			proof:   Lambda{App{Variable{0}, Atom{"missing"}}},
			theorem: Pi{Pi{A, B}, B},
			wantErr: ErrUndefinedGlobal,
		},
		{
			name:    "global atom checked against wrong type",
			proof:   Atom{"a"},
			theorem: B,
			wantErr: ErrInvalidType,
		},
		{
			name:    "unannotated lambda as application function cannot be inferred",
			proof:   App{Lambda{Variable{0}}, Atom{"a"}},
			theorem: A,
			wantErr: ErrCannotInfer,
		},
		{
			name:    "absurd with non-False proof",
			proof:   Lambda{Absurd{Variable{0}}},
			theorem: Pi{A, B},
			wantErr: ErrInvalidType,
		},
		{
			name:    "absurd checked against non-Universe target",
			proof:   Lambda{Absurd{Variable{0}}},
			theorem: Pi{F, Atom{"a"}},
			wantErr: ErrInvalidType,
		},
		{
			name:    "absurd checked against undefined target type",
			proof:   Absurd{Atom{"bot"}},
			theorem: Atom{"MissingType"},
			wantErr: ErrUndefinedGlobal,
		},
		{
			name:    "absurd with unbound variable in proof",
			proof:   Lambda{Absurd{Variable{1}}},
			theorem: Pi{F, A},
			wantErr: ErrUnboundVariable,
		},
		{
			name:    "absurd with lambda proof fails checking against False",
			proof:   Absurd{Lambda{Variable{0}}},
			theorem: A,
			wantErr: ErrNotPiType,
		},
		{
			name:    "wrong projection fst for A × B -> B",
			proof:   Lambda{Fst{Variable{0}}},
			theorem: Pi{Sigma{A, B}, B},
			wantErr: ErrInvalidType,
		},
		{
			name:    "wrong projection snd for A × B -> A",
			proof:   Lambda{Snd{Variable{0}}},
			theorem: Pi{Sigma{A, B}, A},
			wantErr: ErrInvalidType,
		},
		{
			name:    "unswapped pair does not prove commutativity A × B -> B × A",
			proof:   Lambda{Pair{Fst{Variable{0}}, Snd{Variable{0}}}},
			theorem: Pi{Sigma{A, B}, Sigma{B, A}},
			wantErr: ErrInvalidType,
		},
		{
			name:    "cannot derive A × B from A alone",
			proof:   Lambda{Pair{Variable{0}, Variable{0}}},
			theorem: Pi{A, Sigma{A, B}},
			wantErr: ErrInvalidType,
		},
		{
			name:    "pair checked against non-Sigma type",
			proof:   Lambda{Pair{Variable{0}, Variable{0}}},
			theorem: Pi{A, Pi{A, A}},
			wantErr: ErrNotSigmaType,
		},
		{
			name:    "fst on non-Sigma type",
			proof:   Lambda{Fst{Variable{0}}},
			theorem: Pi{A, A},
			wantErr: ErrNotSigmaType,
		},
		{
			name:    "snd on non-Sigma Pi type",
			proof:   Lambda{Snd{Variable{0}}},
			theorem: Pi{Pi{A, B}, B},
			wantErr: ErrNotSigmaType,
		},
		{
			name:    "fst on unannotated pair cannot be inferred",
			proof:   Lambda{Lambda{Fst{Pair{Variable{1}, Variable{0}}}}},
			theorem: Pi{A, Pi{B, A}},
			wantErr: ErrCannotInfer,
		},
		{
			name:    "sigma with non-Universe first type",
			proof:   Sigma{Atom{"a"}, B},
			theorem: Type{},
			wantErr: ErrInvalidType,
		},
		{
			name:    "sigma with non-Universe second type",
			proof:   Sigma{A, Atom{"b"}},
			theorem: Type{},
			wantErr: ErrInvalidType,
		},
		{
			name:    "fst on unbound variable",
			proof:   Lambda{Fst{Variable{1}}},
			theorem: Pi{Sigma{A, B}, A},
			wantErr: ErrUnboundVariable,
		},
		{
			name:    "snd on undefined global",
			proof:   Snd{Atom{"missing"}},
			theorem: B,
			wantErr: ErrUndefinedGlobal,
		},
		{
			name:    "global pair projection checked against wrong type",
			proof:   Fst{Atom{"p"}},
			theorem: B,
			wantErr: ErrInvalidType,
		},
		{
			name:    "inl with wrong type for A + B",
			proof:   Lambda{Inl{Variable{0}}},
			theorem: Pi{B, Sum{A, B}},
			wantErr: ErrInvalidType,
		},
		{
			name:    "inr with wrong type for A + B",
			proof:   Lambda{Inr{Variable{0}}},
			theorem: Pi{A, Sum{A, B}},
			wantErr: ErrInvalidType,
		},
		{
			name:    "inl checked against non-Sum type",
			proof:   Inl{Atom{"a"}},
			theorem: A,
			wantErr: ErrNotSumType,
		},
		{
			name:    "inr checked against non-Sum type",
			proof:   Inr{Atom{"b"}},
			theorem: B,
			wantErr: ErrNotSumType,
		},
		{
			name:    "case on non-Sum scrutinee",
			proof:   Lambda{Case{Variable{0}, Lambda{Variable{0}}, Lambda{Variable{0}}}},
			theorem: Pi{A, A},
			wantErr: ErrNotSumType,
		},
		{
			name:    "case with mismatched left branch return type",
			proof:   Lambda{Case{Variable{0}, Lambda{Variable{0}}, Lambda{Variable{0}}}},
			theorem: Pi{Sum{A, B}, B},
			wantErr: ErrInvalidType,
		},
		{
			name:    "case with mismatched right branch return type",
			proof:   Lambda{Case{Variable{0}, Lambda{Variable{0}}, Lambda{Variable{0}}}},
			theorem: Pi{Sum{A, B}, A},
			wantErr: ErrInvalidType,
		},
		{
			name:    "case with non-Pi branch",
			proof:   Case{Atom{"s"}, Atom{"a"}, Lambda{Variable{0}}},
			theorem: B,
			wantErr: ErrInvalidType,
		},
		{
			name:    "case on unannotated inl scrutinee cannot be inferred",
			proof:   Case{Inl{Atom{"a"}}, Atom{"f"}, Lambda{Variable{0}}},
			theorem: B,
			wantErr: ErrCannotInfer,
		},
		{
			name:    "sum with non-Universe left type",
			proof:   Sum{Atom{"a"}, B},
			theorem: Type{},
			wantErr: ErrInvalidType,
		},
		{
			name:    "sum with non-Universe right type",
			proof:   Sum{A, Atom{"b"}},
			theorem: Type{},
			wantErr: ErrInvalidType,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.proof.HasType(baseCtx(), tt.theorem)
			require.Error(t, err)
			require.ErrorIs(t, err, tt.wantErr)
		})
	}
}

func TestInferType(t *testing.T) {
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
		AddGlobal("g", Pi{B, C}).
		AddGlobal("h", Pi{A, Pi{B, C}}).
		AddGlobal("p", Sigma{A, B}).
		AddGlobal("nested", Sigma{A, Sigma{B, C}})
	ctx.BindVar(A)
	ctx.BindVar(Pi{A, B})
	ctx.BindVar(Sigma{A, B})

	tests := []struct {
		name string
		expr Expr
		want Expr
	}{
		{"universe", Type{}, Type{}},
		{"false", False{}, Type{}},
		{"pi", Pi{A, B}, Type{}},
		{"sigma", Sigma{A, B}, Type{}},
		{"sum", Sum{A, B}, Type{}},
		{"type global", A, Type{}},
		{"value global", Atom{"a"}, A},
		{"bound variable 0 (sigma)", Variable{0}, Sigma{A, B}},
		{"bound variable 1", Variable{1}, Pi{A, B}},
		{"bound variable 2", Variable{2}, A},
		{"application of bound variables", App{Variable{1}, Variable{2}}, B},
		{"partial curried application", App{Atom{"h"}, Atom{"a"}}, Pi{B, C}},
		{"full curried application", App{App{Atom{"h"}, Atom{"a"}}, Atom{"b"}}, C},
		{"nested application", App{Atom{"g"}, App{Atom{"f"}, Atom{"a"}}}, C},
		{"fst of global pair", Fst{Atom{"p"}}, A},
		{"snd of global pair", Snd{Atom{"p"}}, B},
		{"fst of bound pair", Fst{Variable{0}}, A},
		{"snd of bound pair", Snd{Variable{0}}, B},
		{"nested fst of snd", Fst{Snd{Atom{"nested"}}}, B},
		{"nested snd of snd", Snd{Snd{Atom{"nested"}}}, C},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.expr.InferType(ctx)
			require.NoError(t, err)
			require.True(t, tt.want.Equals(got), "expected %v, got %v", tt.want, got)
		})
	}
}

func TestExprEquals(t *testing.T) {
	samples := []Expr{
		Type{},
		False{},
		Absurd{Variable{0}},
		Absurd{Variable{1}},
		Atom{"A"},
		Atom{"B"},
		Variable{0},
		Variable{1},
		Lambda{Variable{0}},
		Lambda{Variable{1}},
		App{Variable{0}, Variable{1}},
		App{Variable{1}, Variable{0}},
		Pi{Atom{"A"}, Atom{"B"}},
		Pi{Atom{"B"}, Atom{"A"}},
		Sigma{Atom{"A"}, Atom{"B"}},
		Sigma{Atom{"B"}, Atom{"A"}},
		Pair{Atom{"A"}, Atom{"B"}},
		Pair{Atom{"B"}, Atom{"A"}},
		Fst{Variable{0}},
		Fst{Variable{1}},
		Snd{Variable{0}},
		Snd{Variable{1}},
		Sum{Atom{"A"}, Atom{"B"}},
		Sum{Atom{"B"}, Atom{"A"}},
		Inl{Variable{0}},
		Inl{Variable{1}},
		Inr{Variable{0}},
		Inr{Variable{1}},
		Case{Variable{0}, Variable{1}, Variable{2}},
		Case{Variable{0}, Variable{2}, Variable{1}},
	}

	for i, a := range samples {
		for j, b := range samples {
			if i == j {
				require.True(t, a.Equals(b), "%v should equal itself", a)
			} else {
				require.False(t, a.Equals(b), "%v should not equal %v", a, b)
			}
		}
	}
}

func TestExprString(t *testing.T) {
	tests := []struct {
		name string
		expr Expr
		want string
	}{
		{"type", Type{}, "Type"},
		{"atom", Atom{"A"}, "A"},
		{"false", False{}, "False"},
		{"absurd", Absurd{Variable{0}}, "Absurd #0"},
		{"absurd with app", Absurd{App{Variable{1}, Variable{0}}}, "Absurd (#1 #0)"},
		{"nested absurd", Absurd{Absurd{Variable{0}}}, "Absurd (Absurd #0)"},
		{"app with absurd arg", App{Atom{"f"}, Absurd{Variable{0}}}, "f (Absurd #0)"},
		{"variable", Variable{0}, "#0"},
		{"lambda", Lambda{Variable{0}}, "l. #0"},
		{"double negation proof", Lambda{Lambda{App{Variable{1}, Variable{0}}}}, "l. l. #1 #0"},
		{"double negation theorem", Pi{Atom{"A"}, Pi{Pi{Atom{"A"}, False{}}, False{}}}, "A -> (A -> False) -> False"},
		{"right-associative pi", Pi{Atom{"A"}, Pi{Atom{"B"}, Atom{"C"}}}, "A -> B -> C"},
		{"left-nested pi", Pi{Pi{Atom{"A"}, Atom{"B"}}, Atom{"C"}}, "(A -> B) -> C"},
		{"left-associative app", App{App{Atom{"f"}, Atom{"x"}}, Atom{"y"}}, "f x y"},
		{"right-nested app", App{Atom{"f"}, App{Atom{"x"}, Atom{"y"}}}, "f (x y)"},
		{"app of lambda", App{Lambda{Variable{0}}, Atom{"x"}}, "(l. #0) x"},
		{"app with lambda arg", App{Atom{"f"}, Lambda{Variable{0}}}, "f (l. #0)"},
		{"app with pi", App{Pi{Atom{"A"}, Atom{"B"}}, Pi{Atom{"C"}, Atom{"D"}}}, "(A -> B) (C -> D)"},
		{"pi with app domain", Pi{App{Atom{"F"}, Atom{"A"}}, Atom{"B"}}, "F A -> B"},
		{"sigma", Sigma{Atom{"A"}, Atom{"B"}}, "A && B"},
		{"right-associative sigma", Sigma{Atom{"A"}, Sigma{Atom{"B"}, Atom{"C"}}}, "A && B && C"},
		{"left-nested sigma", Sigma{Sigma{Atom{"A"}, Atom{"B"}}, Atom{"C"}}, "(A && B) && C"},
		{"sigma with pi first", Sigma{Pi{Atom{"A"}, Atom{"B"}}, Atom{"A"}}, "(A -> B) && A"},
		{"sigma with pi second", Sigma{Atom{"A"}, Pi{Atom{"B"}, Atom{"C"}}}, "A && (B -> C)"},
		{"pi with sigma domain", Pi{Sigma{Pi{Atom{"A"}, Atom{"B"}}, Atom{"A"}}, Atom{"B"}}, "(A -> B) && A -> B"},
		{"app with sigma arg", App{Atom{"F"}, Sigma{Atom{"A"}, Atom{"B"}}}, "F (A && B)"},
		{"absurd with sigma", Absurd{Sigma{Atom{"A"}, Atom{"B"}}}, "Absurd (A && B)"},
		{"pair", Pair{Variable{0}, Variable{1}}, "(#0, #1)"},
		{"nested pair", Pair{Variable{0}, Pair{Variable{1}, Variable{2}}}, "(#0, (#1, #2))"},
		{"fst", Fst{Variable{0}}, "fst(#0)"},
		{"snd", Snd{Variable{0}}, "snd(#0)"},
		{"nested projections", Fst{Snd{Variable{0}}}, "fst(snd(#0))"},
		{"modus ponens proof", Lambda{App{Fst{Variable{0}}, Snd{Variable{0}}}}, "l. fst(#0) snd(#0)"},
		{"sum", Sum{Atom{"A"}, Atom{"B"}}, "A || B"},
		{"right-associative sum", Sum{Atom{"A"}, Sum{Atom{"B"}, Atom{"C"}}}, "A || B || C"},
		{"left-nested sum", Sum{Sum{Atom{"A"}, Atom{"B"}}, Atom{"C"}}, "(A || B) || C"},
		{"sum with pi", Sum{Pi{Atom{"A"}, Atom{"B"}}, Pi{Atom{"C"}, Atom{"D"}}}, "(A -> B) || (C -> D)"},
		{"sum with sigma", Sum{Sigma{Atom{"A"}, Atom{"B"}}, Atom{"C"}}, "A && B || C"},
		{"sigma with sum", Sigma{Sum{Atom{"A"}, Atom{"B"}}, Sum{Atom{"C"}, Atom{"D"}}}, "(A || B) && (C || D)"},
		{"pi with sum domain", Pi{Sum{Atom{"A"}, Atom{"B"}}, Atom{"C"}}, "A || B -> C"},
		{"app with sum arg", App{Atom{"F"}, Sum{Atom{"A"}, Atom{"B"}}}, "F (A || B)"},
		{"absurd with sum", Absurd{Sum{Atom{"A"}, Atom{"B"}}}, "Absurd (A || B)"},
		{"inl", Inl{Variable{0}}, "inl(#0)"},
		{"inr", Inr{Variable{0}}, "inr(#0)"},
		{"case", Case{Variable{0}, Lambda{Inr{Variable{1}}}, Lambda{Inl{Variable{1}}}}, "case(#0, l. inr(#1), l. inl(#1))"},
		{"dependent pi", Pi{Atom{"D"}, App{Atom{"P"}, Variable{0}}}, "Pi: D(P #0)"},
		{"dependent pi with compound domain", Pi{Pi{Atom{"A"}, Atom{"B"}}, App{Variable{0}, Atom{"a"}}}, "Pi: (A -> B)(#0 a)"},
		{
			"dependent pi with non-dependent arrow inside unshifts RHS",
			Pi{Atom{"entity"}, Pi{App{Atom{"human"}, Variable{0}}, App{Atom{"mortal"}, Variable{1}}}},
			"Pi: entity(human #0 -> mortal #0)",
		},
		{
			"dependent pi with chained non-dependent arrows unshifts RHS",
			Pi{Atom{"D"}, Pi{App{Atom{"P"}, Variable{0}}, Pi{App{Atom{"Q"}, Variable{1}}, App{Atom{"S"}, Variable{2}}}}},
			"Pi: D(P #0 -> Q #0 -> S #0)",
		},
		{"dependent sigma", Sigma{Atom{"D"}, App{Atom{"P"}, Variable{0}}}, "Sigma: D(P #0)"},
		{
			"dependent sigma with non-dependent and inside unshifts RHS",
			Sigma{Atom{"entity"}, Sigma{App{Atom{"human"}, Variable{0}}, App{Atom{"mortal"}, Variable{1}}}},
			"Sigma: entity(human #0 && mortal #0)",
		},
		{
			"nested dependent pi and sigma",
			Pi{Atom{"D"}, Sigma{Atom{"D"}, App{App{Atom{"R"}, Variable{1}}, Variable{0}}}},
			"Pi: D(Sigma: D(R #1 #0))",
		},
		{
			"non-dependent arrow between dependent quantifiers",
			Pi{
				Sigma{Atom{"D"}, Pi{Atom{"D"}, App{App{Atom{"R"}, Variable{1}}, Variable{0}}}},
				Pi{Atom{"D"}, Sigma{Atom{"D"}, App{App{Atom{"R"}, Variable{0}}, Variable{1}}}},
			},
			"Sigma: D(Pi: D(R #1 #0)) -> Pi: D(Sigma: D(R #0 #1))",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, fmt.Sprint(tt.expr))
		})
	}
}

func TestErrors(t *testing.T) {
	t.Run("undefined global", func(t *testing.T) {
		_, err := Atom{"X"}.InferType(EmptyContext())
		require.ErrorIs(t, err, ErrUndefinedGlobal)

		var target UndefinedGlobalError
		require.ErrorAs(t, err, &target)
		require.Equal(t, "X", target.Name)
		require.Equal(t, `undefined global "X"`, err.Error())
	})

	t.Run("unbound variable", func(t *testing.T) {
		ctx := EmptyContext()
		ctx.BindVar(Atom{"A"})

		_, err := Variable{2}.InferType(ctx)
		require.ErrorIs(t, err, ErrUnboundVariable)

		var target UnboundVariableError
		require.ErrorAs(t, err, &target)
		require.Equal(t, 2, target.Index)
		require.Equal(t, 1, target.ContextSize)
		require.Equal(t, "unbound variable #2 (context size: 1)", err.Error())
	})

	t.Run("cannot infer lambda", func(t *testing.T) {
		_, err := Lambda{Variable{0}}.InferType(EmptyContext())
		require.ErrorIs(t, err, ErrCannotInfer)

		var target CannotInferError
		require.ErrorAs(t, err, &target)
		require.Equal(t, Lambda{Variable{0}}, target.Expr)
		require.Equal(t, `cannot infer type of "l. #0": lambdas require an expected Pi type`, err.Error())
	})

	t.Run("cannot infer absurd", func(t *testing.T) {
		expr := Absurd{Variable{0}}
		_, err := expr.InferType(EmptyContext())
		require.ErrorIs(t, err, ErrCannotInfer)

		var target CannotInferError
		require.ErrorAs(t, err, &target)
		require.Equal(t, expr, target.Expr)
		require.Equal(t, `cannot infer type of "Absurd #0": absurd requires an expected type`, err.Error())
	})

	t.Run("absurd with non-Universe target", func(t *testing.T) {
		ctx := EmptyContext().
			AddGlobal("A", Type{}).
			AddGlobal("a", Atom{"A"}).
			AddGlobal("bot", False{})

		err := Absurd{Atom{"bot"}}.HasType(ctx, Atom{"a"})
		require.ErrorIs(t, err, ErrInvalidType)

		var mismatch TypeMismatchError
		require.ErrorAs(t, err, &mismatch)
		require.Equal(t, Atom{"a"}, mismatch.Expr)
		require.Equal(t, Type{}, mismatch.Expected)
		require.Equal(t, Atom{"A"}, mismatch.Got)
		require.Equal(
			t,
			`checking "Absurd bot" against "a" (verifying target "a" : Type): type mismatch for "a": expected Type, got A`,
			err.Error(),
		)
	})

	t.Run("absurd with non-False proof", func(t *testing.T) {
		ctx := EmptyContext().
			AddGlobal("A", Type{}).
			AddGlobal("B", Type{}).
			AddGlobal("a", Atom{"A"})

		err := Absurd{Atom{"a"}}.HasType(ctx, Atom{"B"})
		require.ErrorIs(t, err, ErrInvalidType)

		var mismatch TypeMismatchError
		require.ErrorAs(t, err, &mismatch)
		require.Equal(t, Atom{"a"}, mismatch.Expr)
		require.Equal(t, False{}, mismatch.Expected)
		require.Equal(t, Atom{"A"}, mismatch.Got)
		require.Equal(
			t,
			`checking "Absurd a" against "B" (checking absurd proof "a" : False): type mismatch for "a": expected False, got A`,
			err.Error(),
		)
	})

	t.Run("type mismatch", func(t *testing.T) {
		err := False{}.HasType(EmptyContext(), False{})
		require.ErrorIs(t, err, ErrInvalidType)

		var target TypeMismatchError
		require.ErrorAs(t, err, &target)
		require.Equal(t, False{}, target.Expr)
		require.Equal(t, False{}, target.Expected)
		require.Equal(t, Type{}, target.Got)
		require.Equal(t, `type mismatch for "False": expected False, got Type`, err.Error())
	})

	t.Run("expected Pi type for lambda", func(t *testing.T) {
		err := Lambda{Variable{0}}.HasType(EmptyContext(), Atom{"A"})
		require.ErrorIs(t, err, ErrNotPiType)
		require.ErrorIs(t, err, ErrInvalidType)

		var target TypeMismatchError
		require.ErrorAs(t, err, &target)
		require.Equal(t, Lambda{Variable{0}}, target.Expr)
		require.Equal(t, ErrNotPiType, target.Sentinel)
		require.Equal(t, Atom{"A"}, target.Got)
		require.Equal(t, `type mismatch for "l. #0": expected Pi type, got A`, err.Error())
	})

	t.Run("invalid application on non-Pi", func(t *testing.T) {
		ctx := EmptyContext().AddGlobal("x", Atom{"A"}).AddGlobal("y", Atom{"A"})
		app := App{Atom{"x"}, Atom{"y"}}

		_, err := app.InferType(ctx)
		require.ErrorIs(t, err, ErrNotPiType)
		require.ErrorIs(t, err, ErrInvalidType)

		var target InvalidApplicationError
		require.ErrorAs(t, err, &target)
		require.Equal(t, app, target.App)
		require.Equal(t, Atom{"A"}, target.FnType)
		require.Equal(t, `cannot apply "x" of non-Pi type A in "x y"`, err.Error())
	})

	t.Run("application argument type mismatch", func(t *testing.T) {
		ctx := EmptyContext().
			AddGlobal("f", Pi{Atom{"A"}, Atom{"C"}}).
			AddGlobal("b", Atom{"B"})
		app := App{Atom{"f"}, Atom{"b"}}

		_, err := app.InferType(ctx)
		require.ErrorIs(t, err, ErrInvalidType)

		var mismatch TypeMismatchError
		require.ErrorAs(t, err, &mismatch)
		require.Equal(t, Atom{"b"}, mismatch.Expr)
		require.Equal(t, Atom{"A"}, mismatch.Expected)
		require.Equal(t, Atom{"B"}, mismatch.Got)
		require.Equal(
			t,
			`checking argument "b" against domain "A" in "f b": type mismatch for "b": expected A, got B`,
			err.Error(),
		)
	})

	t.Run("wrapped context error preserves cause", func(t *testing.T) {
		expr := Lambda{Variable{5}}
		expected := Pi{Atom{"A"}, Atom{"A"}}

		err := expr.HasType(EmptyContext(), expected)
		require.ErrorIs(t, err, ErrUnboundVariable)

		var checkErr TypeCheckError
		require.ErrorAs(t, err, &checkErr)
		require.Equal(t, expr, checkErr.Expr)
		require.Equal(t, expected, checkErr.Expected)

		var unbound UnboundVariableError
		require.True(t, errors.As(err, &unbound))
		require.Equal(t, 5, unbound.Index)
		require.Equal(t, 1, unbound.ContextSize)
		require.Equal(
			t,
			`checking "l. #5" against "A -> A" (bound #0 : A): checking "#5" against "A": unbound variable #5 (context size: 1)`,
			err.Error(),
		)
	})

	t.Run("pi with non-Type domain", func(t *testing.T) {
		ctx := EmptyContext().
			AddGlobal("A", Type{}).
			AddGlobal("B", Type{}).
			AddGlobal("a", Atom{"A"})

		_, err := Pi{Atom{"a"}, Atom{"B"}}.InferType(ctx)
		require.ErrorIs(t, err, ErrInvalidType)

		var mismatch TypeMismatchError
		require.ErrorAs(t, err, &mismatch)
		require.Equal(t, Atom{"a"}, mismatch.Expr)
		require.Equal(t, Type{}, mismatch.Expected)
		require.Equal(t, Atom{"A"}, mismatch.Got)
		require.Equal(
			t,
			`verifying domain "a" : Type in "a -> B": type mismatch for "a": expected Type, got A`,
			err.Error(),
		)
	})

	t.Run("pi with non-Type codomain", func(t *testing.T) {
		ctx := EmptyContext().
			AddGlobal("A", Type{}).
			AddGlobal("B", Type{}).
			AddGlobal("b", Atom{"B"})

		_, err := Pi{Atom{"A"}, Atom{"b"}}.InferType(ctx)
		require.ErrorIs(t, err, ErrInvalidType)

		var mismatch TypeMismatchError
		require.ErrorAs(t, err, &mismatch)
		require.Equal(t, Atom{"b"}, mismatch.Expr)
		require.Equal(t, Type{}, mismatch.Expected)
		require.Equal(t, Atom{"B"}, mismatch.Got)
		require.Equal(
			t,
			`verifying codomain "b" : Type in "A -> b": type mismatch for "b": expected Type, got B`,
			err.Error(),
		)
	})

	t.Run("sigma with non-Universe first type", func(t *testing.T) {
		ctx := EmptyContext().
			AddGlobal("A", Type{}).
			AddGlobal("B", Type{}).
			AddGlobal("a", Atom{"A"})

		_, err := Sigma{Atom{"a"}, Atom{"B"}}.InferType(ctx)
		require.ErrorIs(t, err, ErrInvalidType)

		var mismatch TypeMismatchError
		require.ErrorAs(t, err, &mismatch)
		require.Equal(t, Atom{"a"}, mismatch.Expr)
		require.Equal(t, Type{}, mismatch.Expected)
		require.Equal(t, Atom{"A"}, mismatch.Got)
		require.Equal(
			t,
			`verifying first type "a" : Type in "a && B": type mismatch for "a": expected Type, got A`,
			err.Error(),
		)
	})

	t.Run("sigma with non-Universe second type", func(t *testing.T) {
		ctx := EmptyContext().
			AddGlobal("A", Type{}).
			AddGlobal("B", Type{}).
			AddGlobal("b", Atom{"B"})

		_, err := Sigma{Atom{"A"}, Atom{"b"}}.InferType(ctx)
		require.ErrorIs(t, err, ErrInvalidType)

		var mismatch TypeMismatchError
		require.ErrorAs(t, err, &mismatch)
		require.Equal(t, Atom{"b"}, mismatch.Expr)
		require.Equal(t, Type{}, mismatch.Expected)
		require.Equal(t, Atom{"B"}, mismatch.Got)
		require.Equal(
			t,
			`verifying second type "b" : Type in "A && b": type mismatch for "b": expected Type, got B`,
			err.Error(),
		)
	})

	t.Run("cannot infer pair", func(t *testing.T) {
		expr := Pair{Atom{"a"}, Atom{"b"}}
		_, err := expr.InferType(EmptyContext())
		require.ErrorIs(t, err, ErrCannotInfer)

		var target CannotInferError
		require.ErrorAs(t, err, &target)
		require.Equal(t, expr, target.Expr)
		require.Equal(t, `cannot infer type of "(a, b)": pairs require an expected Sigma type`, err.Error())
	})

	t.Run("expected Sigma type for pair", func(t *testing.T) {
		expr := Pair{Atom{"a"}, Atom{"b"}}
		err := expr.HasType(EmptyContext(), Atom{"A"})
		require.ErrorIs(t, err, ErrNotSigmaType)
		require.ErrorIs(t, err, ErrInvalidType)

		var target TypeMismatchError
		require.ErrorAs(t, err, &target)
		require.Equal(t, expr, target.Expr)
		require.Equal(t, ErrNotSigmaType, target.Sentinel)
		require.Equal(t, Atom{"A"}, target.Got)
		require.Equal(t, `type mismatch for "(a, b)": expected Sigma type, got A`, err.Error())
	})

	t.Run("pair with wrong first element type", func(t *testing.T) {
		ctx := EmptyContext().
			AddGlobal("A", Type{}).
			AddGlobal("B", Type{}).
			AddGlobal("b", Atom{"B"})

		err := Pair{Atom{"b"}, Atom{"b"}}.HasType(ctx, Sigma{Atom{"A"}, Atom{"B"}})
		require.ErrorIs(t, err, ErrInvalidType)

		var mismatch TypeMismatchError
		require.ErrorAs(t, err, &mismatch)
		require.Equal(t, Atom{"b"}, mismatch.Expr)
		require.Equal(t, Atom{"A"}, mismatch.Expected)
		require.Equal(t, Atom{"B"}, mismatch.Got)
		require.Equal(
			t,
			`checking "(b, b)" against "A && B" (first element): type mismatch for "b": expected A, got B`,
			err.Error(),
		)
	})

	t.Run("pair with wrong second element type", func(t *testing.T) {
		ctx := EmptyContext().
			AddGlobal("A", Type{}).
			AddGlobal("B", Type{}).
			AddGlobal("a", Atom{"A"})

		err := Pair{Atom{"a"}, Atom{"a"}}.HasType(ctx, Sigma{Atom{"A"}, Atom{"B"}})
		require.ErrorIs(t, err, ErrInvalidType)

		var mismatch TypeMismatchError
		require.ErrorAs(t, err, &mismatch)
		require.Equal(t, Atom{"a"}, mismatch.Expr)
		require.Equal(t, Atom{"B"}, mismatch.Expected)
		require.Equal(t, Atom{"A"}, mismatch.Got)
		require.Equal(
			t,
			`checking "(a, a)" against "A && B" (second element): type mismatch for "a": expected B, got A`,
			err.Error(),
		)
	})

	t.Run("fst on non-Sigma type", func(t *testing.T) {
		ctx := EmptyContext().AddGlobal("a", Atom{"A"})
		expr := Fst{Atom{"a"}}

		_, err := expr.InferType(ctx)
		require.ErrorIs(t, err, ErrNotSigmaType)
		require.ErrorIs(t, err, ErrInvalidType)

		var target InvalidProjectionError
		require.ErrorAs(t, err, &target)
		require.Equal(t, expr, target.Expr)
		require.Equal(t, Atom{"a"}, target.Target)
		require.Equal(t, Atom{"A"}, target.GotType)
		require.Equal(t, `cannot project from "a" of non-Sigma type A in "fst(a)"`, err.Error())
	})

	t.Run("snd on non-Sigma type", func(t *testing.T) {
		ctx := EmptyContext().AddGlobal("a", Atom{"A"})
		expr := Snd{Atom{"a"}}

		_, err := expr.InferType(ctx)
		require.ErrorIs(t, err, ErrNotSigmaType)
		require.ErrorIs(t, err, ErrInvalidType)

		var target InvalidProjectionError
		require.ErrorAs(t, err, &target)
		require.Equal(t, expr, target.Expr)
		require.Equal(t, Atom{"a"}, target.Target)
		require.Equal(t, Atom{"A"}, target.GotType)
		require.Equal(t, `cannot project from "a" of non-Sigma type A in "snd(a)"`, err.Error())
	})

	t.Run("fst on uninferable pair", func(t *testing.T) {
		_, err := Fst{Pair{Atom{"a"}, Atom{"b"}}}.InferType(EmptyContext())
		require.ErrorIs(t, err, ErrCannotInfer)
		require.Equal(
			t,
			`inferring pair "(a, b)" in "fst((a, b))": cannot infer type of "(a, b)": pairs require an expected Sigma type`,
			err.Error(),
		)
	})

	t.Run("snd on unbound variable", func(t *testing.T) {
		_, err := Snd{Variable{0}}.InferType(EmptyContext())
		require.ErrorIs(t, err, ErrUnboundVariable)
		require.Equal(
			t,
			`inferring pair "#0" in "snd(#0)": unbound variable #0 (context size: 0)`,
			err.Error(),
		)
	})

	t.Run("cannot infer inl and inr", func(t *testing.T) {
		inl := Inl{Variable{0}}
		_, err := inl.InferType(EmptyContext())
		require.ErrorIs(t, err, ErrCannotInfer)
		require.Equal(t, `cannot infer type of "inl(#0)": inl requires an expected Sum type`, err.Error())

		inr := Inr{Variable{0}}
		_, err = inr.InferType(EmptyContext())
		require.ErrorIs(t, err, ErrCannotInfer)
		require.Equal(t, `cannot infer type of "inr(#0)": inr requires an expected Sum type`, err.Error())
	})

	t.Run("expected Sum type for inl and inr", func(t *testing.T) {
		inl := Inl{Atom{"a"}}
		err := inl.HasType(EmptyContext(), Atom{"A"})
		require.ErrorIs(t, err, ErrNotSumType)
		require.ErrorIs(t, err, ErrInvalidType)

		var target TypeMismatchError
		require.ErrorAs(t, err, &target)
		require.Equal(t, inl, target.Expr)
		require.Equal(t, ErrNotSumType, target.Sentinel)
		require.Equal(t, Atom{"A"}, target.Got)
		require.Equal(t, `type mismatch for "inl(a)": expected Sum type, got A`, err.Error())

		inr := Inr{Atom{"b"}}
		err = inr.HasType(EmptyContext(), Atom{"B"})
		require.ErrorIs(t, err, ErrNotSumType)
		require.ErrorIs(t, err, ErrInvalidType)
		require.Equal(t, `type mismatch for "inr(b)": expected Sum type, got B`, err.Error())
	})

	t.Run("cannot infer case", func(t *testing.T) {
		expr := Case{Variable{0}, Variable{1}, Variable{2}}
		_, err := expr.InferType(EmptyContext())
		require.ErrorIs(t, err, ErrCannotInfer)

		var target CannotInferError
		require.ErrorAs(t, err, &target)
		require.Equal(t, expr, target.Expr)
		require.Equal(t, `cannot infer type of "case(#0, #1, #2)": case requires an expected type`, err.Error())
	})

	t.Run("case on non-Sum scrutinee", func(t *testing.T) {
		ctx := EmptyContext().
			AddGlobal("a", Atom{"A"}).
			AddGlobal("f", Pi{Atom{"A"}, Atom{"C"}}).
			AddGlobal("g", Pi{Atom{"B"}, Atom{"C"}})
		expr := Case{Atom{"a"}, Atom{"f"}, Atom{"g"}}

		err := expr.HasType(ctx, Atom{"C"})
		require.ErrorIs(t, err, ErrNotSumType)
		require.ErrorIs(t, err, ErrInvalidType)

		var target InvalidCaseError
		require.ErrorAs(t, err, &target)
		require.Equal(t, expr, target.Case)
		require.Equal(t, Atom{"A"}, target.ScrutineeType)
		require.Equal(t, `cannot case split on "a" of non-Sum type A in "case(a, f, g)"`, err.Error())
	})

	t.Run("case with mismatched branch type", func(t *testing.T) {
		ctx := EmptyContext().
			AddGlobal("s", Sum{Atom{"A"}, Atom{"B"}}).
			AddGlobal("f", Pi{Atom{"A"}, Atom{"C"}}).
			AddGlobal("g", Pi{Atom{"B"}, Atom{"A"}})
		expr := Case{Atom{"s"}, Atom{"f"}, Atom{"g"}}

		err := expr.HasType(ctx, Atom{"C"})
		require.ErrorIs(t, err, ErrInvalidType)
		require.Equal(
			t,
			`checking "case(s, f, g)" against "C" (right branch): type mismatch for "g": expected B -> C, got B -> A`,
			err.Error(),
		)
	})
}
