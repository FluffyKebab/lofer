package typechecker

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestShift(t *testing.T) {
	A := Atom{"A"}
	P := Atom{"P"}
	Q := Atom{"Q"}

	tests := []struct {
		name   string
		amount int
		cutoff int
		expr   Expr
		want   Expr
	}{
		{
			name:   "variable at cutoff is shifted",
			amount: 1,
			cutoff: 0,
			expr:   Variable{0},
			want:   Variable{1},
		},
		{
			name:   "variable above cutoff is shifted by amount",
			amount: 3,
			cutoff: 1,
			expr:   Variable{2},
			want:   Variable{5},
		},
		{
			name:   "variable below cutoff is unchanged",
			amount: 2,
			cutoff: 1,
			expr:   Variable{0},
			want:   Variable{0},
		},
		{
			name:   "negative shift decrements variable at or above cutoff",
			amount: -1,
			cutoff: 1,
			expr:   Variable{2},
			want:   Variable{1},
		},
		{
			name:   "zero amount leaves variable unchanged",
			amount: 0,
			cutoff: 0,
			expr:   Variable{2},
			want:   Variable{2},
		},
		{
			name:   "leaves are unchanged",
			amount: 2,
			cutoff: 0,
			expr:   Pair{Type{}, Pair{False{}, A}},
			want:   Pair{Type{}, Pair{False{}, A}},
		},
		{
			name:   "lambda increments cutoff so bound variable stays and free variable shifts",
			amount: 1,
			cutoff: 0,
			expr:   Lambda{App{Variable{0}, Variable{1}}},
			want:   Lambda{App{Variable{0}, Variable{2}}},
		},
		{
			name:   "nested lambdas increment cutoff for each binder",
			amount: 2,
			cutoff: 0,
			expr:   Lambda{Lambda{App{App{Variable{0}, Variable{1}}, Variable{2}}}},
			want:   Lambda{Lambda{App{App{Variable{0}, Variable{1}}, Variable{4}}}},
		},
		{
			name:   "pi shifts domain at cutoff and codomain at cutoff+1",
			amount: 1,
			cutoff: 0,
			expr:   Pi{App{P, Variable{0}}, App{Q, App{Variable{0}, Variable{1}}}},
			want:   Pi{App{P, Variable{1}}, App{Q, App{Variable{0}, Variable{2}}}},
		},
		{
			name:   "sigma shifts first at cutoff and second at cutoff+1",
			amount: 1,
			cutoff: 0,
			expr:   Sigma{App{P, Variable{0}}, App{Q, App{Variable{0}, Variable{1}}}},
			want:   Sigma{App{P, Variable{1}}, App{Q, App{Variable{0}, Variable{2}}}},
		},
		{
			name:   "non-binding expressions map sub-expressions at same cutoff",
			amount: 1,
			cutoff: 1,
			expr: Case{
				Scrutinee:   Sum{Variable{0}, Variable{1}},
				LeftBranch:  Inl{Fst{Pair{Variable{0}, Variable{1}}}},
				RightBranch: Inr{Snd{Absurd{Variable{2}}}},
			},
			want: Case{
				Scrutinee:   Sum{Variable{0}, Variable{2}},
				LeftBranch:  Inl{Fst{Pair{Variable{0}, Variable{2}}}},
				RightBranch: Inr{Snd{Absurd{Variable{3}}}},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := shift(tt.amount, tt.cutoff, tt.expr)
			require.True(t, tt.want.Equals(got), "expected %v, got %v", tt.want, got)
		})
	}
}

