package typechecker

import "fmt"

type Let struct {
	Type  Expr // optional; nil when omitted
	Value Expr
	Body  Expr
}

func (l Let) resolveVarType(ctx *Context) (Expr, error) {
	if l.Type != nil {
		if err := l.Type.HasType(ctx, Type{}); err != nil {
			return nil, TypeCheckError{
				Expr:   l,
				Detail: fmt.Sprintf("verifying let type %q : Type", l.Type),
				Err:    err,
			}
		}

		if err := l.Value.HasType(ctx, l.Type); err != nil {
			return nil, TypeCheckError{
				Expr:   l,
				Detail: fmt.Sprintf("checking let value %q against %q", l.Value, l.Type),
				Err:    err,
			}
		}

		return l.Type, nil
	}

	inferred, err := l.Value.InferType(ctx)
	if err != nil {
		return nil, TypeCheckError{
			Expr:   l,
			Detail: fmt.Sprintf("inferring let value %q", l.Value),
			Err:    err,
		}
	}

	return inferred, nil
}

func (l Let) InferType(ctx *Context) (Expr, error) {
	varType, err := l.resolveVarType(ctx)
	if err != nil {
		return nil, err
	}

	ctx.BindVar(varType)
	defer ctx.UnbindVar()

	bodyType, err := l.Body.InferType(ctx)
	if err != nil {
		return nil, TypeCheckError{
			Expr:   l,
			Detail: fmt.Sprintf("bound #0 : %v", varType),
			Err:    err,
		}
	}

	return subst(0, l.Value, bodyType), nil
}

func (l Let) HasType(ctx *Context, expected Expr) error {
	varType, err := l.resolveVarType(ctx)
	if err != nil {
		return err
	}

	ctx.BindVar(varType)
	defer ctx.UnbindVar()

	shiftedExpected := shift(1, 0, expected)
	if err := l.Body.HasType(ctx, shiftedExpected); err != nil {
		return TypeCheckError{
			Expr:     l,
			Expected: expected,
			Detail:   fmt.Sprintf("bound #0 : %v", varType),
			Err:      err,
		}
	}

	return nil
}

func (l Let) Equals(other Expr) bool {
	otherLet, ok := other.(Let)
	if !ok {
		return false
	}

	if (l.Type == nil) != (otherLet.Type == nil) {
		return false
	}
	if l.Type != nil && !l.Type.Equals(otherLet.Type) {
		return false
	}

	return l.Value.Equals(otherLet.Value) && l.Body.Equals(otherLet.Body)
}

func (l Let) String() string {
	if l.Type != nil {
		return fmt.Sprintf("let : %v = %v; %v", l.Type, l.Value, l.Body)
	}
	return fmt.Sprintf("let = %v; %v", l.Value, l.Body)
}

func (l Let) MapSubExprs(fn func(Expr) Expr) Expr {
	var mappedType Expr
	if l.Type != nil {
		mappedType = fn(l.Type)
	}
	return Let{
		Type:  mappedType,
		Value: fn(l.Value),
		Body:  fn(l.Body),
	}
}
