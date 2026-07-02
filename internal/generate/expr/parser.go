// Package expr parses the bounded ANSI_SQL subset OSI metrics use and
// emits Qlik expressions. Anything outside the subset fails loud.
package expr

import (
	"github.com/alecthomas/participle/v2"
	"github.com/alecthomas/participle/v2/lexer"
)

// Grammar (spec §5):
//
//	Expr      = Term { ("+"|"-") Term }
//	Term      = Factor { ("*"|"/") Factor }
//	Factor    = Number | String | FuncCall | ColumnRef | "(" Expr ")"
//	FuncCall  = Ident "(" [ "DISTINCT" ] [ Expr { "," Expr } ] ")"
//	ColumnRef = Ident [ "." Ident ]
type Expr struct {
	Left *Term     `parser:"@@"`
	Rest []*OpTerm `parser:"@@*"`
}

type OpTerm struct {
	Op   string `parser:"@('+' | '-')"`
	Term *Term  `parser:"@@"`
}

type Term struct {
	Left *Factor     `parser:"@@"`
	Rest []*OpFactor `parser:"@@*"`
}

type OpFactor struct {
	Op     string  `parser:"@('*' | '/')"`
	Factor *Factor `parser:"@@"`
}

type Factor struct {
	Number *string    `parser:"@Number"`
	Str    *string    `parser:"| @String"`
	Func   *FuncCall  `parser:"| @@"`
	Column *ColumnRef `parser:"| @@"`
	Paren  *Expr      `parser:"| '(' @@ ')'"`
}

type FuncCall struct {
	Name     string  `parser:"@Ident '('"`
	Distinct bool    `parser:"@'DISTINCT'?"`
	Args     []*Expr `parser:"(@@ (',' @@)*)? ')'"`
}

type ColumnRef struct {
	Parts []string `parser:"@Ident ('.' @Ident)*"`
}

var sqlLexer = lexer.MustSimple([]lexer.SimpleRule{
	{Name: "String", Pattern: `'(?:[^']|'')*'`}, // SQL single-quote, '' escape
	{Name: "Number", Pattern: `\d+(?:\.\d+)?`},
	{Name: "Ident", Pattern: `[a-zA-Z_][a-zA-Z0-9_]*`},
	{Name: "Punct", Pattern: `[-+*/(),.]`},
	{Name: "Whitespace", Pattern: `\s+`},
})

var parser = participle.MustBuild[Expr](
	participle.Lexer(sqlLexer),
	participle.Elide("Whitespace"),
	participle.UseLookahead(2),          // Ident '(' → FuncCall, else ColumnRef
	participle.CaseInsensitive("Ident"), // DISTINCT / distinct
)

// Parse parses one expression from the OSI bounded ANSI_SQL subset.
func Parse(input string) (*Expr, error) {
	return parser.ParseString("", input)
}
