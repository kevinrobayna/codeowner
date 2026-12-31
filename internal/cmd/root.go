package cmd

import (
	"fmt"

	"github.com/kevin-robayna/codeowner/internal/formatter"
	"github.com/kevin-robayna/codeowner/internal/scanning"
	"github.com/spf13/cobra"
)

func NewRootCmd() *cobra.Command {
	var prefix string
	var dirOwner string
	var protect string
	var verbose bool

	root := &cobra.Command{
		Use:          "codeowner [path]",
		Short:        "Print the CODEOWNERS file for a repository",
		Long:         "A CLI tool that scans source files for CodeOwner annotations and prints a CODEOWNERS file.",
		SilenceUsage: true,
		Args:         cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			dir := "."
			if len(args) > 0 {
				dir = args[0]
			}

			var onSkip scanning.SkipFunc
			if verbose {
				onSkip = func(path, reason string) {
					cmd.PrintErrf("skipping %s: %s\n", reason, path)
				}
			}

			mappings, err := scanning.ParseDir(dir, prefix, dirOwner, onSkip)
			if err != nil {
				return fmt.Errorf("scanning directory: %w", err)
			}

			if protect != "" {
				pm, pErr := scanning.ParseProtect(protect)
				if pErr != nil {
					return fmt.Errorf("--protect: %w", pErr)
				}
				mappings = append(mappings, pm)
			}

			if len(mappings) == 0 {
				cmd.PrintErrln("no CodeOwner annotations found")
				return nil
			}

			_, err = fmt.Fprint(cmd.OutOrStdout(), formatter.CodeOwners(mappings))
			return err
		},
	}

	root.Flags().StringVar(&prefix, "prefix", scanning.DefaultPrefix, "annotation prefix to search for")
	root.Flags().StringVar(&dirOwner, "dirowner", scanning.CodeOwnerFile, "filename for directory-level ownership")
	root.Flags().StringVar(&protect, "protect", "", "owners for the CODEOWNERS file itself (e.g. \"@admin @team\")")
	root.Flags().BoolVar(&verbose, "verbose", false, "report skipped binary and large files on stderr")
	root.AddCommand(newVersionCmd())

	return root
}

func Execute() error {
	return NewRootCmd().Execute()
}
