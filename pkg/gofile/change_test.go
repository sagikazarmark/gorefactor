package gofiles

import (
	"go/ast"
	"go/token"
	"os"
	"testing"
)

func TestApplyChange(t *testing.T) {
	testDir := t.TempDir()

	err := os.CopyFS(testDir, os.DirFS("testdata"))
	if err != nil {
		t.Fatalf("failed to copy testdata directory: %v", err)
	}

	fsys, err := os.OpenRoot(testDir)
	if err != nil {
		t.Fatalf("failed to open test dir: %v", err)
	}

	// Test with a change that adds a comment
	change := ChangeFunc(func(fset *token.FileSet, file *ast.File) bool {
		file.Doc = &ast.CommentGroup{
			List: []*ast.Comment{
				{Text: "// Test comment"},
			},
		}
		return true
	})

	changed, err := ApplyChange(fsys, "main.go", change)
	if err != nil {
		t.Fatalf("ApplyChange failed: %v", err)
	}

	if !changed {
		t.Error("expected change to be applied")
	}

	// Test with a change that doesn't modify anything
	noOpChange := ChangeFunc(func(fset *token.FileSet, file *ast.File) bool {
		return false
	})

	changed, err = ApplyChange(fsys, "main.go", noOpChange)
	if err != nil {
		t.Fatalf("ApplyChange failed: %v", err)
	}

	if changed {
		t.Error("expected no change to be applied")
	}
}
