package main

import (
	"go/build/constraint"
	"log"
	"os"
	"strings"

	"github.com/chrismarget/go-build-tag-required/internal"
	"github.com/chrismarget/go-build-tag-required/logic"
)

func main() {
	cfg, err := internal.GetConfig()
	if err != nil {
		log.Fatal(err)
	}

	filenamesToBuildConstraints, err := internal.GetFilesBuildConstraints(cfg.Files)
	if err != nil {
		log.Fatal(err)
	}

	var exceptions []string
	for filename, expr := range filenamesToBuildConstraints {
		if expr == nil {
			exceptions = append(exceptions, filename)
			continue
		}

		if !tagIsRequired(expr, cfg.RequiredTag) {
			exceptions = append(exceptions, filename)
		}
	}

	if len(exceptions) == 0 {
		os.Exit(0)
	}

	var sb strings.Builder
	for _, exception := range exceptions {
		sb.WriteString(exception + "\n")
	}
	_, err = os.Stderr.WriteString(sb.String())
	if err != nil {
		log.Fatal(err)
	}

	os.Exit(1)
}

// tagIsRequired returns true when expr cannot be true without setting tag.
func tagIsRequired(expr constraint.Expr, tag string) bool {
	normalized := logic.Normalize(expr)
	clauses := logic.DisjunctiveNormalize(normalized)
	for _, clause := range clauses {
		if !clauseHasPositiveTag(clause, tag) {
			return false
		}
	}
	return true
}

// clauseHasPositiveTag examines clause (this is a set of AND Expr from extractDNF)
// and returns true if any of the values match the supplied tag.
func clauseHasPositiveTag(clause []constraint.Expr, tag string) bool {
	for _, expr := range clause {
		if tagExpr, ok := expr.(*constraint.TagExpr); ok {
			if tagExpr.Tag == tag {
				return true
			}
		} else {
			log.Panicf("unexpected clause type: %T", expr)
		}
	}
	return false
}
