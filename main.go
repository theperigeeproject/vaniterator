package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"runtime"
	"syscall"

	"github.com/theperigeeproject/vaniterator/derive"
	"github.com/theperigeeproject/vaniterator/match"
	"github.com/theperigeeproject/vaniterator/miner"
	"github.com/theperigeeproject/vaniterator/sink"
)

func main() {
	os.Exit(run())
}

func run() int {
	if len(os.Args) >= 2 && os.Args[1] == "recover" {
		return runRecover(os.Args[2:])
	}

	var (
		modeMine    = flag.Bool("mine", false, "emit every minted address")
		arglist     = flag.String("arglist", "", "comma-delimited substrings to match")
		argfile     = flag.String("argfile", "", "file with one substring per line")
		outEcho     = flag.Bool("out-echo", false, "results to stdout")
		outFs       = flag.Bool("out-fs", false, "append results to result.txt")
		bip39       = flag.Bool("bip39", false, "output BIP39 mnemonic instead of hex")
		gap         = flag.Uint("gap", 50, "addresses per mnemonic (bip39 mode)")
		sequence    = flag.Int("sequence", 1, "match this many phrases concatenated in a row")
		occurrence  = flag.String("occurrence", "any", "where the match must sit: any, begin, end")
		luckystrike = flag.Bool("luckystrike", false, "exit after first match")
		workers     = flag.Int("workers", 0, "worker count (default NumCPU-1)")
	)
	flag.Parse()

	if flag.NArg() > 0 {
		fmt.Fprintf(os.Stderr, "error: unexpected argument %q (see --help)\n", flag.Arg(0))
		return 1
	}

	// Mode: exactly one.
	modeCount := 0
	for _, b := range []bool{*modeMine, *arglist != "", *argfile != ""} {
		if b {
			modeCount++
		}
	}
	if modeCount == 0 {
		fmt.Fprintln(os.Stderr, "error: specify exactly one mode: --mine, --arglist, or --argfile")
		fmt.Fprintln(os.Stderr, "run with --help for usage")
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

	occ := match.Occurrence(*occurrence)
	switch occ {
	case match.OccAny, match.OccBegin, match.OccEnd:
	default:
		fmt.Fprintf(os.Stderr, "error: --occurrence must be one of: any, begin, end (got %q)\n", *occurrence)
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
		if *sequence < 1 {
			fmt.Fprintln(os.Stderr, "error: --sequence must be >= 1")
			return 1
		}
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
		Gap:         uint32(*gap),
		Sequence:    *sequence,
		Occurrence:  occ,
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

func runRecover(args []string) int {
	fs := flag.NewFlagSet("recover", flag.ExitOnError)
	var (
		mnemonic = fs.String("mnemonic", "", "BIP39 mnemonic phrase (quoted)")
		index    = fs.Uint("index", 0, "derivation index")
	)
	fs.Parse(args)

	if *mnemonic == "" {
		fmt.Fprintln(os.Stderr, "error: --mnemonic is required (see --help)")
		return 1
	}

	addr, wif, err := derive.Bip39WIF(*mnemonic, uint32(*index))
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		return 1
	}
	fmt.Printf("%s:%d:%s\n", addr, *index, wif)
	return 0
}
