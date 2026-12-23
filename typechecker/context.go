package typechecker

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

func (c *Context) BindVar(t Expr) {
	c.bindings = append(c.bindings, t)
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

	return shift(index+1, 0, c.bindings[len(c.bindings)-1-index]), true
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

func (c *Context) Copy() *Context {
	bindings := make([]Expr, len(c.bindings))
	copy(bindings, c.bindings)

	globals := make(map[string]Expr, len(c.globals))
	for k, v := range c.globals {
		globals[k] = v
	}

	return &Context{
		bindings: bindings,
		globals:  globals,
	}
}
