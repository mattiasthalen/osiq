// Package osi loads and validates Open Semantic Interchange model files
// against the vendored, pinned OSI schema (see PROVENANCE.md).
package osi

type Document struct {
	Version        string          `json:"version"`
	SemanticModels []SemanticModel `json:"semantic_model"`
}

type SemanticModel struct {
	Name          string         `json:"name"`
	Description   string         `json:"description,omitempty"`
	Datasets      []Dataset      `json:"datasets"`
	Relationships []Relationship `json:"relationships,omitempty"`
	Metrics       []Metric       `json:"metrics,omitempty"`
}

type Dataset struct {
	Name       string     `json:"name"`
	Source     string     `json:"source"`
	PrimaryKey []string   `json:"primary_key,omitempty"`
	UniqueKeys [][]string `json:"unique_keys,omitempty"`
	Fields     []Field    `json:"fields,omitempty"`
}

type Field struct {
	Name       string     `json:"name"`
	Expression Expression `json:"expression"`
	Dimension  *Dimension `json:"dimension,omitempty"`
}

type Dimension struct {
	IsTime bool `json:"is_time"`
}

type Expression struct {
	Dialects []DialectExpression `json:"dialects"`
}

type DialectExpression struct {
	Dialect    string `json:"dialect"`
	Expression string `json:"expression"`
}

type Relationship struct {
	Name        string   `json:"name"`
	From        string   `json:"from"`
	To          string   `json:"to"`
	FromColumns []string `json:"from_columns"`
	ToColumns   []string `json:"to_columns"`
}

type Metric struct {
	Name        string     `json:"name"`
	Expression  Expression `json:"expression"`
	Description string     `json:"description,omitempty"`
}
