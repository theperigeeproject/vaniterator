package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"runtime"
	"syscall"

	"github.com/theperigeeproject/vaniterator/match"
	"github.com/theperigeeproject/vaniterator/miner"
	"github.com/theperigeeproject/vaniterator/sink"
)

func main() {
	os.Exit(run())
}

func run() int {
	var (
		modeMine    = flag.Bool("mine", false, "emit every minted address")
		arglist     = flag.String("arglist", "", "comma-delimited substrings to match")
		argfile     = flag.String("argfile", "", "file with one substring per line")
		outEcho     = flag.Bool("out-echo", false, "results to stdout")
		outFs       = flag.Bool("out-fs", false, "append results to result.txt")
		bip39       = flag.Bool("bip39", false, "output BIP39 mnemonic instead of hex")
		luckystrike = flag.Bool("luckystrike", false, "exit after first match")
		workers     = flag.Int("workers", 0, "worker count (default NumCPU-1)")
	)
	flag.Parse()

	// Mode: exactly one.
	modeCount := 0
	for _, b := range []bool{*modeMine, *arglist != "", *argfile != ""} {
		if b {
			modeCount++
		}
	}
	if modeCount == 0 {
		fmt.Fprintln(os.Stderr, "error: specify exactly one mode: --mine, --arglist, or --argfile")
		return 1
	}
	if modeCount > 1 {
		fmt.Fprintln(os.Stderr, "error: specify exactly one mode (got more than one of --mine/--arglist/--argfile)")
		return 1
	}

	// Output: at least one.
	if !*outEcho && !*outFs {
		fmt.Fprintln(os.Stderr, "error: specify at least one output: --out-echo or --out-fs")
		return 1
	}

	var phrases []string
	if !*modeMine {
		var raw []string
		if *arglist != "" {
			raw = match.ParseArglist(*arglist)
		} else {
			var err error
			raw, err = match.LoadFile(*argfile)
			if err != nil {
				fmt.Fprintf(os.Stderr, "error reading argfile: %v\n", err)
				return 1
			}
		}
		phrases = match.Sanitize(raw)
		if bad := match.Validate(phrases); len(bad) > 0 {
			for _, p := range bad {
				fmt.Fprintf(os.Stderr, "error: phrase %q contains characters outside the bech32 charset\n", p)
			}
			return 1
		}
		if len(phrases) == 0 {
			fmt.Fprintln(os.Stderr, "error: no valid phrases to match")
			return 1
		}
	}

	nworkers := *workers
	if nworkers <= 0 {
		nworkers = runtime.NumCPU() - 1
		if nworkers < 1 {
			nworkers = 1
		}
	}

	var out sink.Sink = &sink.Multi{}
	if *outEcho {
		out.(*sink.Multi).Add(sink.NewEcho(os.Stdout))
	}
	if *outFs {
		f, err := sink.NewFile(".")
		if err != nil {
			fmt.Fprintf(os.Stderr, "error opening result.txt: %v\n", err)
			return 1
		}
		out.(*sink.Multi).Add(f)
	}
	defer out.Close()

	mode := "search"
	if *modeMine {
		mode = "mine"
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	m := miner.New(miner.Config{
		Mode:        mode,
		Bip39:       *bip39,
		Phrases:     phrases,
		Workers:     nworkers,
		Sink:        out,
		LuckyStrike: *luckystrike,
		ProgressOut: os.Stderr,
	})

	if err := m.Run(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		return 1
	}

	if m.Struck() {
		return 0
	}
	// Shutdown via signal.
	return 130
}
