package typechecker

import "fmt"

type Sigma struct {
	First  Expr
	Second Expr
}

func (s Sigma) InferType(ctx *Context) (Expr, error) {
	if err := s.First.HasType(ctx, Type{}); err != nil {
		return nil, TypeCheckError{
			Expr:   s,
			Detail: fmt.Sprintf("verifying first type %q : Type", s.First),
			Err:    err,
		}
	}
	ctx.BindVar(s.First)
	defer ctx.UnbindVar()

	if err := s.Second.HasType(ctx, Type{}); err != nil {
		return nil, TypeCheckError{
			Expr:   s,
			Detail: fmt.Sprintf("verifying second type %q : Type", s.Second),
			Err:    err,
		}
	}

	return Type{}, nil
}

func (s Sigma) HasType(ctx *Context, expected Expr) error {
	return hasType(ctx, s, expected)
}

func (s Sigma) Equals(other Expr) bool {
	otherS, ok := other.(Sigma)
	if !ok {
		return false
	}

	return s.First.Equals(otherS.First) && s.Second.Equals(otherS.Second)
}

func (s Sigma) isDependent() bool {
	return usesVar(0, s.Second)
}

func (s Sigma) String() string {
	if s.isDependent() {
		first := fmt.Sprint(s.First)
		switch s.First.(type) {
		case Pi, Sigma, Sum, App, Lambda, Let, Absurd:
			first = "(" + first + ")"
		}
		return fmt.Sprintf("Sigma: %s(%v)", first, s.Second)
	}

	first := fmt.Sprint(s.First)
	switch f := s.First.(type) {
	case Pi:
		if !f.isDependent() {
			first = "(" + first + ")"
		}
	case Sigma:
		if !f.isDependent() {
			first = "(" + first + ")"
		}
	case Lambda, Let, Sum:
		first = "(" + first + ")"
	}

	secondExpr := s.Second
	if secondExpr != nil {
		secondExpr = shift(-1, 0, secondExpr)
	}

	second := fmt.Sprint(secondExpr)
	switch sec := secondExpr.(type) {
	case Pi:
		if !sec.isDependent() {
			second = "(" + second + ")"
		}
	case Lambda, Let, Sum:
		second = "(" + second + ")"
	}

	return first + " && " + second
}

func (s Sigma) MapSubExprs(fn func(Expr) Expr) Expr {
	return Sigma{First: fn(s.First), Second: fn(s.Second)}
}

type Pair struct {
	First  Expr
	Second Expr
}

func (p Pair) InferType(ctx *Context) (Expr, error) {
	return nil, CannotInferError{
		Expr:   p,
		Reason: "pairs require an expected Sigma type",
	}
}

func (p Pair) HasType(ctx *Context, expected Expr) error {
	sigma, ok := expected.(Sigma)
	if !ok {
		return TypeMismatchError{
			Expr:     p,
			Got:      expected,
			Sentinel: ErrNotSigmaType,
		}
	}

	if err := p.First.HasType(ctx, sigma.First); err != nil {
		return TypeCheckError{
			Expr:     p,
			Expected: expected,
			Detail:   "first element",
			Err:      err,
		}
	}

	substitutedSecond := subst(0, p.First, sigma.Second)

	if err := p.Second.HasType(ctx, substitutedSecond); err != nil {
		return TypeCheckError{
			Expr:     p,
			Expected: expected,
			Detail:   "second element",
			Err:      err,
		}
	}

	return nil
}

func (p Pair) Equals(other Expr) bool {
	otherP, ok := other.(Pair)
	if !ok {
		return false
	}

	return p.First.Equals(otherP.First) && p.Second.Equals(otherP.Second)
}

func (p Pair) String() string {
	return fmt.Sprintf("(%v, %v)", p.First, p.Second)
}

func (p Pair) MapSubExprs(fn func(Expr) Expr) Expr {
	return Pair{First: fn(p.First), Second: fn(p.Second)}
}

type Fst struct{ Pair Expr }

func (f Fst) InferType(ctx *Context) (Expr, error) {
	pairType, err := f.Pair.InferType(ctx)
	if err != nil {
		return nil, TypeCheckError{
			Expr:   f,
			Detail: fmt.Sprintf("inferring pair %q", f.Pair),
			Err:    err,
		}
	}
	sigma, ok := pairType.(Sigma)
	if !ok {
		return nil, InvalidProjectionError{
			Expr:    f,
			Target:  f.Pair,
			GotType: pairType,
		}
	}

	return sigma.First, nil
}

func (f Fst) HasType(ctx *Context, expected Expr) error {
	return hasType(ctx, f, expected)
}

func (f Fst) Equals(other Expr) bool {
	otherF, ok := other.(Fst)
	if !ok {
		return false
	}

	return f.Pair.Equals(otherF.Pair)
}

func (f Fst) String() string {
	return fmt.Sprintf("fst(%v)", f.Pair)
}

func (f Fst) MapSubExprs(fn func(Expr) Expr) Expr {
	return Fst{Pair: fn(f.Pair)}
}

type Snd struct{ Pair Expr }

func (s Snd) InferType(ctx *Context) (Expr, error) {
	pairType, err := s.Pair.InferType(ctx)
	if err != nil {
		return nil, TypeCheckError{
			Expr:   s,
			Detail: fmt.Sprintf("inferring pair %q", s.Pair),
			Err:    err,
		}
	}

	sigma, ok := pairType.(Sigma)
	if !ok {
		return nil, InvalidProjectionError{
			Expr:    s,
			Target:  s.Pair,
			GotType: pairType,
		}
	}

	return subst(0, Fst{s.Pair}, sigma.Second), nil
}

func (s Snd) HasType(ctx *Context, expected Expr) error {
	return hasType(ctx, s, expected)
}

func (s Snd) Equals(other Expr) bool {
	otherS, ok := other.(Snd)
	if !ok {
		return false
	}

	return s.Pair.Equals(otherS.Pair)
}

func (s Snd) String() string {
	return fmt.Sprintf("snd(%v)", s.Pair)
}

func (s Snd) MapSubExprs(fn func(Expr) Expr) Expr {
	return Snd{Pair: fn(s.Pair)}
}
