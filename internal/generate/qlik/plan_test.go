package qlik

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mattiasthalen/osiq/internal/generate/osi"
)

func loadTPCDS(t *testing.T) *osi.SemanticModel {
	t.Helper()
	doc, err := osi.Load(filepath.Join("..", "testdata", "tpcds_semantic_model.yaml"))
	require.NoError(t, err)
	m, err := doc.One()
	require.NoError(t, err)
	return m
}

func cfg() Config {
	return Config{Connections: map[string]string{"tpcds": "osiq_tpcds"}}
}

func planFor(t *testing.T, plans []TablePlan, name string) TablePlan {
	t.Helper()
	for _, p := range plans {
		if p.Name == name {
			return p
		}
	}
	t.Fatalf("no plan for %s", name)
	return TablePlan{}
}

func TestPlanTPCDS(t *testing.T) {
	plans, warnings, err := Plan(loadTPCDS(t), cfg())
	require.NoError(t, err)
	assert.Empty(t, warnings)
	require.Len(t, plans, 5)

	ss := planFor(t, plans, "store_sales")
	assert.Equal(t, "osiq_tpcds", ss.Connection)
	assert.Equal(t, "tpcds.public.store_sales", ss.Source)

	// 8 declared fields + 4 FK double-loads (every FK is also a field)
	assert.Len(t, ss.Load, 12)
	keyed := map[string]string{}
	for _, li := range ss.Load {
		if li.As != "" {
			keyed[li.As] = li.Column
		}
	}
	assert.Equal(t, map[string]string{
		"%Key_store_sales__date_dim": "ss_sold_date_sk",
		"%Key_store_sales__customer": "ss_customer_sk",
		"%Key_store_sales__item":     "ss_item_sk",
		"%Key_store_sales__store":    "ss_store_sk",
	}, keyed)

	// computed field pushes down with an alias; plain fields don't
	cust := planFor(t, plans, "customer")
	var fullName *SelectItem
	for i := range cust.Select {
		if cust.Select[i].As == "customer_full_name" {
			fullName = &cust.Select[i]
		}
	}
	require.NotNil(t, fullName)
	assert.Equal(t, "c_first_name || ' ' || c_last_name", fullName.Expr)

	// to-side key double-loads as well
	var custKeys int
	for _, li := range cust.Load {
		if li.As == "%Key_store_sales__customer" {
			custKeys++
		}
	}
	assert.Equal(t, 1, custKeys)

	// dimension fields recorded (date_dim: all 5 fields carry dimension blocks)
	dd := planFor(t, plans, "date_dim")
	assert.Len(t, dd.DimFields, 5)
}

