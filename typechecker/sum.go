package typechecker

import "fmt"

type Sum struct {
	Left  Expr
	Right Expr
}

func (s Sum) InferType(ctx *Context) (Expr, error) {
	if err := s.Left.HasType(ctx, Type{}); err != nil {
		return nil, TypeCheckError{
			Expr:   s,
			Detail: fmt.Sprintf("verifying left type %q : Type", s.Left),
			Err:    err,
		}
	}
	if err := s.Right.HasType(ctx, Type{}); err != nil {
		return nil, TypeCheckError{
			Expr:   s,
			Detail: fmt.Sprintf("verifying right type %q : Type", s.Right),
			Err:    err,
		}
	}

	return Type{}, nil
}

func (s Sum) HasType(ctx *Context, expected Expr) error {
	return hasType(ctx, s, expected)
}

func (s Sum) Equals(other Expr) bool {
	otherS, ok := other.(Sum)
	if !ok {
		return false
	}

	return s.Left.Equals(otherS.Left) && s.Right.Equals(otherS.Right)
}

func (s Sum) String() string {
	left := fmt.Sprint(s.Left)
	switch l := s.Left.(type) {
	case Pi:
		if !l.isDependent() {
			left = "(" + left + ")"
		}
	case Lambda, Let, Sum:
		left = "(" + left + ")"
	}

	right := fmt.Sprint(s.Right)
	switch r := s.Right.(type) {
	case Pi:
		if !r.isDependent() {
			right = "(" + right + ")"
		}
	case Lambda, Let:
		right = "(" + right + ")"
	}

	return left + " || " + right
}

func (s Sum) MapSubExprs(fn func(Expr) Expr) Expr {
	return Sum{Left: fn(s.Left), Right: fn(s.Right)}
}

type Inr struct {
	Value Expr
}

func (i Inr) InferType(ctx *Context) (Expr, error) {
	return nil, CannotInferError{
		Expr:   i,
		Reason: "inr requires an expected Sum type",
	}
}

func (i Inr) HasType(ctx *Context, expected Expr) error {
	sum, ok := expected.(Sum)
	if !ok {
		return TypeMismatchError{
			Expr:     i,
			Got:      expected,
			Sentinel: ErrNotSumType,
		}
	}

	if err := i.Value.HasType(ctx, sum.Right); err != nil {
		return TypeCheckError{
			Expr:     i,
			Expected: expected,
			Detail:   "right injection",
			Err:      err,
		}
	}

	return nil
}

func (i Inr) Equals(other Expr) bool {
	otherI, ok := other.(Inr)
	if !ok {
		return false
	}

	return i.Value.Equals(otherI.Value)
}

func (i Inr) String() string {
	return fmt.Sprintf("inr(%v)", i.Value)
}

func (i Inr) MapSubExprs(fn func(Expr) Expr) Expr {
	return Inr{Value: fn(i.Value)}
}

type Inl struct {
	Value Expr
}

func (i Inl) InferType(ctx *Context) (Expr, error) {
	return nil, CannotInferError{
		Expr:   i,
		Reason: "inl requires an expected Sum type",
	}
}

func (i Inl) HasType(ctx *Context, expected Expr) error {
	sum, ok := expected.(Sum)
	if !ok {
		return TypeMismatchError{
			Expr:     i,
			Got:      expected,
			Sentinel: ErrNotSumType,
		}
	}

	if err := i.Value.HasType(ctx, sum.Left); err != nil {
		return TypeCheckError{
			Expr:     i,
			Expected: expected,
			Detail:   "left injection",
			Err:      err,
		}
	}

	return nil
}

func (i Inl) Equals(other Expr) bool {
	otherI, ok := other.(Inl)
	if !ok {
		return false
	}

	return i.Value.Equals(otherI.Value)
}

func (i Inl) String() string {
	return fmt.Sprintf("inl(%v)", i.Value)
}

func (i Inl) MapSubExprs(fn func(Expr) Expr) Expr {
	return Inl{Value: fn(i.Value)}
}

type Case struct {
	Scrutinee   Expr // A + B
	LeftBranch  Expr // Pi(A, C)
	RightBranch Expr // Pi(B, C)
}

func (c Case) InferType(ctx *Context) (Expr, error) {
	return nil, CannotInferError{
		Expr:   c,
		Reason: "case requires an expected type",
	}
}

func (c Case) HasType(ctx *Context, expected Expr) error {
	scrutineeType, err := c.Scrutinee.InferType(ctx)
	if err != nil {
		return TypeCheckError{
			Expr:     c,
			Expected: expected,
			Detail:   fmt.Sprintf("inferring scrutinee %q", c.Scrutinee),
			Err:      err,
		}
	}

	sum, ok := scrutineeType.(Sum)
	if !ok {
		return InvalidCaseError{
			Case:          c,
			ScrutineeType: scrutineeType,
		}
	}

	shiftedExpected := shift(1, 0, expected)

	if err := c.LeftBranch.HasType(ctx, Pi{sum.Left, shiftedExpected}); err != nil {
		return TypeCheckError{
			Expr:     c,
			Expected: expected,
			Detail:   "left branch",
			Err:      err,
		}
	}

	if err := c.RightBranch.HasType(ctx, Pi{sum.Right, shiftedExpected}); err != nil {
		return TypeCheckError{
			Expr:     c,
			Expected: expected,
			Detail:   "right branch",
			Err:      err,
		}
	}

	return nil
}

func (c Case) Equals(other Expr) bool {
	otherC, ok := other.(Case)
	if !ok {
		return false
	}

	return c.Scrutinee.Equals(otherC.Scrutinee) &&
		c.LeftBranch.Equals(otherC.LeftBranch) &&
		c.RightBranch.Equals(otherC.RightBranch)
}

func (c Case) String() string {
	return fmt.Sprintf("case(%v, %v, %v)", c.Scrutinee, c.LeftBranch, c.RightBranch)
}

func (c Case) MapSubExprs(fn func(Expr) Expr) Expr {
	return Case{Scrutinee: fn(c.Scrutinee), LeftBranch: fn(c.LeftBranch), RightBranch: fn(c.RightBranch)}
}
