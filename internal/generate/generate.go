// Package generate orchestrates the osiq pipeline:
// OSI model → validate → plan → translate metrics → render app.qvs.
package generate

import (
	"errors"
	"fmt"
	"strings"

	"github.com/mattiasthalen/osiq/internal/generate/expr"
	"github.com/mattiasthalen/osiq/internal/generate/osi"
	"github.com/mattiasthalen/osiq/internal/generate/qlik"
	"github.com/mattiasthalen/osiq/internal/generate/qvs"
)

type Options struct {
	ModelPath         string
	Connections       map[string]string
	DefaultConnection string
	GeneratedAt       string // YYYY-MM-DD; injected so goldens stay deterministic
}

type Stub struct{ Name, Reason string }

type Result struct {
	QVS          []byte
	Datasets     int
	Measures     int
	Dimensions   int
	Untranslated []Stub
	Warnings     []string
}

// Run executes the full pipeline. Untranslated metrics become stubs in the
// output and in Result; the caller decides whether that is fatal (--strict).
func Run(opts Options) (*Result, error) {
	doc, err := osi.Load(opts.ModelPath)
	if err != nil {
		return nil, err
	}
	model, err := doc.One()
	if err != nil {
		return nil, err
	}
	index := osi.NewIndex(model)

	plans, warnings, err := qlik.Plan(model, qlik.Config{
		Connections:       opts.Connections,
		DefaultConnection: opts.DefaultConnection,
	})
	if err != nil {
		return nil, err
	}

	res := &Result{Warnings: warnings, Datasets: len(plans)}
	data := qvs.Data{ModelName: model.Name, GeneratedAt: opts.GeneratedAt}
	varNames := make(map[string]string) // emitted name -> origin, collision guard

	claim := func(name, origin string) error {
		if prev, taken := varNames[name]; taken {
			return fmt.Errorf("variable name collision: %s and %s both emit %s", prev, origin, name)
		}
		varNames[name] = origin
		return nil
	}

	prevConn := ""
	for _, p := range plans {
		t := qvs.Table{Name: p.Name}
		if p.Connection != prevConn {
			t.LibConnect = p.Connection
			prevConn = p.Connection
		}
		for i, li := range p.Load {
			line := li.Column
			if li.As != "" {
				line = fmt.Sprintf("%s AS [%s]", li.Column, li.As)
			}
			if i < len(p.Load)-1 {
				line += ","
			}
			t.LoadLines = append(t.LoadLines, line)
		}
		sel := make([]string, 0, len(p.Select))
		for _, si := range p.Select {
			if si.As != "" {
				sel = append(sel, si.Expr+" AS "+si.As)
			} else {
				sel = append(sel, si.Expr)
			}
		}
		t.SQL = fmt.Sprintf("SQL SELECT %s\nFROM %s;", strings.Join(sel, ", "), p.Source)
		data.Tables = append(data.Tables, t)

		for _, f := range p.DimFields {
			name := "vDim" + pascalCase(f)
			if err := claim(name, fmt.Sprintf("dimension field %s.%s", p.Name, f)); err != nil {
				return nil, err
			}
			data.Dimensions = append(data.Dimensions, qvs.Variable{Name: name, Expr: p.Name + "." + f})
			res.Dimensions++
		}
	}

	for _, m := range model.Metrics {
		name := "v" + pascalCase(m.Name)
		if err := claim(name, "metric "+m.Name); err != nil {
			return nil, err
		}
		sql, warn, err := osi.SelectDialect(m.Expression, "metric "+m.Name)
		if err != nil {
			return nil, err
		}
		if warn != "" {
			res.Warnings = append(res.Warnings, warn)
		}
		qlikExpr, err := translate(sql, index)
		if err != nil {
			var ue *expr.UntranslatedError
			if errors.As(err, &ue) {
				stub := Stub{Name: name, Reason: ue.Reason}
				res.Untranslated = append(res.Untranslated, stub)
				data.Stubs = append(data.Stubs, qvs.Stub(stub))
				continue
			}
			return nil, fmt.Errorf("metric %s: %w", m.Name, err)
		}
		data.Measures = append(data.Measures, qvs.Variable{Name: name, Expr: qlikExpr})
		res.Measures++
	}

	out, err := qvs.Render(data)
	if err != nil {
		return nil, fmt.Errorf("rendering app.qvs: %w", err)
	}
	res.QVS = out
	return res, nil
}

func translate(sql string, r expr.Resolver) (string, error) {
	ast, err := expr.Parse(sql)
	if err != nil {
		// outside the bounded subset -> untranslated, not a crash
		return "", &expr.UntranslatedError{Reason: fmt.Sprintf("does not parse in the slice-1 subset: %v", err)}
	}
	return expr.EmitQlik(ast, r)
}

// pascalCase converts snake_case to PascalCase: d_quarter_name -> DQuarterName.
func pascalCase(s string) string {
	var b strings.Builder
	for _, part := range strings.Split(s, "_") {
		if part == "" {
			continue
		}
		r := []rune(part)
		b.WriteString(strings.ToUpper(string(r[0])))
		b.WriteString(string(r[1:]))
	}
	return b.String()
}
