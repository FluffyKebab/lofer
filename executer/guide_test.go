package executer

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestGuideFilesTypeCheck(t *testing.T) {
	files, err := filepath.Glob(filepath.Join("..", "docs", "guide", "*.lofer"))
	require.NoError(t, err)
	require.NotEmpty(t, files, "expected at least one .lofer file in docs/guide")

	for _, file := range files {
		t.Run(filepath.Base(file), func(t *testing.T) {
			results := ExecuteFile(file)
			require.NotEmpty(t, results)
			for i, res := range results {
				require.NoError(t, res.GetError(), "statement %d: %s", i, res)
			}
		})
	}
}
