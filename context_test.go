package lofer

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestContext(t *testing.T) {
	t.Run("bind, lookup, and unbind order", func(t *testing.T) {
		ctx := EmptyContext()

		_, ok := ctx.GetVarType(0)
		require.False(t, ok)
		_, ok = ctx.GetVarType(-1)
		require.False(t, ok)

		// Unbind on empty context should not panic.
		ctx.UnbindVar()

		idx0 := ctx.BindVar(Atom{"A"})
		idx1 := ctx.BindVar(Atom{"B"})
		require.Equal(t, 0, idx0)
		require.Equal(t, 1, idx1)

		v0, ok := ctx.GetVarType(0)
		require.True(t, ok)
		require.Equal(t, Atom{"A"}, v0)

		v1, ok := ctx.GetVarType(1)
		require.True(t, ok)
		require.Equal(t, Atom{"B"}, v1)

		ctx.UnbindVar()
		_, ok = ctx.GetVarType(1)
		require.False(t, ok)
		v0, ok = ctx.GetVarType(0)
		require.True(t, ok)
		require.Equal(t, Atom{"A"}, v0)
	})

	t.Run("lambda cleans up bindings on success and error", func(t *testing.T) {
		ctx := EmptyContext().AddGlobal("A", Universe{}).AddGlobal("B", Universe{})

		require.NoError(t, Lambda{Variable{0}}.HasType(ctx, Pi{Atom{"A"}, Atom{"A"}}))
		_, ok := ctx.GetVarType(0)
		require.False(t, ok, "binding should be removed after successful check")

		err := Lambda{Lambda{Variable{0}}}.HasType(ctx, Pi{Atom{"A"}, Pi{Atom{"B"}, Atom{"B"}}})
		require.Error(t, err)
		_, ok = ctx.GetVarType(0)
		require.False(t, ok, "bindings should be removed after failed check")
	})
}
