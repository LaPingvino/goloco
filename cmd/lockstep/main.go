// Command lockstep runs goloco's headless lockstep experiment
// (docs/MULTIPLAYER.md, pkg/lockstep): a game played by goloco AIs is
// recorded as a command stream, two peers replay it from the same start and
// compare their seeds every tick and state hashes every -hash ticks, and with
// -perturb one peer is pushed off and repaired from a checkpoint.
//
//	go run ./cmd/lockstep [-ticks 100000] [-perturb 61350] [-data ../locomotion]
//
// The log's lines (seeds and hashes by tick) are for comparing builds: the
// same run on wasm and on amd64 must print the same.
package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/LaPingvino/goloco/pkg/lockstep"
)

func main() {
	o := lockstep.Options{Log: os.Stdout}
	flag.StringVar(&o.Data, "data", "../locomotion", "the Locomotion folder")
	flag.StringVar(&o.Scenario, "game", "title.dat", "a saved game under the data's Data/")
	flag.StringVar(&o.AI, "ai", "buslink", "the goloco AI that plays the recorded game")
	flag.IntVar(&o.Players, "players", 1, "how many companies it plays")
	flag.IntVar(&o.Ticks, "ticks", 100000, "game ticks")
	flag.IntVar(&o.HashEvery, "hash", 100, "ticks between state hashes")
	flag.IntVar(&o.CheckpointEvery, "checkpoint", 1000, "ticks between checkpoints (a multiple of -hash)")
	flag.IntVar(&o.PerturbAt, "perturb", 61350, "push peer B off after this tick (0: never)")
	flag.Parse()
	rep, err := lockstep.Run(o)
	fmt.Println(rep)
	if err != nil {
		log.Fatal(err)
	}
	if !rep.Agree {
		os.Exit(1)
	}
}
