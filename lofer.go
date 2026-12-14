package lofer

import "fmt"

type Context struct {
	bindings []Expr
	globals  map[string]Expr
}

func EmptyContext() *Context {
	return &Context{
		bindings: make([]Expr, 0),
		globals:  make(map[string]Expr),
	}
}

func (c *Context) BindVar(t Expr) int {
	c.bindings = append(c.bindings, t)
	return len(c.bindings) - 1
}

func (c *Context) UnbindVar() {
	if len(c.bindings) == 0 {
		return
	}

	c.bindings = c.bindings[:len(c.bindings)-1]
}

func (c *Context) GetVarType(index int) (Expr, bool) {
	if index < 0 || index >= len(c.bindings) {
		return nil, false
	}

	return c.bindings[index], true
}

func (c *Context) AddGlobal(name string, t Expr) *Context {
	c.globals[name] = t
	return c
}

func (c *Context) GetGlobal(name string) (Expr, error) {
	if v, ok := c.globals[name]; ok {
		return v, nil
	}

	return nil, UndefinedGlobalError{Name: name}
}

type Expr interface {
	fmt.Stringer
	HasType(ctx *Context, expected Expr) error
	InferType(ctx *Context) (Expr, error)
	Equals(other Expr) bool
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
		return ExpectedPiTypeError{
			Expr: l,
			Got:  t,
		}
	}

	idx := ctx.BindVar(pi.Domain)
	defer ctx.UnbindVar()
	if err := l.Body.HasType(ctx, pi.Codomain); err != nil {
		return TypeCheckError{
			Expr:     l,
			Expected: t,
			Detail:   fmt.Sprintf("bound #%d : %v", idx, pi.Domain),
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
	return fmt.Sprintf("λ. %v", l.Body)
}

type App struct {
	Fn       Expr
	Argument Expr
}

func (a App) InferType(ctx *Context) (Expr, error) {
	argumentType, err := a.Argument.InferType(ctx)
	if err != nil {
		return nil, TypeCheckError{
			Expr:   a,
			Detail: fmt.Sprintf("inferring argument %q", a.Argument),
			Err:    err,
		}
	}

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

	if !lambda.Domain.Equals(argumentType) {
		return nil, TypeCheckError{
			Expr:   a,
			Detail: fmt.Sprintf("checking argument %q (type %v) against domain %q", a.Argument, argumentType, lambda.Domain),
			Err: TypeMismatchError{
				Expr:     a.Argument,
				Expected: lambda.Domain,
				Got:      argumentType,
			},
		}
	}

	return lambda.Codomain, nil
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
	case Lambda, Pi:
		fn = "(" + fn + ")"
	}

	arg := fmt.Sprint(a.Argument)
	switch a.Argument.(type) {
	case App, Lambda, Pi:
		arg = "(" + arg + ")"
	}

	return fn + " " + arg
}

type Pi struct {
	Domain   Expr
	Codomain Expr
}

func (p Pi) InferType(ctx *Context) (Expr, error) {
	return Universe{}, nil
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

func (p Pi) String() string {
	domain := fmt.Sprint(p.Domain)
	switch p.Domain.(type) {
	case Pi, Lambda:
		domain = "(" + domain + ")"
	}

	return fmt.Sprintf("%s -> %v", domain, p.Codomain)
}
