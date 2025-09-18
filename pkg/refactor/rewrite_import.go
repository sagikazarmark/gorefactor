package refactor

import (
	"go/ast"
	"go/token"
	"strings"

	"golang.org/x/tools/go/ast/astutil"
)

// RewriteImport represents a change that rewrites import paths in Go files.
type RewriteImport struct {
	Old string
	New string

	Prefix bool
}

func (c RewriteImport) Apply(fset *token.FileSet, file *ast.File) bool {
	for _, imp := range file.Imports {
		path := strings.Trim(imp.Path.Value, `"`)

		if path == c.Old {
			return astutil.RewriteImport(fset, file, path, c.New)
		} else if c.Prefix && strings.HasPrefix(path, c.Old+"/") {
			newFullPath := strings.Replace(path, c.Old, c.New, 1)

			return astutil.RewriteImport(fset, file, path, newFullPath)
		}
	}

	return false
}
