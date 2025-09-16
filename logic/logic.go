package logic

import (
	"go/build/constraint"
	"log"
)

// Normalize returns a normalized form of the constraint expression
// where all negations are pushed down to the tag level using De Morgan's laws.
func Normalize(expr constraint.Expr) constraint.Expr {
	return pushNot(expr, false)
}

// pushNot recursively transforms a constraint expression by pushing negations
// (logical NOTs) down to the leaves of the expression tree, applying De Morgan's laws
// where necessary.
//
// It takes a constraint.Expr and a boolean `negate`, which indicates whether the
// current expression should be negated. When `negate` is true, the function applies
// the logical negation to the expression using the following rules:
//
//   - NOT(NOT(X))          -> X
//   - NOT(A && B)          -> NOT(A) || NOT(B)
//   - NOT(A || B)          -> NOT(A) && NOT(B)
//   - NOT(TagExpr("tag"))  -> NotExpr{TagExpr("tag")}
//
// These transformations Normalize the expression so that all NOTs are applied
// only to individual tag expressions (TagExpr), resulting in a normalized form
// suitable for further analysis (such as converting to disjunctive normal form).
//
// If `negate` is false, the expression is returned unmodified except that its
// children may be recursively normalized.
func pushNot(expr constraint.Expr, negate bool) constraint.Expr {
	switch e := expr.(type) {
	case *constraint.NotExpr:
		return pushNot(e.X, !negate)
	case *constraint.AndExpr:
		if negate {
			return &constraint.OrExpr{
				X: pushNot(e.X, true),
				Y: pushNot(e.Y, true),
			}
		}
		return &constraint.AndExpr{
			X: pushNot(e.X, false),
			Y: pushNot(e.Y, false),
		}
	case *constraint.OrExpr:
		if negate {
			return &constraint.AndExpr{
				X: pushNot(e.X, true),
				Y: pushNot(e.Y, true),
			}
		}
		return &constraint.OrExpr{
			X: pushNot(e.X, false),
			Y: pushNot(e.Y, false),
		}
	case *constraint.TagExpr:
		if negate {
			return &constraint.NotExpr{X: e}
		}
		return e
	default:
		log.Panicf("unhandled constraint type: %T", expr)
	}

	return nil // unreachable
}

// DisjunctiveNormalize converts a normalized constraint Expr into disjunctive normal
// form (DNF). It returns a slice of AND-clauses, where each clause is a slice
// of Expr that must all be true.
func DisjunctiveNormalize(expr constraint.Expr) [][]constraint.Expr {
	switch e := expr.(type) {
	case *constraint.OrExpr:
		left := DisjunctiveNormalize(e.X)
		right := DisjunctiveNormalize(e.Y)
		return append(left, right...)

	case *constraint.AndExpr:
		left := DisjunctiveNormalize(e.X)
		right := DisjunctiveNormalize(e.Y)
		var merged [][]constraint.Expr
		for _, l := range left {
			for _, r := range right {
				merged = append(merged, append(append([]constraint.Expr{}, l...), r...))
			}
		}
		return merged

	default:
		return [][]constraint.Expr{{e}}
	}
}
