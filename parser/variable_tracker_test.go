package parser

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestVariableTracker(t *testing.T) {
	t.Run("empty tracker returns not found and unbind is safe", func(t *testing.T) {
		vt := newVariableTracker()

		_, ok := vt.getVariableNum("x")
		require.False(t, ok)

		// Unbinding an empty tracker should not panic.
		vt.unbindVariable()
		_, ok = vt.getVariableNum("x")
		require.False(t, ok)
	})

	t.Run("de Bruijn index order (0 = innermost)", func(t *testing.T) {
		vt := newVariableTracker()
		vt.bindVariable("x")
		vt.bindVariable("y")
		vt.bindVariable("z")

		idx, ok := vt.getVariableNum("z")
		require.True(t, ok)
		require.Equal(t, 0, idx)

		idx, ok = vt.getVariableNum("y")
		require.True(t, ok)
		require.Equal(t, 1, idx)

		idx, ok = vt.getVariableNum("x")
		require.True(t, ok)
		require.Equal(t, 2, idx)

		_, ok = vt.getVariableNum("unbound")
		require.False(t, ok)

		vt.unbindVariable() // pop z
		_, ok = vt.getVariableNum("z")
		require.False(t, ok)

		idx, ok = vt.getVariableNum("y")
		require.True(t, ok)
		require.Equal(t, 0, idx)

		idx, ok = vt.getVariableNum("x")
		require.True(t, ok)
		require.Equal(t, 1, idx)
	})

	t.Run("shadowing inner binder and restoring outer binder", func(t *testing.T) {
		vt := newVariableTracker()
		vt.bindVariable("x")
		vt.bindVariable("y")
		vt.bindVariable("x") // shadows outer x

		// Inner x is #0, y is #1.
		idx, ok := vt.getVariableNum("x")
		require.True(t, ok)
		require.Equal(t, 0, idx)

		idx, ok = vt.getVariableNum("y")
		require.True(t, ok)
		require.Equal(t, 1, idx)

		// Unbinding inner x restores outer x at #1 (with y at #0).
		vt.unbindVariable()
		idx, ok = vt.getVariableNum("x")
		require.True(t, ok)
		require.Equal(t, 1, idx)

		idx, ok = vt.getVariableNum("y")
		require.True(t, ok)
		require.Equal(t, 0, idx)
	})

	t.Run("anonymous binder shifts outer variables and cannot be looked up", func(t *testing.T) {
		vt := newVariableTracker()
		vt.bindVariable("x")
		vt.bindAnonymous()

		_, ok := vt.getVariableNum("")
		require.False(t, ok)

		idx, ok := vt.getVariableNum("x")
		require.True(t, ok)
		require.Equal(t, 1, idx)

		vt.unbindVariable()
		idx, ok = vt.getVariableNum("x")
		require.True(t, ok)
		require.Equal(t, 0, idx)
	})
}
