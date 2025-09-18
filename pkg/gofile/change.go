package gofiles

import (
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"os"
)

// Change represents a change to be applied to a Go file.
type Change interface {
	Apply(*token.FileSet, *ast.File) bool
}

// ChangeFunc is a function that implements the [Change] interface.
type ChangeFunc func(*token.FileSet, *ast.File) bool

func (cf ChangeFunc) Apply(fset *token.FileSet, file *ast.File) bool {
	return cf(fset, file)
}

// Changes is a list of changes to be applied to a Go file.
type Changes []Change

func (cs Changes) Apply(fset *token.FileSet, file *ast.File) bool {
	var changed bool
	for _, change := range cs {
		if change.Apply(fset, file) {
			changed = true
		}
	}
	return changed
}

// ApplyChange applies a change to a Go file.
func ApplyChange(fsys *os.Root, path string, change Change) (bool, error) {
	file, err := fsys.Open(path)
	if err != nil {
		return false, fmt.Errorf("opening %s: %w", path, err)
	}
	defer file.Close()

	fset := token.NewFileSet()

	astFile, err := parser.ParseFile(fset, path, file, parser.ParseComments)
	if err != nil {
		return false, fmt.Errorf("parsing %s: %w", path, err)
	}

	changed := change.Apply(fset, astFile)

	if changed {
		out, err := fsys.Create(path)
		if err != nil {
			return false, fmt.Errorf("open (for write) %s: %w", path, err)
		}
		defer out.Close()

		if err := format.Node(out, fset, astFile); err != nil {
			return false, fmt.Errorf("writing %s: %w", path, err)
		}
	}

	return changed, nil
}
