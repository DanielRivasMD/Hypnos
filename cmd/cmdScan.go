package cmd

import (
	"fmt"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/DanielRivasMD/domovoi"
	"github.com/DanielRivasMD/horus"
	"github.com/spf13/cobra"
	"github.com/ttacon/chalk"
)

func ScanCmd() *cobra.Command {
	return horus.Must(horus.Must(domovoi.GlobalDocs()).MakeCmd("scan", runScan))
}

func runScan(cmd *cobra.Command, args []string) {
	const op = "hypnos.scan"

	entries, err := domovoi.ReadDir(configDirs.probe, rootFlags.verbose)
	horus.CheckErr(err, horus.WithOp(op), horus.WithMessage("reading probe directory"))

	if len(entries) == 0 {
		fmt.Println("no probes hibernating in ~/.hypnos/probes")
		return
	}

	fmt.Printf(
		"%-20s %-15s %-6s %-20s %-25s %s\n",
		"NAME", "GROUP", "PID", "INVOKED", "DURATION", "STATUS",
	)

	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		name := strings.TrimSuffix(e.Name(), filepath.Ext(e.Name()))

		meta := loadProbeMeta(name)

		status := chalk.Red.Color("mortem")
		stateOut, err := exec.Command("ps", "-o", "state=", "-p", strconv.Itoa(meta.PID)).Output()
		if err == nil {
			state := strings.TrimSpace(string(stateOut))
			switch {
			case strings.HasPrefix(state, "T"):
				status = chalk.Yellow.Color("stasis")
			default:
				status = chalk.Green.Color("hibernating")
			}
		}

		invoked := meta.Quiescence.Format("2006-01-02 15:04:05")

		age := time.Since(meta.Quiescence).Truncate(time.Second)
		duration := fmt.Sprintf("%s (%s ago)", meta.Duration, age)

		fmt.Printf(
			"%-20s %-15s %-6d %-20s %-25s %s\n",
			meta.Probe, meta.Group, meta.PID, invoked, duration, status,
		)
	}
}
