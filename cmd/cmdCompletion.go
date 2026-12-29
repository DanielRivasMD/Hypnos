package cmd

import (
	"os"

	"github.com/DanielRivasMD/domovoi"
	"github.com/DanielRivasMD/horus"
	"github.com/spf13/cobra"
)

func CompletionCmd() *cobra.Command {
	return horus.Must(horus.Must(domovoi.GlobalDocs()).MakeCmd("completion", runCompletion,
		domovoi.WithArgs(cobra.ExactArgs(1)),
		domovoi.WithValidArgs([]string{"bash", "zsh", "fish", "powershell"}),
	))
}

func runCompletion(cmd *cobra.Command, args []string) {
	switch args[0] {
	case "bash":
		horus.CheckErr(cmd.Root().GenBashCompletion(os.Stdout))
	case "zsh":
		horus.CheckErr(cmd.Root().GenZshCompletion(os.Stdout))
	case "fish":
		horus.CheckErr(cmd.Root().GenFishCompletion(os.Stdout, true))
	case "powershell":
		horus.CheckErr(cmd.Root().GenPowerShellCompletionWithDesc(os.Stdout))
	}
}