func TestSubst(t *testing.T) {
	A := Atom{"A"}
	P := Atom{"P"}
	Q := Atom{"Q"}
	socrates := Atom{"socrates"}

	tests := []struct {
		name   string
		target int
		val    Expr
		expr   Expr
		want   Expr
	}{
		{
			name:   "variable matching target is replaced",
			target: 0,
			val:    socrates,
			expr:   Variable{0},
			want:   socrates,
		},
		{
			name:   "variable above target is decremented",
			target: 0,
			val:    socrates,
			expr:   Variable{1},
			want:   Variable{0},
		},
		{
			name:   "variable below target is unchanged",
			target: 1,
			val:    socrates,
			expr:   Variable{0},
			want:   Variable{0},
		},
		{
			name:   "leaves are unchanged",
			target: 0,
			val:    socrates,
			expr:   Pair{Type{}, Pair{False{}, A}},
			want:   Pair{Type{}, Pair{False{}, A}},
		},
		{
			name:   "lambda protects bound variable and shifts substituted value to avoid capture",
			target: 0,
			val:    Variable{0},
			expr:   Lambda{App{Variable{0}, Variable{1}}},
			want:   Lambda{App{Variable{0}, Variable{1}}},
		},
		{
			name:   "lambda decrements variables above target+1",
			target: 0,
			val:    socrates,
			expr:   Lambda{App{App{Variable{0}, Variable{1}}, Variable{2}}},
			want:   Lambda{App{App{Variable{0}, socrates}, Variable{1}}},
		},
		{
			name:   "nested lambdas shift free variables in val at each binder",
			target: 0,
			val:    Variable{2},
			expr:   Lambda{Lambda{Variable{2}}},
			want:   Lambda{Lambda{Variable{4}}},
		},
		{
			name:   "pi substitutes in domain at target and codomain at target+1 with shifted val",
			target: 0,
			val:    Variable{0},
			expr:   Pi{App{P, Variable{0}}, App{Q, App{Variable{0}, Variable{1}}}},
			want:   Pi{App{P, Variable{0}}, App{Q, App{Variable{0}, Variable{1}}}},
		},
		{
			name:   "pi codomain substitution with closed value (FOL instantiation)",
			target: 0,
			val:    socrates,
			expr:   Pi{App{Atom{"Human"}, Variable{0}}, App{Atom{"Mortal"}, Variable{1}}},
			want:   Pi{App{Atom{"Human"}, socrates}, App{Atom{"Mortal"}, socrates}},
		},
		{
			name:   "sigma substitutes in first at target and second at target+1 with shifted val",
			target: 0,
			val:    App{P, Variable{0}},
			expr:   Sigma{Variable{0}, App{Q, App{Variable{0}, Variable{1}}}},
			want:   Sigma{App{P, Variable{0}}, App{Q, App{Variable{0}, App{P, Variable{1}}}}},
		},
		{
			name:   "non-binding expressions map substitution over all sub-expressions",
			target: 0,
			val:    socrates,
			expr: Case{
				Scrutinee:   Sum{Variable{0}, Variable{1}},
				LeftBranch:  Inl{Fst{Pair{Variable{0}, Variable{2}}}},
				RightBranch: Inr{Snd{Absurd{Variable{0}}}},
			},
			want: Case{
				Scrutinee:   Sum{socrates, Variable{0}},
				LeftBranch:  Inl{Fst{Pair{socrates, Variable{1}}}},
				RightBranch: Inr{Snd{Absurd{socrates}}},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := subst(tt.target, tt.val, tt.expr)
			require.True(t, tt.want.Equals(got), "expected %v, got %v", tt.want, got)
		})
	}
}

func TestUsesVar(t *testing.T) {
	A := Atom{"A"}
	D := Atom{"D"}
	P := Atom{"P"}
	Q := Atom{"Q"}
	R := Atom{"R"}

	tests := []struct {
		name   string
		target int
		expr   Expr
		want   bool
	}{
		{"nil expr", 0, nil, false},
		{"matching variable", 0, Variable{0}, true},
		{"non-matching variable", 0, Variable{1}, false},
		{"leaves do not use variable", 0, Pair{Type{}, Pair{False{}, A}}, false},
		{"lambda shadows target 0", 0, Lambda{Variable{0}}, false},
		{"lambda references outer target 0 via #1", 0, Lambda{Variable{1}}, true},
		{"pi domain uses target 0", 0, Pi{App{P, Variable{0}}, A}, true},
		{"pi codomain shadows target 0", 0, Pi{D, App{P, Variable{0}}}, false},
		{"pi codomain uses outer target 0 via #1", 0, Pi{D, App{P, Variable{1}}}, true},
		{"sigma first uses target 0", 0, Sigma{App{P, Variable{0}}, A}, true},
		{"sigma second shadows target 0", 0, Sigma{D, App{P, Variable{0}}}, false},
		{"sigma second uses outer target 0 via #1", 0, Sigma{D, App{P, Variable{1}}}, true},
		{"nested quantifiers reference outer var", 0, Sigma{D, App{App{R, Variable{1}}, Variable{0}}}, true},
		{"non-binding expr uses target in nested subexpr", 0, Case{Sum{A, Q}, Inl{Fst{Variable{0}}}, Inr{A}}, true},
		{"non-binding expr without target", 0, Case{Sum{A, Q}, Inl{Fst{Variable{1}}}, Inr{A}}, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, usesVar(tt.target, tt.expr))
		})
	}
}
