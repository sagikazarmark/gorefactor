package refactor

import (
	"go/parser"
	"go/token"
	"testing"
)

func TestRewriteImport_Apply(t *testing.T) {
	testCases := []struct {
		name     string
		source   string
		change   RewriteImport
		expected string
		changed  bool
	}{
		{
			name: "exact match replacement",
			source: `package main
import "old/package"`,
			change:   RewriteImport{Old: "old/package", New: "new/package"},
			expected: "new/package",
			changed:  true,
		},
		{
			name: "prefix match replacement",
			source: `package main
import "old/package/subpackage"`,
			change:   RewriteImport{Old: "old/package", New: "new/package", Prefix: true},
			expected: "new/package/subpackage",
			changed:  true,
		},
		{
			name: "no match",
			source: `package main
import "other/package"`,
			change:   RewriteImport{Old: "old/package", New: "new/package"},
			expected: "other/package",
			changed:  false,
		},
		{
			name: "prefix disabled, no replacement",
			source: `package main
import "old/package/subpackage"`,
			change:   RewriteImport{Old: "old/package", New: "new/package", Prefix: false},
			expected: "old/package/subpackage",
			changed:  false,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			fset := token.NewFileSet()
			file, err := parser.ParseFile(fset, "test.go", testCase.source, parser.ParseComments)
			if err != nil {
				t.Fatalf("failed to parse source: %v", err)
			}

			changed := testCase.change.Apply(fset, file)

			if changed != testCase.changed {
				t.Errorf("Apply() returned %v, expected %v", changed, testCase.changed)
			}

			// Verify the import path matches expected
			if len(file.Imports) != 1 {
				t.Fatalf("expected 1 import, got %d", len(file.Imports))
			}

			actualPath := file.Imports[0].Path.Value
			expectedPath := `"` + testCase.expected + `"`

			if actualPath != expectedPath {
				t.Errorf("import path = %v, expected %v", actualPath, expectedPath)
			}
		})
	}
}
