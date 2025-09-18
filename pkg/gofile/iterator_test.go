package gofiles

import (
	"slices"
	"testing"
	"testing/fstest"
)

func TestIterator(t *testing.T) {
	t.Run("HappyPath", func(t *testing.T) {
		testFS := fstest.MapFS{
			"main.go":              &fstest.MapFile{Data: []byte("package main")},
			"src/app.go":           &fstest.MapFile{Data: []byte("package src")},
			"src/utils.go":         &fstest.MapFile{Data: []byte("package src")},
			"src/subdir/helper.go": &fstest.MapFile{Data: []byte("package subdir")},
			"vendor/lib.go":        &fstest.MapFile{Data: []byte("package vendor")},
			"vendor/subdir/pkg.go": &fstest.MapFile{Data: []byte("package vendor")},
			".git/config":          &fstest.MapFile{Data: []byte("git config")},
			".hidden/test.go":      &fstest.MapFile{Data: []byte("package hidden")},
			"README.md":            &fstest.MapFile{Data: []byte("# README")},
			"config.json":          &fstest.MapFile{Data: []byte("{}")},
		}

		var visitedFiles []string
		for path := range Iterator(testFS) {
			visitedFiles = append(visitedFiles, path)
		}

		expectedFiles := []string{
			"main.go",
			"src/app.go",
			"src/utils.go",
			"src/subdir/helper.go",
		}

		if len(visitedFiles) != len(expectedFiles) {
			t.Errorf("Expected %d files, got %d: %v", len(expectedFiles), len(visitedFiles), visitedFiles)
		}

		for _, expected := range expectedFiles {
			if !slices.Contains(visitedFiles, expected) {
				t.Errorf("Expected file %q not found in visited files: %v", expected, visitedFiles)
			}
		}

		// Verify vendor directory was skipped
		for _, visited := range visitedFiles {
			if visited == "vendor/lib.go" || visited == "vendor/subdir/pkg.go" {
				t.Errorf("Vendor file %q should have been skipped", visited)
			}
		}

		// Verify hidden directories were skipped
		for _, visited := range visitedFiles {
			if visited == ".hidden/test.go" {
				t.Errorf("Hidden directory file %q should have been skipped", visited)
			}
		}
	})

	t.Run("EarlyTermination", func(t *testing.T) {
		testFS := fstest.MapFS{
			"file1.go": &fstest.MapFile{Data: []byte("package main")},
			"file2.go": &fstest.MapFile{Data: []byte("package main")},
			"file3.go": &fstest.MapFile{Data: []byte("package main")},
		}

		var visitedFiles []string
		for path := range Iterator(testFS) {
			visitedFiles = append(visitedFiles, path)
			if len(visitedFiles) >= 2 {
				break // Early termination
			}
		}

		if len(visitedFiles) != 2 {
			t.Errorf("Expected exactly 2 files due to early termination, got %d: %v", len(visitedFiles), visitedFiles)
		}
	})

	t.Run("EmptyFS", func(t *testing.T) {
		testFS := fstest.MapFS{}

		var visitedFiles []string
		for path := range Iterator(testFS) {
			visitedFiles = append(visitedFiles, path)
		}

		if len(visitedFiles) != 0 {
			t.Errorf("Expected no files to be visited in empty FS, got: %v", visitedFiles)
		}
	})

	t.Run("OnlyNonGoFiles", func(t *testing.T) {
		testFS := fstest.MapFS{
			"file.txt":    &fstest.MapFile{Data: []byte("not go")},
			"README":      &fstest.MapFile{Data: []byte("readme")},
			"config.json": &fstest.MapFile{Data: []byte("{}")},
		}

		var visitedFiles []string
		for path := range Iterator(testFS) {
			visitedFiles = append(visitedFiles, path)
		}

		if len(visitedFiles) != 0 {
			t.Errorf("Expected no Go files to be visited, got: %v", visitedFiles)
		}
	})

	t.Run("VendorSkipping", func(t *testing.T) {
		testFS := fstest.MapFS{
			"main.go":                  &fstest.MapFile{Data: []byte("package main")},
			"vendor/dep.go":            &fstest.MapFile{Data: []byte("package dep")},
			"vendor/subdir/another.go": &fstest.MapFile{Data: []byte("package another")},
			"internal/vendor_named.go": &fstest.MapFile{Data: []byte("package internal")},
		}

		var visitedFiles []string
		for path := range Iterator(testFS) {
			visitedFiles = append(visitedFiles, path)
		}

		expectedFiles := []string{
			"internal/vendor_named.go",
			"main.go",
		}

		if len(visitedFiles) != len(expectedFiles) {
			t.Errorf("Expected %d files, got %d: %v", len(expectedFiles), len(visitedFiles), visitedFiles)
		}

		// Verify vendor directory files were skipped
		for _, visited := range visitedFiles {
			if visited == "vendor/dep.go" || visited == "vendor/subdir/another.go" {
				t.Errorf("Vendor file %q should have been skipped", visited)
			}
		}

		// Verify internal/vendor_named.go was NOT skipped
		if !slices.Contains(visitedFiles, "internal/vendor_named.go") {
			t.Error("Expected internal/vendor_named.go to be visited (not in vendor directory)")
		}
	})

	t.Run("HiddenDirectorySkipping", func(t *testing.T) {
		testFS := fstest.MapFS{
			"main.go":       &fstest.MapFile{Data: []byte("package main")},
			".hidden/go.go": &fstest.MapFile{Data: []byte("package hidden")},
			".git/hooks.go": &fstest.MapFile{Data: []byte("package git")},
		}

		var visitedFiles []string
		for path := range Iterator(testFS) {
			visitedFiles = append(visitedFiles, path)
		}

		expectedFiles := []string{"main.go"}
		if len(visitedFiles) != len(expectedFiles) {
			t.Errorf("Expected %d files, got %d: %v", len(expectedFiles), len(visitedFiles), visitedFiles)
		}

		// Verify hidden directory files were skipped
		for _, visited := range visitedFiles {
			if visited == ".hidden/go.go" || visited == ".git/hooks.go" {
				t.Errorf("Hidden directory file %q should have been skipped", visited)
			}
		}
	})

	t.Run("YieldFalseTermination", func(t *testing.T) {
		testFS := fstest.MapFS{
			"file1.go": &fstest.MapFile{Data: []byte("package main")},
			"file2.go": &fstest.MapFile{Data: []byte("package main")},
			"file3.go": &fstest.MapFile{Data: []byte("package main")},
		}

		var visitedFiles []string
		for path := range Iterator(testFS) {
			visitedFiles = append(visitedFiles, path)
			if path == "file2.go" {
				break // This should cause yield to return false and terminate iteration
			}
		}

		// The iterator should stop when yield returns false
		// We can't predict the exact order, but we should have at least one file and not all files
		if len(visitedFiles) == 0 {
			t.Error("Expected at least one file to be visited")
		}
		if len(visitedFiles) >= 3 {
			t.Errorf("Expected iteration to stop early, but got all %d files: %v", len(visitedFiles), visitedFiles)
		}
	})

	t.Run("DifferentRoot", func(t *testing.T) {
		testFS := fstest.MapFS{
			"main.go":              &fstest.MapFile{Data: []byte("package main")},
			"src/app.go":           &fstest.MapFile{Data: []byte("package src")},
			"src/subdir/helper.go": &fstest.MapFile{Data: []byte("package subdir")},
			"other/other.go":       &fstest.MapFile{Data: []byte("package other")},
		}

		fsys, err := testFS.Sub("src")
		if err != nil {
			t.Fatal(err)
		}

		var visitedFiles []string
		for path := range Iterator(fsys) {
			visitedFiles = append(visitedFiles, path)
		}

		expectedFiles := []string{
			"app.go",
			"subdir/helper.go",
		}

		if len(visitedFiles) != len(expectedFiles) {
			t.Errorf("Expected %d files, got %d: %v", len(expectedFiles), len(visitedFiles), visitedFiles)
		}

		for _, expected := range expectedFiles {
			if !slices.Contains(visitedFiles, expected) {
				t.Errorf("Expected file %q not found in visited files: %v", expected, visitedFiles)
			}
		}

		// Verify files outside src were not visited
		for _, visited := range visitedFiles {
			if visited == "main.go" || visited == "other/other.go" {
				t.Errorf("File %q outside src directory should not have been visited", visited)
			}
		}
	})
}
