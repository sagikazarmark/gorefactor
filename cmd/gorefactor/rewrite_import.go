package main

import (
	"fmt"

	"github.com/sagikazarmark/gorefactor/pkg/gofile"
	"github.com/sagikazarmark/gorefactor/pkg/module"
	"github.com/sagikazarmark/gorefactor/pkg/refactor"
	"github.com/spf13/cobra"
)

type rewriteImportOptions struct {
	prefix bool
}

func NewRewriteImport() *cobra.Command {
	var opts rewriteImportOptions

	cmd := &cobra.Command{
		Use:   "rewrite-import <old> <new>",
		Short: "Rewrite import paths",
		Long:  "Rewrite import paths from old to new",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			old := args[0]
			new := args[1]

			return runRewriteImport(old, new, opts)
		},
	}

	cmd.Flags().BoolVar(&opts.prefix, "prefix", false, "Use prefix matching")

	return cmd
}

func runRewriteImport(old string, new string, opts rewriteImportOptions) error {
	root, err := module.FindModuleRoot()
	if err != nil {
		return err
	}

	fmt.Printf("Rewriting import from %s to %s (prefix: %t)\n", old, new, opts.prefix)

	change := refactor.RewriteImport{
		Old:    old,
		New:    new,
		Prefix: opts.prefix,
	}

	for path := range gofile.Iterator(root.FS()) {
		changed, err := gofile.ApplyChange(root, path, change)
		if err != nil {
			return err
		}

		if changed {
			fmt.Printf("Updated imports in %s\n", path)
		}
	}

	return nil
}
