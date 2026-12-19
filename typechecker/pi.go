package typechecker

import "fmt"

type Pi struct {
	Domain   Expr
	Codomain Expr
}

func (p Pi) InferType(ctx *Context) (Expr, error) {
	if err := p.Domain.HasType(ctx, Type{}); err != nil {
		return nil, TypeCheckError{
			Expr:   p,
			Detail: fmt.Sprintf("verifying domain %q : Type", p.Domain),
			Err:    err,
		}
	}
	ctx.BindVar(p.Domain)
	defer ctx.UnbindVar()

	if err := p.Codomain.HasType(ctx, Type{}); err != nil {
		return nil, TypeCheckError{
			Expr:   p,
			Detail: fmt.Sprintf("verifying codomain %q : Type", p.Codomain),
			Err:    err,
		}
	}

	return Type{}, nil
}

func (p Pi) HasType(ctx *Context, expected Expr) error {
	return hasType(ctx, p, expected)
}

func (p Pi) Equals(other Expr) bool {
	otherPi, ok := other.(Pi)
	if !ok {
		return false
	}

	return p.Domain.Equals(otherPi.Domain) && p.Codomain.Equals(otherPi.Codomain)
}

func (p Pi) isDependent() bool {
	return usesVar(0, p.Codomain)
}

func (p Pi) String() string {
	if p.isDependent() {
		domain := fmt.Sprint(p.Domain)
		switch p.Domain.(type) {
		case Pi, Sigma, Sum, App, Lambda, Let, Absurd:
			domain = "(" + domain + ")"
		}
		return fmt.Sprintf("Pi: %s(%v)", domain, p.Codomain)
	}

	domain := fmt.Sprint(p.Domain)
	switch d := p.Domain.(type) {
	case Pi:
		if !d.isDependent() {
			domain = "(" + domain + ")"
		}
	case Lambda, Let:
		domain = "(" + domain + ")"
	}

	codomain := p.Codomain
	if codomain != nil {
		codomain = shift(-1, 0, codomain)
	}

	return fmt.Sprintf("%s -> %v", domain, codomain)
}

func (p Pi) MapSubExprs(fn func(Expr) Expr) Expr {
	return Pi{Domain: fn(p.Domain), Codomain: fn(p.Codomain)}
}

type Lambda struct {
	Body Expr
}

func (l Lambda) InferType(ctx *Context) (Expr, error) {
	return nil, CannotInferError{
		Expr:   l,
		Reason: "lambdas require an expected Pi type",
	}
}

func (l Lambda) HasType(ctx *Context, t Expr) error {
	pi, ok := t.(Pi)
	if !ok {
		return TypeMismatchError{
			Expr:     l,
			Got:      t,
			Sentinel: ErrNotPiType,
		}
	}

	ctx.BindVar(pi.Domain)
	defer ctx.UnbindVar()
	if err := l.Body.HasType(ctx, pi.Codomain); err != nil {
		return TypeCheckError{
			Expr:     l,
			Expected: t,
			Detail:   fmt.Sprintf("bound #0 : %v", pi.Domain),
			Err:      err,
		}
	}

	return nil
}

func (l Lambda) Equals(other Expr) bool {
	otherLambda, ok := other.(Lambda)
	if !ok {
		return false
	}

	return l.Body.Equals(otherLambda.Body)
}

func (l Lambda) String() string {
	return fmt.Sprintf("l. %v", l.Body)
}

func (l Lambda) MapSubExprs(fn func(Expr) Expr) Expr {
	return Lambda{Body: fn(l.Body)}
}

type App struct {
	Fn       Expr
	Argument Expr
}

func (a App) InferType(ctx *Context) (Expr, error) {
	funcType, err := a.Fn.InferType(ctx)
	if err != nil {
		return nil, TypeCheckError{
			Expr:   a,
			Detail: fmt.Sprintf("inferring function %q", a.Fn),
			Err:    err,
		}
	}
	lambda, ok := funcType.(Pi)
	if !ok {
		return nil, InvalidApplicationError{
			App:    a,
			FnType: funcType,
		}
	}

	err = a.Argument.HasType(ctx, lambda.Domain)
	if err != nil {
		return nil, TypeCheckError{
			Expr:   a,
			Detail: fmt.Sprintf("checking argument %q against domain %q", a.Argument, lambda.Domain),
			Err:    err,
		}
	}

	return subst(0, a.Argument, lambda.Codomain), nil
}

func (a App) HasType(ctx *Context, expected Expr) error {
	return hasType(ctx, a, expected)
}

func (l App) Equals(other Expr) bool {
	otherApp, ok := other.(App)
	if !ok {
		return false
	}

	return l.Fn.Equals(otherApp.Fn) && l.Argument.Equals(otherApp.Argument)
}

func (a App) String() string {
	fn := fmt.Sprint(a.Fn)
	switch a.Fn.(type) {
	case Lambda, Let, Pi, Sigma, Sum, Absurd:
		fn = "(" + fn + ")"
	}

	arg := fmt.Sprint(a.Argument)
	switch a.Argument.(type) {
	case App, Lambda, Let, Pi, Sigma, Sum, Absurd:
		arg = "(" + arg + ")"
	}

	return fn + " " + arg
}

func (a App) MapSubExprs(fn func(Expr) Expr) Expr {
	return App{Fn: fn(a.Fn), Argument: fn(a.Argument)}
}
