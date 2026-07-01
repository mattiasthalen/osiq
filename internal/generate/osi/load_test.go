package osi

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoadTPCDS(t *testing.T) {
	doc, err := Load(filepath.Join("..", "testdata", "tpcds_semantic_model.yaml"))
	require.NoError(t, err)
	require.Len(t, doc.SemanticModels, 1)
	m := doc.SemanticModels[0]
	assert.Equal(t, "tpcds_retail_model", m.Name)
	assert.Len(t, m.Datasets, 5)
	assert.Len(t, m.Relationships, 4)
	assert.Len(t, m.Metrics, 5)
	// spot-check a computed field survives decoding
	var full string
	for _, ds := range m.Datasets {
		if ds.Name != "customer" {
			continue
		}
		for _, f := range ds.Fields {
			if f.Name == "customer_full_name" {
				full = f.Expression.Dialects[0].Expression
			}
		}
	}
	assert.Equal(t, "c_first_name || ' ' || c_last_name", full)
}

func TestLoadRejectsInvalidDocuments(t *testing.T) {
	cases := map[string]string{
		"wrong version": `
version: 1.0.0
semantic_model:
  - name: m
    datasets: [{name: d, source: a.b.c}]
`,
		"missing datasets": `
version: 0.2.0.dev0
semantic_model:
  - name: m
`,
		"unknown property": `
version: 0.2.0.dev0
semantic_model:
  - name: m
    datasets: [{name: d, source: a.b.c, sneaky: true}]
`,
		"not yaml at all": `{{{`,
	}
	for name, content := range cases {
		t.Run(name, func(t *testing.T) {
			p := filepath.Join(t.TempDir(), "model.osi.yaml")
			require.NoError(t, os.WriteFile(p, []byte(content), 0o644))
			_, err := Load(p)
			assert.Error(t, err)
		})
	}
}

func TestLoadReadsJSONToo(t *testing.T) {
	p := filepath.Join(t.TempDir(), "model.osi.json")
	content := `{"version":"0.2.0.dev0","semantic_model":[{"name":"m","datasets":[{"name":"d","source":"a.b.c"}]}]}`
	require.NoError(t, os.WriteFile(p, []byte(content), 0o644))
	doc, err := Load(p)
	require.NoError(t, err)
	assert.Equal(t, "m", doc.SemanticModels[0].Name)
}
