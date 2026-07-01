package osi

import (
	"fmt"
	"strings"
)

// DialectANSISQL is the preferred expression dialect.
const DialectANSISQL = "ANSI_SQL"

// One returns the single semantic model slice 1 supports, failing loud
// otherwise so nothing is generated for a model the user didn't intend.
func (d *Document) One() (*SemanticModel, error) {
	if n := len(d.SemanticModels); n != 1 {
		names := make([]string, 0, n)
		for _, m := range d.SemanticModels {
			names = append(names, m.Name)
		}
		return nil, fmt.Errorf(
			"slice 1 requires exactly one semantic_model entry, found %d [%s]",
			n, strings.Join(names, ", "))
	}
	return &d.SemanticModels[0], nil
}

// SelectDialect picks ANSI_SQL when present; a single non-ANSI dialect is
// used with a warning; multiple non-ANSI alternatives cannot be chosen.
func SelectDialect(e Expression, owner string) (string, string, error) {
	for _, de := range e.Dialects {
		if de.Dialect == DialectANSISQL {
			return de.Expression, "", nil
		}
	}
	if len(e.Dialects) == 1 {
		de := e.Dialects[0]
		return de.Expression,
			fmt.Sprintf("%s: no ANSI_SQL dialect, using %s", owner, de.Dialect), nil
	}
	return "", "", fmt.Errorf(
		"%s: no ANSI_SQL dialect among %d alternatives, cannot choose", owner, len(e.Dialects))
}

// Index resolves column references in metric expressions to their owning
// dataset, so every emitted reference is QUALIFY-correct.
type Index struct {
	fields map[string]map[string]bool // dataset -> field set
	owners map[string][]string        // field -> datasets declaring it
}

func NewIndex(m *SemanticModel) *Index {
	ix := &Index{
		fields: make(map[string]map[string]bool),
		owners: make(map[string][]string),
	}
	for _, ds := range m.Datasets {
		set := make(map[string]bool, len(ds.Fields))
		for _, f := range ds.Fields {
			set[f.Name] = true
			ix.owners[f.Name] = append(ix.owners[f.Name], ds.Name)
		}
		ix.fields[ds.Name] = set
	}
	return ix
}

// Qualify resolves a 1- or 2-part column reference to "dataset.field".
func (ix *Index) Qualify(parts []string) (string, error) {
	switch len(parts) {
	case 1:
		owners := ix.owners[parts[0]]
		switch len(owners) {
		case 0:
			return "", fmt.Errorf("column %q is not declared as a field in any dataset", parts[0])
		case 1:
			return owners[0] + "." + parts[0], nil
		default:
			return "", fmt.Errorf("column %q is ambiguous, declared in datasets [%s]",
				parts[0], strings.Join(owners, ", "))
		}
	case 2:
		set, ok := ix.fields[parts[0]]
		if !ok {
			return "", fmt.Errorf("dataset %q not found in model", parts[0])
		}
		if !set[parts[1]] {
			return "", fmt.Errorf("field %q not declared in dataset %q", parts[1], parts[0])
		}
		return parts[0] + "." + parts[1], nil
	default:
		return "", fmt.Errorf("column reference %q has %d parts, want column or dataset.column",
			strings.Join(parts, "."), len(parts))
	}
}
