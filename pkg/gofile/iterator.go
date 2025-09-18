package gofiles

import (
	"io/fs"
	"iter"
	"path/filepath"
	"strings"
)

func Iterator(fsys fs.FS) iter.Seq[string] {
	return func(yield func(string) bool) {
		fs.WalkDir(fsys, ".", func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}

			// Skip vendor directory
			if d.IsDir() && d.Name() == "vendor" {
				return fs.SkipDir
			}

			// Skip .git and other hidden directories (but not the root directory ".")
			if d.IsDir() && strings.HasPrefix(d.Name(), ".") && d.Name() != "." {
				return fs.SkipDir
			}

			// Only process Go files
			if d.IsDir() || filepath.Ext(d.Name()) != ".go" {
				return nil
			}

			if !yield(path) {
				return fs.SkipAll
			}

			return nil
		})
	}
}
