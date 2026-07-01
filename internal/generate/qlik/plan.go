// Package qlik turns an OSI semantic model into per-dataset load plans that
// realize the key-rename + QUALIFY associative strategy (spec §6).
package qlik

import (
	"fmt"
	"strings"

	"github.com/mattiasthalen/osiq/internal/generate/osi"
)

// Config maps OSI source databases to Qlik LIB CONNECT names (spec §7).
type Config struct {
	Connections       map[string]string
	DefaultConnection string
}

// SelectItem is one column of the SQL SELECT pushdown. As=="" means the
// expression is the plain column name and needs no alias.
type SelectItem struct {
	Expr string
	As   string
}

// LoadItem is one line of the Qlik LOAD. As=="" keeps the column name.
type LoadItem struct {
	Column string
	As     string
}

// TablePlan is everything the emitter needs for one dataset.
type TablePlan struct {
	Name       string
	Connection string
	Source     string
	Select     []SelectItem
	Load       []LoadItem
	DimFields  []string
}

// KeyName builds the shared synthetic key field for a relationship.
func KeyName(r osi.Relationship) string {
	return fmt.Sprintf("%%Key_%s__%s", r.From, r.To)
}

// Plan builds one TablePlan per dataset, in model order. The second return
// value carries non-fatal warnings (dialect fallbacks).
func Plan(m *osi.SemanticModel, cfg Config) ([]TablePlan, []string, error) {
	var warnings []string

	// dataset -> ordered key loads (column -> %Key alias)
	type keyLoad struct{ column, as string }
	keys := make(map[string][]keyLoad)

	datasetNames := make(map[string]bool, len(m.Datasets))
	for _, ds := range m.Datasets {
		datasetNames[ds.Name] = true
	}

	for _, r := range m.Relationships {
		if len(r.FromColumns) != 1 || len(r.ToColumns) != 1 {
			return nil, nil, fmt.Errorf(
				"relationship %q: composite keys (%d from, %d to columns) are deferred to slice 2",
				r.Name, len(r.FromColumns), len(r.ToColumns))
		}
		if !datasetNames[r.From] {
			return nil, nil, fmt.Errorf("relationship %q: dataset %q not found in model", r.Name, r.From)
		}
		if !datasetNames[r.To] {
			return nil, nil, fmt.Errorf("relationship %q: dataset %q not found in model", r.Name, r.To)
		}
		keys[r.From] = append(keys[r.From], keyLoad{r.FromColumns[0], KeyName(r)})
		keys[r.To] = append(keys[r.To], keyLoad{r.ToColumns[0], KeyName(r)})
	}

	plans := make([]TablePlan, 0, len(m.Datasets))
	for _, ds := range m.Datasets {
		parts := strings.Split(ds.Source, ".")
		if len(parts) != 3 {
			return nil, nil, fmt.Errorf(
				"dataset %q: source %q is not db.schema.table (query sources are deferred to slice 2)",
				ds.Name, ds.Source)
		}
		db := parts[0]
		conn, ok := cfg.Connections[db]
		if !ok {
			conn = cfg.DefaultConnection
		}
		if conn == "" {
			return nil, nil, fmt.Errorf(
				"dataset %q: database %q has no connection mapping and no default_connection is set",
				ds.Name, db)
		}

		p := TablePlan{Name: ds.Name, Connection: conn, Source: ds.Source}
		fieldExpr := make(map[string]string, len(ds.Fields))
		selected := make(map[string]bool)

		for _, f := range ds.Fields {
			sql, warn, err := osi.SelectDialect(f.Expression, fmt.Sprintf("field %s.%s", ds.Name, f.Name))
			if err != nil {
				return nil, nil, err
			}
			if warn != "" {
				warnings = append(warnings, warn)
			}
			fieldExpr[f.Name] = sql
			si := SelectItem{Expr: sql}
			if sql != f.Name {
				si.As = f.Name
			}
			p.Select = append(p.Select, si)
			selected[f.Name] = true
			p.Load = append(p.Load, LoadItem{Column: f.Name})
			if f.Dimension != nil {
				p.DimFields = append(p.DimFields, f.Name)
			}
		}

		for _, k := range keys[ds.Name] {
			if expr, isField := fieldExpr[k.column]; isField {
				if expr != k.column {
					return nil, nil, fmt.Errorf(
						"dataset %q: relationship column %q is shadowed by a computed field expression %q — deferred to slice 2",
						ds.Name, k.column, expr)
				}
				// column already in the SELECT; LOAD it a second time as the key
			} else if !selected[k.column] {
				p.Select = append(p.Select, SelectItem{Expr: k.column})
				selected[k.column] = true
			}
			p.Load = append(p.Load, LoadItem{Column: k.column, As: k.as})
		}

		if len(p.Load) == 0 {
			return nil, nil, fmt.Errorf(
				"dataset %q has no fields and no relationship keys — nothing to load", ds.Name)
		}

		plans = append(plans, p)
	}
	return plans, warnings, nil
}
