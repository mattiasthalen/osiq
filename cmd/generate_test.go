package cmd

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/spf13/pflag"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// resetGenerateCommandState resets generateCmd's own flags (in/out/strict) to
// their registry defaults and clears the root --config value.
//
// generateCmd (like all package-level commands, see cmd/generate.go) is a
// singleton created once at package init and reused for every test in this
// binary's RootCmd.Execute() calls. pflag.FlagSet.Parse is additive: it only
// touches flags mentioned in the current argument list, so a flag set by one
// test (e.g. --out in TestGenerateCommandWritesQVS) stays Changed=true with
// its stale value for every later test that omits it. This mirrors the reset
// dev_config_test.go performs on its own package-level flag vars before each
// RootCmd.Execute() (see cmd/dev_config_test.go "Reset flags to avoid test
// pollution").
func resetGenerateCommandState(t *testing.T) {
	t.Helper()
	cfgFile = ""
	generateCmd.Flags().VisitAll(func(f *pflag.Flag) {
		_ = f.Value.Set(f.DefValue)
		f.Changed = false
	})
}

func writeOsiqConfig(t *testing.T) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "osiq.yaml")
	require.NoError(t, os.WriteFile(p, []byte(`
app:
  connections:
    tpcds: osiq_tpcds
    sales: osiq_sales
`), 0o644))
	return p
}

func TestGenerateCommandWritesQVS(t *testing.T) {
	resetGenerateCommandState(t)
	cfg := writeOsiqConfig(t)
	out := filepath.Join(t.TempDir(), "app.qvs")
	model := filepath.Join("..", "internal", "generate", "testdata", "tpcds_semantic_model.yaml")

	var stdout, stderr bytes.Buffer
	RootCmd.SetOut(&stdout)
	RootCmd.SetErr(&stderr)
	RootCmd.SetArgs([]string{"generate", "--config", cfg, "--in", model, "--out", out})
	err := RootCmd.Execute()
	require.NoError(t, err, stderr.String())

	qvs, err := os.ReadFile(out)
	require.NoError(t, err)
	assert.Contains(t, string(qvs), "///$tab Data Model")
	assert.Contains(t, string(qvs), "SET vTotalSales")
	assert.Contains(t, stderr.String(), "5 measures")
}

func TestGenerateCommandStrictFailsOnUntranslated(t *testing.T) {
	resetGenerateCommandState(t)
	cfg := writeOsiqConfig(t)
	model := filepath.Join("..", "internal", "generate", "testdata", "untranslated.osi.yaml")

	RootCmd.SetArgs([]string{"generate", "--config", cfg, "--in", model})
	err := RootCmd.Execute()
	assert.ErrorContains(t, err, "untranslated")

	RootCmd.SetArgs([]string{"generate", "--config", cfg, "--in", model, "--strict=false"})
	assert.NoError(t, RootCmd.Execute())
}

func TestGenerateCommandRequiresInput(t *testing.T) {
	resetGenerateCommandState(t)
	RootCmd.SetArgs([]string{"generate"})
	assert.ErrorContains(t, RootCmd.Execute(), "--in")
}
