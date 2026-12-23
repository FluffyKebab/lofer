package typechecker

import "fmt"

type Inductive struct {
	Name         string
	RecursorName string
	Params       []Expr
	Constructors []Constructor
}

type Constructor struct {
	Name string
	Type Expr
}

// Register adds the inductive type, the constructors and the recursor to the context. The
// function errors if the params or one of the constructors are invalid.
func (ind Inductive) Register(ctx *Context) error {
	if err := ind.validateNames(ctx); err != nil {
		return err
	}
	if err := ind.validateConstructors(ctx); err != nil {
		return err
	}

	ind.addDefsIn(ctx)
	return nil
}

func (ind Inductive) getGeneratorType() Expr {
	return createNestedPi(ind.Params, Type{})
}

// validateConstructors validates that:
//  1. all params are types
//  2. all constructors return the inductive type being defined
//  3. all constructors are strictly positive on each domain.
func (ind Inductive) validateConstructors(ctx *Context) error {
	ctx = ctx.Copy()
	for _, p := range ind.Params {
		if err := p.HasType(ctx, Type{}); err != nil {
			return err
		}
		ctx.BindVar(p)
	}

	ctx.AddGlobal(ind.Name, ind.getGeneratorType())
	indRef := Atom{ind.Name}

	for _, c := range ind.Constructors {
		contr := createNestedPi(ind.Params, c.Type)

		if err := contr.HasType(ctx, Type{}); err != nil {
			return err
		}

		domains, ret := unfoldPi(c.Type)

		ctxClone := ctx.Copy()
		for _, d := range domains {
			if !isStrictlyPositive(ctxClone, d, indRef) {
				return fmt.Errorf("argument to constructor is not strictly positive")
			}
			// TODO: remove once higher-order induction hypotheses are supported.
			if _, isPi := d.(Pi); isPi && occurs(ctxClone, indRef, d) {
				return fmt.Errorf("higher-order recursive constructor arguments are not yet supported")
			}

			ctxClone.BindVar(d)
		}

		returnType, _ := unfoldApp(ret)
		if !returnType.Equals(indRef) {
			return fmt.Errorf("constructor %s must return %s", c.Name, ind.Name)
		}
	}

	return nil
}

func (ind Inductive) validateNames(ctx *Context) error {
	seen := make(map[string]bool, len(ind.Constructors)+2)
	check := func(name string) error {
		if _, err := ctx.GetGlobal(name); err == nil {
			return fmt.Errorf("name %q is already defined", name)
		}
		if seen[name] {
			return fmt.Errorf("duplicate name %q in inductive definition %q", name, ind.Name)
		}
		seen[name] = true
		return nil
	}

	if err := check(ind.Name); err != nil {
		return err
	}
	for _, c := range ind.Constructors {
		if err := check(c.Name); err != nil {
			return err
		}
	}
	return check(ind.getRecName())
}

func (ind Inductive) addDefsIn(ctx *Context) {
	for _, c := range ind.Constructors {
		ctx.AddGlobal(c.Name, createNestedPi(ind.Params, c.Type))
	}

	ctx.AddGlobal(ind.Name, ind.getGeneratorType())
	ctx.AddGlobal(ind.getRecName(), ind.getRecursor())
}

// getRecursor returns the type of the recursor for this inductive type. The recursor is a
// function that takes:
//
//  1. The params of the inductive type.
//  2. The motive, which is a function from the params applied to the inductive type to a type.
//  3. One function for each branch.
//  4. A major promise, which is an instance of the params applied to the inductive type.
//
// And returns the major promise applied to the motive.
func (ind Inductive) getRecursor() Expr {
	allArgs := make([]Expr, 0)
	allArgs = append(allArgs, ind.Params...)
	allArgs = append(allArgs, ind.getMotive())

	for _, c := range ind.Constructors {
		allArgs = append(allArgs, ind.getBranchType(c, len(allArgs)))
	}

	allArgs = append(allArgs, ind.getMajorPromise(len(allArgs)))

	return createNestedPi(allArgs, ind.getRecursorReturnType(len(allArgs)))
}

func (ind Inductive) getMotive() Expr {
	return Pi{
		applyVars(Atom{ind.Name}, len(ind.Params), 0),
		Type{},
	}
}

