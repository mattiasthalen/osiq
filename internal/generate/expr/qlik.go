package expr

import (
	"fmt"
	"strings"
)

// Resolver qualifies a 1- or 2-part column reference to its emitted form.
// osi.Index satisfies this.
type Resolver interface {
	Qualify(parts []string) (string, error)
}

// UntranslatedError marks an expression osiq refuses to guess a Qlik
// translation for. Callers turn it into an OSIQ-UNTRANSLATED stub.
type UntranslatedError struct {
	Reason string
}

func (e *UntranslatedError) Error() string { return "untranslated: " + e.Reason }

// funcMap holds the supported aggregate translations, ANSI_SQL → Qlik.
var funcMap = map[string]string{
	"SUM":   "Sum",
	"COUNT": "Count",
	"AVG":   "Avg",
	"MIN":   "Min",
	"MAX":   "Max",
}

// EmitQlik renders a parsed subset expression as a Qlik expression.
func EmitQlik(e *Expr, r Resolver) (string, error) {
	return emitExpr(e, r)
}

func emitExpr(e *Expr, r Resolver) (string, error) {
	out, err := emitTerm(e.Left, r)
	if err != nil {
		return "", err
	}
	for _, t := range e.Rest {
		rhs, err := emitTerm(t.Term, r)
		if err != nil {
			return "", err
		}
		out += t.Op + rhs
	}
	return out, nil
}

func emitTerm(t *Term, r Resolver) (string, error) {
	out, err := emitFactor(t.Left, r)
	if err != nil {
		return "", err
	}
	for _, f := range t.Rest {
		rhs, err := emitFactor(f.Factor, r)
		if err != nil {
			return "", err
		}
		out += f.Op + rhs
	}
	return out, nil
}

func emitFactor(f *Factor, r Resolver) (string, error) {
	switch {
	case f.Number != nil:
		return *f.Number, nil
	case f.Str != nil:
		return *f.Str, nil // SQL '' escaping is also Qlik's; verbatim
	case f.Func != nil:
		return emitFunc(f.Func, r)
	case f.Column != nil:
		return r.Qualify(f.Column.Parts)
	case f.Paren != nil:
		inner, err := emitExpr(f.Paren, r)
		if err != nil {
			return "", err
		}
		return "(" + inner + ")", nil
	default:
		return "", &UntranslatedError{Reason: "empty factor (parser bug?)"}
	}
}

func emitFunc(fc *FuncCall, r Resolver) (string, error) {
	upper := strings.ToUpper(fc.Name)

	if upper == "NULLIF" {
		if len(fc.Args) != 2 || fc.Distinct {
			return "", &UntranslatedError{
				Reason: fmt.Sprintf("NULLIF expects exactly 2 plain arguments, got %d", len(fc.Args)),
			}
		}
		a, err := emitExpr(fc.Args[0], r)
		if err != nil {
			return "", err
		}
		b, err := emitExpr(fc.Args[1], r)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("If((%s)=(%s), Null(), (%s))", a, b, a), nil
	}

	qlikName, ok := funcMap[upper]
	if !ok {
		return "", &UntranslatedError{Reason: fmt.Sprintf("unsupported function %s", fc.Name)}
	}
	args := make([]string, 0, len(fc.Args))
	for _, a := range fc.Args {
		s, err := emitExpr(a, r)
		if err != nil {
			return "", err
		}
		args = append(args, s)
	}
	inner := strings.Join(args, ", ")
	if fc.Distinct {
		inner = "distinct " + inner
	}
	return qlikName + "(" + inner + ")", nil
}
