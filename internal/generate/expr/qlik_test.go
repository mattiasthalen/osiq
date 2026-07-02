package expr

import (
	"errors"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// fakeResolver qualifies 1-part refs to "owner.<col>" and passes 2-part refs through.
type fakeResolver struct{}

func (fakeResolver) Qualify(parts []string) (string, error) {
	if len(parts) == 1 {
		return "owner." + parts[0], nil
	}
	return strings.Join(parts, "."), nil
}

func emit(t *testing.T, sql string) (string, error) {
	t.Helper()
	ast, err := Parse(sql)
	require.NoError(t, err, sql)
	return EmitQlik(ast, fakeResolver{})
}

func TestEmitQlik(t *testing.T) {
	cases := map[string]string{
		"SUM(store_sales.ss_ext_sales_price)":                                            "Sum(store_sales.ss_ext_sales_price)",
		"SUM(store_sales.ss_ext_sales_price) / COUNT(DISTINCT customer.c_customer_sk)":   "Sum(store_sales.ss_ext_sales_price)/Count(distinct customer.c_customer_sk)",
		"SUM(store_sales.ss_ext_sales_price) / NULLIF(SUM(store.s_number_employees), 0)": "Sum(store_sales.ss_ext_sales_price)/If((Sum(store.s_number_employees))=(0), Null(), (Sum(store.s_number_employees)))",
		"AVG(amount)":                "Avg(owner.amount)",
		"MIN(x) + MAX(y)":            "Min(owner.x)+Max(owner.y)",
		"(SUM(a) - SUM(b)) / SUM(c)": "(Sum(owner.a)-Sum(owner.b))/Sum(owner.c)",
		"COUNT(order_id) * 1.5":      "Count(owner.order_id)*1.5",
		"MIN('a''b')":                "Min('a''b')", // string literal passes through, SQL escape == Qlik escape
		"count(distinct x)":          "Count(distinct owner.x)",
	}
	for sql, want := range cases {
		got, err := emit(t, sql)
		require.NoError(t, err, sql)
		assert.Equal(t, want, got, sql)
	}
}

func TestEmitQlikFailsLoud(t *testing.T) {
	for _, sql := range []string{
		"MEDIAN(x)",            // unsupported function
		"NULLIF(a, b, c)",      // wrong arity
		"SUM(DISTINCT nope())", // unsupported nested function
	} {
		_, err := emit(t, sql)
		require.Error(t, err, sql)
		var ue *UntranslatedError
		assert.True(t, errors.As(err, &ue), "want UntranslatedError for %s, got %v", sql, err)
	}
}

func TestEmitQlikPropagatesResolverErrors(t *testing.T) {
	ast, err := Parse("SUM(a.b.c)") // 3-part ref: resolver rejects
	require.NoError(t, err)
	_, err = EmitQlik(ast, resolverFunc(func(parts []string) (string, error) {
		return "", errors.New("boom")
	}))
	assert.ErrorContains(t, err, "boom")
}

type resolverFunc func([]string) (string, error)

func (f resolverFunc) Qualify(parts []string) (string, error) { return f(parts) }
