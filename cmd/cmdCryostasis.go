package cmd

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"syscall"
	"time"

	"github.com/DanielRivasMD/domovoi"
	"github.com/DanielRivasMD/horus"
	"github.com/spf13/cobra"
	"github.com/ttacon/chalk"
)

var cryostasisFlags struct {
	all   bool
	group string
}

func CryostasisCmd() *cobra.Command {
	cmd := horus.Must(horus.Must(domovoi.GlobalDocs()).MakeCmd("cryostasis", runCryostasis,
		domovoi.WithArgs(cobra.MaximumNArgs(1)),
		domovoi.WithValidArgsFunction(completeProbeNames),
	))

	cmd.Flags().BoolVar(&cryostasisFlags.all, "all", false, "stasis all probes")
	cmd.Flags().StringVar(&cryostasisFlags.group, "group", "", "stasis all probes in a specific group")

	horus.CheckErr(
		cmd.RegisterFlagCompletionFunc("group", completeProbeGroups),
		horus.WithOp("stasis.init"),
		horus.WithMessage("registering group completion"),
	)

	return cmd
}

func runCryostasis(cmd *cobra.Command, args []string) {
	const op = "hypnos.stasis"

	switch {
	case cryostasisFlags.all:
		cryostasisAllProbes()
	case cryostasisFlags.group != "":
		cryostasisGroupProbes(cryostasisFlags.group)
	case len(args) == 1:
		cryostasisProbe(args[0])
	default:
		horus.CheckErr(
			errors.New("missing probe or flag"),
			horus.WithOp(op),
			horus.WithMessage("provide a probe name, or use --all / --group"),
			horus.WithExitCode(2),
			horus.WithFormatter(func(he *horus.Herror) string {
				return chalk.Red.Color(he.Message)
			}),
		)
	}
}

func cryostasisProbe(name string) {
	const op = "hypnos.stasis"

	meta := loadProbeMeta(name)

	if err := syscall.Kill(meta.PID, syscall.SIGTERM); err != nil {
		if err == syscall.ESRCH {
			fmt.Printf("warning: process %d for %q not running\n", meta.PID, name)
		} else {
			fmt.Fprintf(os.Stderr, "error: cannot kill PID %d for %q (%v)\n", meta.PID, name, err)
			return
		}
	} else {
		fmt.Printf("%s sent SIGTERM to PID %d for %q\n", chalk.Green.Color("OK:"), meta.PID, name)
		waitForProcessExit(meta.PID, 5*time.Second)
	}

	horus.CheckErr(
		func() error {
			_, err := domovoi.RemoveFile(filepath.Join(configDirs.probe, name+".json"), rootFlags.verbose)(filepath.Join(configDirs.probe, name+".json"))
			return err
		}(),
		horus.WithOp(op),
		horus.WithCategory("io_error"),
		horus.WithMessage("removing metadata file"),
	)

	horus.CheckErr(
		func() error {
			_, err := domovoi.RemoveFile(meta.LogPath, rootFlags.verbose)(meta.LogPath)
			return err
		}(),
		horus.WithOp(op),
		horus.WithCategory("io_error"),
		horus.WithMessage("removing log file"),
	)

	fmt.Printf("%s stasisd probe %q\n", chalk.Green.Color("OK:"), meta.Probe)
}

func waitForProcessExit(pid int, timeout time.Duration) {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if err := syscall.Kill(pid, 0); err == syscall.ESRCH {
			return
		}
		time.Sleep(100 * time.Millisecond)
	}
	_ = syscall.Kill(pid, syscall.SIGKILL)
}

func cryostasisGroupProbes(group string) {
	for _, metaFile := range listProbeMetaFiles() {
		if matchProbeGroup(metaFile, group) {
			cryostasisProbe(stripProbeName(metaFile))
		}
	}
}

func cryostasisAllProbes() {
	for _, metaFile := range listProbeMetaFiles() {
		cryostasisProbe(stripProbeName(metaFile))
	}
}
