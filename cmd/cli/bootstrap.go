// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package cli

import (
	"os"

	"github.com/spf13/cobra"
	"go.microcore.dev/identity-instance/internal/app/bootstrap"
)

func newBootstrapCmd() *cobra.Command {
	return newCmd(
		"bootstrap",
		"Run bootstrap",
		bootstrap.Init,
		&bootstrap.Options{
			Output: &bootstrap.OutputOptions{
				JSON:                              false,
				JSONPretty:                        false,
				Quiet:                             false,
				CredentialsPasswordsHashingPapper: "",
				Stdout:                            os.Stdout,
			},
		},
		bootstrapFlagConfig,
	)
}

func bootstrapFlagConfig(cmd *cobra.Command, options *bootstrap.Options) {
	cmd.Flags().BoolVarP(
		&options.Output.JSON,
		"json",
		"j",
		false,
		"output in JSON format to stdout, suppressing all non-JSON output "+
			"(overrides --quiet, --credentials-passwords-hashing-papper-output)",
	)

	cmd.Flags().BoolVarP(
		&options.Output.JSONPretty,
		"json-pretty",
		"p",
		false,
		"output in JSON format to stdout with pretty printing (only applies if --json is set)",
	)

	cmd.Flags().BoolVarP(
		&options.Output.Quiet,
		"quiet",
		"q",
		false,
		"suppress security warning and output only the keys value",
	)

	cmd.Flags().StringVar(
		&options.Output.CredentialsPasswordsHashingPapper,
		"credentials-passwords-hashing-papper-output",
		"stdout",
		"where to output the credentials passwords hashing papper: use 'stdout' or 'file:/path/to/file.txt'")

	cmd.MarkFlagsMutuallyExclusive("json", "quiet")
	cmd.MarkFlagsMutuallyExclusive("json", "credentials-passwords-hashing-papper-output")
}
