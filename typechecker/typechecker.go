package typechecker

import "fmt"

type Expr interface {
	fmt.Stringer
	HasType(ctx *Context, expected Expr) error
	InferType(ctx *Context) (Expr, error)
	Equals(other Expr) bool
	MapSubExprs(func(Expr) Expr) Expr
}

func hasType(ctx *Context, expr, expected Expr) error {
	inferred, err := expr.InferType(ctx)
	if err != nil {
		return TypeCheckError{
			Expr:     expr,
			Expected: expected,
			Err:      err,
		}
	}

	if !expected.Equals(inferred) {
		return TypeMismatchError{
			Expr:     expr,
			Expected: expected,
			Got:      inferred,
		}
	}

	return nil
}

type Universe struct{}

func (a Universe) InferType(ctx *Context) (Expr, error) {
	return Universe{}, nil
}

func (a Universe) HasType(ctx *Context, expected Expr) error {
	return hasType(ctx, a, expected)
}

func (a Universe) Equals(other Expr) bool {
	_, ok := other.(Universe)
	return ok
}

func (a Universe) String() string {
	return "Universe"
}

func (a Universe) MapSubExprs(fn func(Expr) Expr) Expr {
	return a
}

type Atom struct {
	Name string
}

func (a Atom) InferType(ctx *Context) (Expr, error) {
	return ctx.GetGlobal(a.Name)
}

func (a Atom) HasType(ctx *Context, expected Expr) error {
	return hasType(ctx, a, expected)
}

func (a Atom) Equals(other Expr) bool {
	otherAtom, ok := other.(Atom)
	if !ok {
		return false
	}

	return a.Name == otherAtom.Name
}

func (a Atom) String() string {
	return a.Name
}

func (a Atom) MapSubExprs(fn func(Expr) Expr) Expr {
	return a
}

type False struct{}

func (a False) HasType(ctx *Context, expected Expr) error {
	return hasType(ctx, a, expected)
}

func (a False) InferType(ctx *Context) (Expr, error) {
	return Universe{}, nil
}

func (a False) Equals(other Expr) bool {
	_, ok := other.(False)
	return ok
}

func (a False) String() string {
	return "False"
}

func (a False) MapSubExprs(fn func(Expr) Expr) Expr {
	return a
}

type Absurd struct {
	Proof Expr
}

func (a Absurd) HasType(ctx *Context, expected Expr) error {
	if err := expected.HasType(ctx, Universe{}); err != nil {
		return TypeCheckError{
			Expr:     a,
			Expected: expected,
			Detail:   fmt.Sprintf("verifying target %q : Universe", expected),
			Err:      err,
		}
	}

	if err := a.Proof.HasType(ctx, False{}); err != nil {
		return TypeCheckError{
			Expr:     a,
			Expected: expected,
			Detail:   fmt.Sprintf("checking absurd proof %q : False", a.Proof),
			Err:      err,
		}
	}

	return nil
}

func (a Absurd) InferType(ctx *Context) (Expr, error) {
	return nil, CannotInferError{
		Expr:   a,
		Reason: "absurd requires an expected type",
	}
}

func (a Absurd) Equals(other Expr) bool {
	otherAbsurd, ok := other.(Absurd)
	if !ok {
		return false
	}

	return a.Proof.Equals(otherAbsurd.Proof)
}

func (a Absurd) String() string {
	proof := fmt.Sprint(a.Proof)
	switch a.Proof.(type) {
	case App, Lambda, Pi, Sigma, Sum, Absurd:
		proof = "(" + proof + ")"
	}

	return "Absurd " + proof
}

func (a Absurd) MapSubExprs(fn func(Expr) Expr) Expr {
	return Absurd{Proof: fn(a.Proof)}
}

type Variable struct {
	Index int
}

func (v Variable) InferType(ctx *Context) (Expr, error) {
	t, ok := ctx.GetVarType(v.Index)
	if !ok {
		return nil, UnboundVariableError{
			Index:       v.Index,
			ContextSize: len(ctx.bindings),
		}
	}

	return t, nil
}

func (v Variable) HasType(ctx *Context, expected Expr) error {
	return hasType(ctx, v, expected)
}

func (v Variable) Equals(other Expr) bool {
	otherVar, ok := other.(Variable)
	if !ok {
		return false
	}

	return v.Index == otherVar.Index
}

func (v Variable) String() string {
	return fmt.Sprintf("#%d", v.Index)
}

func (v Variable) MapSubExprs(fn func(Expr) Expr) Expr {
	return v
}
