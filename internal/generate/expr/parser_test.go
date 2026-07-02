package expr

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseTPCDSMetrics(t *testing.T) {
	// every metric expression in the vendored reference sample must parse
	for _, sql := range []string{
		"SUM(store_sales.ss_ext_sales_price)",
		"SUM(store_sales.ss_net_profit)",
		"SUM(store_sales.ss_ext_sales_price) / COUNT(DISTINCT customer.c_customer_sk)",
		"SUM(store_sales.ss_ext_sales_price) / NULLIF(SUM(store.s_number_employees), 0)",
	} {
		_, err := Parse(sql)
		assert.NoError(t, err, sql)
	}
}

func TestParseShapes(t *testing.T) {
	ast, err := Parse("COUNT(DISTINCT customer.c_customer_sk)")
	require.NoError(t, err)
	f := ast.Left.Left.Func
	require.NotNil(t, f)
	assert.Equal(t, "COUNT", f.Name)
	assert.True(t, f.Distinct)
	require.Len(t, f.Args, 1)
	assert.Equal(t, []string{"customer", "c_customer_sk"}, f.Args[0].Left.Left.Column.Parts)

	ast, err = Parse("1 + 2 * 3")
	require.NoError(t, err)
	require.Len(t, ast.Rest, 1) // + at Expr level
	assert.Equal(t, "+", ast.Rest[0].Op)
	assert.Len(t, ast.Rest[0].Term.Rest, 1) // * bound tighter, inside the Term

	ast, err = Parse("(SUM(a) - SUM(b)) / SUM(c)")
	require.NoError(t, err)
	require.NotNil(t, ast.Left.Left.Paren)

	ast, err = Parse("'it''s'")
	require.NoError(t, err)
	require.NotNil(t, ast.Left.Left.Str)
	assert.Equal(t, "'it''s'", *ast.Left.Left.Str)

	// lowercase keywords parse too
	_, err = Parse("count(distinct x)")
	assert.NoError(t, err)
}

func TestParseRejectsGarbage(t *testing.T) {
	for _, bad := range []string{"", "SUM(", "1 +", "a b", "CASE WHEN x THEN 1 END"} {
		_, err := Parse(bad)
		assert.Error(t, err, bad)
	}
}
