package cmd

import (
	"github.com/kuttiproject/kuttilib"
	"github.com/kuttiproject/kuttilog"

	"github.com/spf13/cobra"
)

func setverbosity(cmd *cobra.Command, args []string) {
	debug, _ := cmd.Flags().GetBool("debug")
	if debug {
		kuttilib.SetVerbosityLevel(kuttilib.VerbosityDebug)
	} else {
		quiet, _ := cmd.Flags().GetBool("quiet")
		if quiet {
			kuttilib.SetVerbosityLevel(kuttilib.VerbosityQuiet)
		}
	}
}

// prerun runs before every command.
func prerun(cmd *cobra.Command, args []string) {
	setverbosity(cmd, args)

	// A state file that cannot be read shows up as an empty cluster list.
	// Say why, because it is not true.
	if err := kuttilib.ConfigError(); err != nil {
		kuttilog.Printf(
			kuttilog.Quiet,
			"Warning: %v. No clusters can be shown, and changes will be refused, until this is fixed.",
			err,
		)
	}
}
