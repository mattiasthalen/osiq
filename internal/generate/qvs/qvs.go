// Package qvs renders the generated model as a Qlik load script.
package qvs

import (
	"bytes"
	_ "embed"
	"strings"
	"text/template"
)

//go:embed app.qvs.tmpl
var tmplSrc string

type Variable struct{ Name, Expr string }

type Stub struct{ Name, Reason string }

type Table struct {
	Name       string
	LibConnect string   // "" = same connection as previous table, no line
	LoadLines  []string // pre-formatted, incl. trailing commas
	SQL        string   // full "SQL SELECT ...\nFROM ...;" statement
}

type Data struct {
	ModelName   string
	GeneratedAt string
	Tables      []Table
	Measures    []Variable
	Dimensions  []Variable
	Stubs       []Stub
}

var tmpl = template.Must(template.New("app.qvs").Funcs(template.FuncMap{
	// Qlik SET statements are single-quoted; embedded quotes double (spec §5 hazard)
	"qesc": func(s string) string { return strings.ReplaceAll(s, "'", "''") },
}).Parse(tmplSrc))

// Render produces the final app.qvs bytes.
func Render(d Data) ([]byte, error) {
	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, d); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
