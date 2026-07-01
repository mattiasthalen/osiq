package generate

import (
	"path/filepath"
	"testing"

	"github.com/sebdah/goldie/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func run(t *testing.T, model string, conns map[string]string) *Result {
	t.Helper()
	res, err := Run(Options{
		ModelPath:   filepath.Join("testdata", model),
		Connections: conns,
		GeneratedAt: "2026-07-01", // injected: goldens must be deterministic
	})
	require.NoError(t, err)
	return res
}

func TestGenerateGolden(t *testing.T) {
	g := goldie.New(t, goldie.WithFixtureDir(filepath.Join("testdata", "golden")))

	t.Run("orders", func(t *testing.T) {
		res := run(t, "orders.osi.yaml", map[string]string{"sales": "osiq_sales"})
		g.Assert(t, "orders", res.QVS)
		assert.Equal(t, 2, res.Datasets)
		assert.Equal(t, 3, res.Measures)
		assert.Equal(t, 2, res.Dimensions)
		assert.Empty(t, res.Untranslated)
	})

	t.Run("tpcds", func(t *testing.T) {
		res := run(t, "tpcds_semantic_model.yaml", map[string]string{"tpcds": "osiq_tpcds"})
		g.Assert(t, "tpcds", res.QVS)
		assert.Equal(t, 5, res.Datasets)
		assert.Equal(t, 5, res.Measures)
		assert.Empty(t, res.Untranslated)
	})

	t.Run("untranslated", func(t *testing.T) {
		res := run(t, "untranslated.osi.yaml", map[string]string{"sales": "osiq_sales"})
		g.Assert(t, "untranslated", res.QVS)
		require.Len(t, res.Untranslated, 1)
		assert.Equal(t, "vMedianAmount", res.Untranslated[0].Name)
		assert.Contains(t, res.Untranslated[0].Reason, "MEDIAN")
	})
}

func TestGenerateFailsOnBrokenModels(t *testing.T) {
	_, err := Run(Options{ModelPath: filepath.Join("testdata", "orders.osi.yaml")})
	assert.Error(t, err, "no connection mapping and no default must fail loud")

	_, err = Run(Options{ModelPath: "does-not-exist.yaml", DefaultConnection: "c"})
	assert.Error(t, err)
}
