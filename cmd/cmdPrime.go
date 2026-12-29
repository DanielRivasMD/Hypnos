package cmd

import (
	"github.com/DanielRivasMD/domovoi"
	"github.com/DanielRivasMD/horus"
	"github.com/spf13/cobra"
)

var primeFlags struct {
	output string
}

func PrimeCmd() *cobra.Command {
	cmd := horus.Must(horus.Must(domovoi.GlobalDocs()).MakeCmd("prime", runPrime))
	cmd.Flags().StringVarP(&primeFlags.output, "output", "o", "", "Path to write example config (default = stdout)")
	return cmd
}

func runPrime(cmd *cobra.Command, args []string) {
	const op = "hypnos.prime"
	createSubdirs(configDirs, rootFlags.verbose, op)
	generateConfig(generateToml())
}
