package typechecker

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestContext(t *testing.T) {
	t.Run("bind, lookup, and unbind order (de Bruijn indices)", func(t *testing.T) {
		ctx := EmptyContext()

		_, ok := ctx.GetVarType(0)
		require.False(t, ok)
		_, ok = ctx.GetVarType(-1)
		require.False(t, ok)

		// Unbind on empty context should not panic.
		ctx.UnbindVar()

		ctx.BindVar(Atom{"A"})
		ctx.BindVar(Atom{"B"})

		// Index 0 is the most recently bound variable (B); index 1 is the outer variable (A).
		v0, ok := ctx.GetVarType(0)
		require.True(t, ok)
		require.Equal(t, Atom{"B"}, v0)

		v1, ok := ctx.GetVarType(1)
		require.True(t, ok)
		require.Equal(t, Atom{"A"}, v1)

		ctx.UnbindVar()
		_, ok = ctx.GetVarType(1)
		require.False(t, ok)
		v0, ok = ctx.GetVarType(0)
		require.True(t, ok)
		require.Equal(t, Atom{"A"}, v0)
	})

	t.Run("lookup shifts free variables in bound types", func(t *testing.T) {
		ctx := EmptyContext()

		// Outer binder: x : Entity
		ctx.BindVar(Atom{"Entity"})
		// Inner binder: h : Human(#0) where #0 refers to x
		ctx.BindVar(App{Atom{"Human"}, Variable{0}})

		// Under both binders, h (#0) has type Human(#1) because x is now at #1.
		hType, ok := ctx.GetVarType(0)
		require.True(t, ok)
		require.True(t, App{Atom{"Human"}, Variable{1}}.Equals(hType), "got %v", hType)

		xType, ok := ctx.GetVarType(1)
		require.True(t, ok)
		require.True(t, Atom{"Entity"}.Equals(xType), "got %v", xType)
	})

	t.Run("lambda cleans up bindings on success and error", func(t *testing.T) {
		ctx := EmptyContext().AddGlobal("A", Type{}).AddGlobal("B", Type{})

		require.NoError(t, Lambda{Variable{0}}.HasType(ctx, Pi{Atom{"A"}, Atom{"A"}}))
		_, ok := ctx.GetVarType(0)
		require.False(t, ok, "binding should be removed after successful check")

		err := Lambda{Lambda{Variable{1}}}.HasType(ctx, Pi{Atom{"A"}, Pi{Atom{"B"}, Atom{"B"}}})
		require.Error(t, err)
		_, ok = ctx.GetVarType(0)
		require.False(t, ok, "bindings should be removed after failed check")
	})

	t.Run("copy creates independent bindings and globals", func(t *testing.T) {
		ctx := EmptyContext().AddGlobal("A", Type{})
		ctx.BindVar(Atom{"A"})

		cloned := ctx.Copy()
		cloned.AddGlobal("B", Type{})
		cloned.BindVar(Atom{"B"})

		// Original context is unaffected by mutations to the copy.
		_, err := ctx.GetGlobal("B")
		require.ErrorIs(t, err, ErrUndefinedGlobal)
		_, ok := ctx.GetVarType(1)
		require.False(t, ok)

		// Copy retains original entries and has its own additions.
		gA, err := cloned.GetGlobal("A")
		require.NoError(t, err)
		require.Equal(t, Type{}, gA)
		gB, err := cloned.GetGlobal("B")
		require.NoError(t, err)
		require.Equal(t, Type{}, gB)

		v0, ok := cloned.GetVarType(0)
		require.True(t, ok)
		require.Equal(t, Atom{"B"}, v0)
		v1, ok := cloned.GetVarType(1)
		require.True(t, ok)
		require.Equal(t, Atom{"A"}, v1)

		// Unbinding on copy does not affect original.
		cloned.UnbindVar()
		cloned.UnbindVar()
		origV0, ok := ctx.GetVarType(0)
		require.True(t, ok)
		require.Equal(t, Atom{"A"}, origV0)
	})
}