func TestPlanFailsLoud(t *testing.T) {
	e := func(s string) osi.Expression {
		return osi.Expression{Dialects: []osi.DialectExpression{{Dialect: "ANSI_SQL", Expression: s}}}
	}

	t.Run("composite relationship keys are deferred", func(t *testing.T) {
		m := &osi.SemanticModel{
			Datasets: []osi.Dataset{
				{Name: "a", Source: "d.s.a", Fields: []osi.Field{{Name: "x", Expression: e("x")}, {Name: "y", Expression: e("y")}}},
				{Name: "b", Source: "d.s.b", Fields: []osi.Field{{Name: "x", Expression: e("x")}, {Name: "y", Expression: e("y")}}},
			},
			Relationships: []osi.Relationship{{Name: "r", From: "a", To: "b",
				FromColumns: []string{"x", "y"}, ToColumns: []string{"x", "y"}}},
		}
		_, _, err := Plan(m, cfg2("d"))
		assert.ErrorContains(t, err, "composite")
	})

	t.Run("unmapped database without default", func(t *testing.T) {
		m := &osi.SemanticModel{Datasets: []osi.Dataset{{Name: "a", Source: "other.s.a"}}}
		_, _, err := Plan(m, Config{Connections: map[string]string{"d": "c"}})
		assert.ErrorContains(t, err, "other")
	})

	t.Run("default connection fills the gap", func(t *testing.T) {
		m := &osi.SemanticModel{Datasets: []osi.Dataset{
			{Name: "a", Source: "other.s.a", Fields: []osi.Field{{Name: "x", Expression: e("x")}}},
		}}
		plans, _, err := Plan(m, Config{DefaultConnection: "fallback"})
		require.NoError(t, err)
		assert.Equal(t, "fallback", plans[0].Connection)
	})

	t.Run("query source is deferred", func(t *testing.T) {
		m := &osi.SemanticModel{Datasets: []osi.Dataset{{Name: "a", Source: "select 1"}}}
		_, _, err := Plan(m, Config{DefaultConnection: "c"})
		assert.ErrorContains(t, err, "db.schema.table")
	})

	t.Run("one column serving two relationships loads twice", func(t *testing.T) {
		// spec §12: a model with two relationships sharing a column needs a test
		m := &osi.SemanticModel{
			Datasets: []osi.Dataset{
				{Name: "a", Source: "d.s.a", Fields: []osi.Field{{Name: "k", Expression: e("k")}}},
				{Name: "b", Source: "d.s.b", Fields: []osi.Field{{Name: "k", Expression: e("k")}}},
				{Name: "c", Source: "d.s.c", Fields: []osi.Field{{Name: "k", Expression: e("k")}}},
			},
			Relationships: []osi.Relationship{
				{Name: "r1", From: "a", To: "b", FromColumns: []string{"k"}, ToColumns: []string{"k"}},
				{Name: "r2", From: "a", To: "c", FromColumns: []string{"k"}, ToColumns: []string{"k"}},
			},
		}
		plans, _, err := Plan(m, cfg2("d"))
		require.NoError(t, err)
		a := planFor(t, plans, "a")
		var keyAliases []string
		for _, li := range a.Load {
			if li.As != "" {
				keyAliases = append(keyAliases, li.As)
			}
		}
		assert.Equal(t, []string{"%Key_a__b", "%Key_a__c"}, keyAliases)
		// the source column is selected once, loaded three times (itself + 2 keys)
		assert.Len(t, a.Select, 1)
		assert.Len(t, a.Load, 3)
	})

	t.Run("relationship column shadowed by computed field", func(t *testing.T) {
		m := &osi.SemanticModel{
			Datasets: []osi.Dataset{
				{Name: "a", Source: "d.s.a", Fields: []osi.Field{{Name: "k", Expression: e("upper(k)")}}},
				{Name: "b", Source: "d.s.b", Fields: []osi.Field{{Name: "k", Expression: e("k")}}},
			},
			Relationships: []osi.Relationship{{Name: "r", From: "a", To: "b",
				FromColumns: []string{"k"}, ToColumns: []string{"k"}}},
		}
		_, _, err := Plan(m, cfg2("d"))
		assert.ErrorContains(t, err, "shadowed")
	})

	t.Run("relationship naming a nonexistent dataset", func(t *testing.T) {
		m := &osi.SemanticModel{
			Datasets: []osi.Dataset{
				{Name: "a", Source: "d.s.a", Fields: []osi.Field{{Name: "k", Expression: e("k")}}},
			},
			Relationships: []osi.Relationship{{Name: "r", From: "a", To: "nope",
				FromColumns: []string{"k"}, ToColumns: []string{"k"}}},
		}
		_, _, err := Plan(m, cfg2("d"))
		assert.ErrorContains(t, err, `dataset "nope" not found`)
	})

	t.Run("dataset with nothing to load", func(t *testing.T) {
		m := &osi.SemanticModel{Datasets: []osi.Dataset{{Name: "empty", Source: "d.s.t"}}}
		_, _, err := Plan(m, cfg2("d"))
		assert.ErrorContains(t, err, "nothing to load")
	})
}

func cfg2(db string) Config {
	return Config{Connections: map[string]string{db: "conn_" + db}}
}
