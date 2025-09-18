package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "gorefactor",
	Short: "A Go refactoring tool",
	Long:  "A command-line tool for refactoring Go code",
}

func init() {
	rootCmd.AddCommand(NewRewriteImport())
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
