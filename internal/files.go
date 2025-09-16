package internal

import (
	"bufio"
	"fmt"
	"go/build/constraint"
	"log"
	"os"
	"strings"
)

// GetFilesBuildConstraints reads each file in filenames and returns a map keyed
// by filenames. Each value is a single constraint.Expr representing the file's
// build constraints (either a single go:build tag or combination of +build
// tags). Files with no build constraints will have a nil value.
func GetFilesBuildConstraints(filenames []string) (map[string]constraint.Expr, error) {
	result := make(map[string]constraint.Expr)
	var err error
	for _, file := range filenames {
		result[file], err = GetFileBuildConstraints(file)
		if err != nil {
			log.Fatal(err)
		}
	}
	return result, nil
}

// GetFileBuildConstraints reads filename and returns a single constraint.Expr
// representing the file's //go:build tag or combination of legacy // +build tags.
// If no build tag is found, nil is returned.
func GetFileBuildConstraints(filename string) (constraint.Expr, error) {
	f, err := os.Open(filename)
	if err != nil {
		return nil, fmt.Errorf("opening file %q: %w", filename, err)
	}
	defer f.Close()

	var exprs []constraint.Expr

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line != "" && !strings.HasPrefix(line, "//") {
			break // non-comment, non-empty line means we're past any build tags
		}

		if strings.HasPrefix(line, "//go:build ") {
			expr, err := constraint.Parse(line)
			if err != nil {
				return nil, fmt.Errorf("parsing constraint %q from file %q: %w", line, filename, err)
			}

			exprs = []constraint.Expr{expr} // only one go:build constraint is permitted
			break                           // go:build constraints are preferred over +build, so we're done
		}

		if strings.HasPrefix(line, "// +build ") {
			expr, err := constraint.Parse(line)
			if err != nil {
				return nil, fmt.Errorf("parsing constraint %q from file %q: %w", line, filename, err)
			}

			exprs = append(exprs, expr) // multiple +build constraints are permitted
		}
	}

	if len(exprs) == 0 {
		return nil, nil // avoid nil pointer dereference below
	}

	// legacy build constraints must be AND-ed together
	result := exprs[0]
	for _, expr := range exprs[1:] {
		result = &constraint.AndExpr{
			X: result,
			Y: expr,
		}
	}

	return result, nil
}
