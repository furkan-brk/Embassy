// Runs every scenario of the early Guild and Embassy experiment.

package main

import (
	"context"
	"fmt"
	"os"

	"github.com/agenttale/prototypes/guild_embassy_poc/pkg/simulation"
)

func main() {
	ctx := context.Background()

	report, err := simulation.RunAll(ctx)
	if err != nil {
		fmt.Fprintf(os.Stderr, "\n[FATAL ERROR] Simulation aborted with error: %v\n", err)
		os.Exit(1)
	}

	if !report.Passed {
		fmt.Fprintf(os.Stderr, "\n[FAILURE] One or more simulation acceptance criteria failed\n")
		os.Exit(1)
	}

	os.Exit(0)
}
