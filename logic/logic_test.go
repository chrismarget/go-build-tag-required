package logic_test

import (
	"github.com/chrismarget/go-build-tag-required/logic"
	"go/build/constraint"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNormalize(t *testing.T) {
	type testCase struct {
		expr     string
		expected string
	}

	testCases := map[string]testCase{
		"a": {
			expr:     "//go:build a",
			expected: "a",
		},
		"a_or_b": {
			expr:     "//go:build a || b",
			expected: "a || b",
		},
		"a_or_!a": {
			expr:     "//go:build a || !a",
			expected: "a || !a",
		},
		"a_or_!b": {
			expr:     "//go:build a || !b",
			expected: "a || !b",
		},
		"!(a && b)": {
			expr:     "//go:build !(a && b)",
			expected: "!a || !b",
		},
		"!(a && b) || (a && c)": {
			expr:     "//go:build !(a && b) || (a && c)",
			expected: "!a || !b || (a && c)",
		},
	}

	for tName, tCase := range testCases {
		t.Run(tName, func(t *testing.T) {
			t.Parallel()

			expr, err := constraint.Parse(tCase.expr)
			require.NoError(t, err)

			expr = logic.Normalize(expr)

			require.Equal(t, tCase.expected, expr.String())
		})
	}
}

func TestExtractDNF(t *testing.T) {
	type testCase struct {
		expr        string
		expectedstr string
	}

	testCases := map[string]testCase{
		"a": {
			expr:        "//go:build a",
			expectedstr: "a",
		},
		"b": {
			expr:        "//go:build (a || b) && (c || d) || !(e && f)",
			expectedstr: "(a && c) || (a && d) || (b && c) || (b && d) || !(e && f)",
		},
	}

	for tName, tCase := range testCases {
		t.Run(tName, func(t *testing.T) {
			t.Parallel()

			expr, err := constraint.Parse(tCase.expr)
			require.NoError(t, err)

			resultDNF := logic.DisjunctiveNormalize(expr)

			// construct the result as an Expr by AND-ing each inner layer, then OR-ing them together
			var resultExpr constraint.Expr
			for i := range resultDNF {
				var innerExpr constraint.Expr
				for j := range resultDNF[i] {
					if j == 0 {
						innerExpr = resultDNF[i][j]
						continue
					}
					innerExpr = &constraint.AndExpr{X: innerExpr, Y: resultDNF[i][j]}
				}
				if i == 0 {
					resultExpr = innerExpr
					continue
				}
				resultExpr = &constraint.OrExpr{X: resultExpr, Y: innerExpr}
			}

			require.Equal(t, tCase.expectedstr, resultExpr.String())
		})
	}
}
