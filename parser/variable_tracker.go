package parser

// variableTracker maps bound variable names to de Bruijn indices (0 = innermost binder).
type variableTracker struct {
	names []string
}

func newVariableTracker() *variableTracker {
	return &variableTracker{
		names: make([]string, 0),
	}
}

// bindVariable pushes a named binder onto the stack.
// Inner binders with the same name shadow outer ones until unbound.
func (v *variableTracker) bindVariable(name string) {
	v.names = append(v.names, name)
}

// bindAnonymous pushes an unnamed binder onto the stack (used for non-dependent -> and &&)
// so outer variables are shifted by +1 inside the right-hand side.
func (v *variableTracker) bindAnonymous() {
	v.names = append(v.names, "")
}

func (v *variableTracker) unbindVariable() {
	if len(v.names) == 0 {
		return
	}
	v.names = v.names[:len(v.names)-1]
}

// getVariableNum returns the de Bruijn index for name and true if bound,
// or (0, false) if name is unbound (indicating a global Atom).
func (v *variableTracker) getVariableNum(name string) (int, bool) {
	if name == "" {
		return 0, false
	}
	for i := len(v.names) - 1; i >= 0; i-- {
		if v.names[i] == name {
			return len(v.names) - 1 - i, true
		}
	}
	return 0, false
}