// The brach for a constructor is a function from of all arguments to the constructor and IHs for each
// recursive argument to the motive applied to the constructor applied to the
func (ind Inductive) getBranchType(c Constructor, numPrevArgs int) Expr {
	constructorArgs, _ := unfoldPi(c.Type)
	branchArgs := make([]Expr, 0)

	// The gap to the first param binding.
	gap := numPrevArgs - len(ind.Params)

	// First all arguments to the constructor:
	for i, arg := range constructorArgs {
		// The shift is necessary to make references to the type params correct.
		branchArgs = append(branchArgs, shift(gap, i, arg))
	}

	// The motive is bound after the params, so we get total bound minus number of params.
	motiveIdx := (numPrevArgs + len(branchArgs)) - len(ind.Params) - 1

	// Then IHs for all recursive arguments:
	numIHs := 0
	for i, arg := range constructorArgs {
		if !ind.isRecursiveArg(arg) {
			continue
		}

		fieldIdx := numIHs + len(constructorArgs) - 1 - i
		branchArgs = append(branchArgs, App{Variable{motiveIdx}, Variable{fieldIdx}})
		motiveIdx++
		numIHs++
	}

	// Apply the type arguments to the constructor.
	ctorApp := applyVars(Atom{c.Name}, len(ind.Params), gap+len(branchArgs))

	// Apply the field arguments.
	ctorApp = applyVars(ctorApp, len(constructorArgs), numIHs)

	branchRet := App{Variable{motiveIdx}, ctorApp}
	return createNestedPi(branchArgs, branchRet)
}

func (ind Inductive) getMajorPromise(numPrevArgs int) Expr {
	return applyVars(Atom{ind.Name}, len(ind.Params), numPrevArgs-len(ind.Params))
}

func (ind Inductive) getRecursorReturnType(numPrevArgs int) Expr {
	motiveIndex := numPrevArgs - 1 - len(ind.Params) // The position after the params.
	majorPromiseIndex := 0                           // Last bound variable.

	return App{Variable{motiveIndex}, Variable{majorPromiseIndex}}
}

func (ind Inductive) getRecName() string {
	if ind.RecursorName == "" {
		return ind.Name + ".rec"
	}

	return ind.RecursorName
}

func (ind Inductive) isRecursiveArg(arg Expr) bool {
	head, _ := unfoldApp(arg)
	return head.Equals(Atom{ind.Name})
}

// e is strictly positive with regards to name if and only if both:
//  1. name is never expected as an argument to a function in e
//  2. name only exist by it self or as the head of an application spine
func isStrictlyPositive(ctx *Context, e Expr, name Expr) bool {
	if pi, ok := e.(Pi); ok {
		if occurs(ctx, name, pi.Domain) {
			return false
		}

		return isStrictlyPositive(ctx, pi.Codomain, name)
	}

	fn, args := unfoldApp(e)
	if fn.Equals(name) {
		for _, arg := range args {
			if occurs(ctx, name, arg) {
				return false
			}
		}

		return true
	}

	return !occurs(ctx, name, e)
}

// applyVars creates and Expr where fn is applied to Var(count-1+offset), ..., Var(offset)
func applyVars(fn Expr, count, offset int) Expr {
	res := fn
	for i := count - 1; i >= 0; i-- {
		res = App{Fn: res, Argument: Variable{Index: i + offset}}
	}
	return res
}

// createNestedPi creates and Expr like domains[0] -> (domains[1] -> (... -> body))
func createNestedPi(domains []Expr, body Expr) Expr {
	res := body
	for i := len(domains) - 1; i >= 0; i-- {
		res = Pi{Domain: domains[i], Codomain: res}
	}
	return res
}

func unfoldPi(e Expr) (domains []Expr, ret Expr) {
	for {
		pi, ok := e.(Pi)
		if !ok {
			return domains, e
		}

		domains = append(domains, pi.Domain)
		e = pi.Codomain
	}
}

func unfoldApp(e Expr) (Expr, []Expr) {
	args := make([]Expr, 0)
	for {
		app, ok := e.(App)
		if !ok {
			return e, args
		}

		args = append(args, app.Argument)
		e = app.Fn
	}
}

func occurs(ctx *Context, sub, main Expr) bool {
	if sub.Equals(main) {
		return true
	}

	o := false
	main.MapSubExprs(func(e Expr) Expr {
		if !o && occurs(ctx, sub, e) {
			o = true
		}
		return e
	})
	return o
}
