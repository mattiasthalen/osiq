package osi

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func loadTPCDSModel(t *testing.T) *SemanticModel {
	t.Helper()
	doc, err := Load(filepath.Join("..", "testdata", "tpcds_semantic_model.yaml"))
	require.NoError(t, err)
	m, err := doc.One()
	require.NoError(t, err)
	return m
}

func TestOneRequiresExactlyOneModel(t *testing.T) {
	m := SemanticModel{Name: "a", Datasets: []Dataset{{Name: "d", Source: "x.y.z"}}}
	_, err := (&Document{SemanticModels: []SemanticModel{m, m}}).One()
	assert.ErrorContains(t, err, "exactly one semantic_model")
	_, err = (&Document{}).One()
	assert.Error(t, err)
	got, err := (&Document{SemanticModels: []SemanticModel{m}}).One()
	require.NoError(t, err)
	assert.Equal(t, "a", got.Name)
}

func TestSelectDialect(t *testing.T) {
	ansi := Expression{Dialects: []DialectExpression{
		{Dialect: "SNOWFLAKE", Expression: "sf"},
		{Dialect: "ANSI_SQL", Expression: "ok"},
	}}
	sql, warn, err := SelectDialect(ansi, "metric m")
	require.NoError(t, err)
	assert.Equal(t, "ok", sql)
	assert.Empty(t, warn)

	single := Expression{Dialects: []DialectExpression{{Dialect: "SNOWFLAKE", Expression: "sf"}}}
	sql, warn, err = SelectDialect(single, "metric m")
	require.NoError(t, err)
	assert.Equal(t, "sf", sql)
	assert.Contains(t, warn, "SNOWFLAKE")

	multi := Expression{Dialects: []DialectExpression{
		{Dialect: "SNOWFLAKE", Expression: "sf"},
		{Dialect: "MDX", Expression: "mdx"},
	}}
	_, _, err = SelectDialect(multi, "metric m")
	assert.ErrorContains(t, err, "metric m")
}

func TestIndexQualify(t *testing.T) {
	ix := NewIndex(loadTPCDSModel(t))

	q, err := ix.Qualify([]string{"store_sales", "ss_ext_sales_price"})
	require.NoError(t, err)
	assert.Equal(t, "store_sales.ss_ext_sales_price", q)

	// unqualified, unique across datasets -> resolved to owner
	q, err = ix.Qualify([]string{"c_customer_sk"})
	require.NoError(t, err)
	assert.Equal(t, "customer.c_customer_sk", q)

	_, err = ix.Qualify([]string{"nope", "col"})
	assert.ErrorContains(t, err, `dataset "nope"`)

	_, err = ix.Qualify([]string{"store_sales", "nope"})
	assert.ErrorContains(t, err, `"nope"`)

	_, err = ix.Qualify([]string{"a", "b", "c"})
	assert.Error(t, err)

	_, err = ix.Qualify([]string{"no_such_column"})
	assert.Error(t, err)
}

func TestIndexQualifyAmbiguous(t *testing.T) {
	e := Expression{Dialects: []DialectExpression{{Dialect: "ANSI_SQL", Expression: "x"}}}
	m := &SemanticModel{Datasets: []Dataset{
		{Name: "a", Source: "d.s.a", Fields: []Field{{Name: "x", Expression: e}}},
		{Name: "b", Source: "d.s.b", Fields: []Field{{Name: "x", Expression: e}}},
	}}
	_, err := NewIndex(m).Qualify([]string{"x"})
	assert.ErrorContains(t, err, "ambiguous")
}
