package cmd

import (
	"fmt"

	"github.com/DanielRivasMD/domovoi"
	"github.com/DanielRivasMD/horus"
	"github.com/spf13/cobra"
)

func IdentityCmd() *cobra.Command {
	return horus.Must(horus.Must(domovoi.GlobalDocs()).MakeCmd("identity", runIdentity,
		domovoi.WithAliases([]string{"id"}),
	))
}

const IDENT = `Hypnos`

func runIdentity(cmd *cobra.Command, args []string) {
	fmt.Println()
	fmt.Println(IDENT)
	fmt.Println()
}
