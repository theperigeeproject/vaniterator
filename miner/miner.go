package miner

import (
	"context"
	"fmt"
	"io"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"github.com/theperigeeproject/vaniterator/derive"
	"github.com/theperigeeproject/vaniterator/match"
	"github.com/theperigeeproject/vaniterator/sink"
)

type Config struct {
	Mode        string // "mine" or "search"
	Bip39       bool
	Gap         uint32           // addresses per mnemonic in bip39 mode
	Sequence    int              // phrases concatenated in a row to match
	Occurrence  match.Occurrence // any | begin | end
	Phrases     []string
	Workers     int
	Sink        sink.Sink
	LuckyStrike bool
	ProgressOut io.Writer
}

type Miner struct {
	cfg      Config
	attempts atomic.Uint64
	yielded  atomic.Uint64
	struck   atomic.Bool
	cancel   context.CancelFunc
}

func New(cfg Config) *Miner {
	return &Miner{cfg: cfg}
}

func (m *Miner) Struck() bool { return m.struck.Load() }

func (m *Miner) Run(ctx context.Context) error {
	runCtx, cancel := context.WithCancel(ctx)
	m.cancel = cancel
	defer cancel()

	var wg sync.WaitGroup
	for i := 0; i < m.cfg.Workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			m.worker(runCtx)
		}()
	}

	progressDone := make(chan struct{})
	go m.progress(runCtx, progressDone)

	wg.Wait()
	<-progressDone
	return nil
}

// emit reports a found address to every sink.
func (m *Miner) emit(addr, priv string, idx *uint32) error {
	m.yielded.Add(1)
	var line string
	if m.cfg.Bip39 {
		line = addr + ":" + strconv.FormatUint(uint64(*idx), 10) + ":" + priv + ";\n"
	} else {
		line = addr + ":" + priv + ";\n"
	}
	return m.cfg.Sink.Write(line)
}

func (m *Miner) worker(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		default:
		}

		if m.cfg.Bip39 {
			m.workerBip39(ctx)
		} else {
			m.workerHex(ctx)
		}

		select {
		case <-ctx.Done():
			return
		default:
		}
	}
}

func (m *Miner) workerHex(ctx context.Context) {
	addr, priv, err := derive.Hex()
	if err != nil {
		fmt.Fprintf(m.cfg.ProgressOut, "derive error: %v\n", err)
		return
	}
	m.attempts.Add(1)

	if !m.matches(addr) {
		return
	}
	if err := m.emit(addr, priv, nil); err != nil {
		fmt.Fprintf(m.cfg.ProgressOut, "sink error: %v\n", err)
	}
	if m.cfg.LuckyStrike {
		m.struck.Store(true)
		m.cancel()
	}
}

func (m *Miner) workerBip39(ctx context.Context) {
	mnemonic, err := derive.NewMnemonic()
	if err != nil {
		fmt.Fprintf(m.cfg.ProgressOut, "mnemonic error: %v\n", err)
		return
	}
	gap := m.cfg.Gap
	if gap == 0 {
		gap = 1
	}
	for idx := uint32(0); idx < gap; idx++ {
		select {
		case <-ctx.Done():
			return
		default:
		}
		addr, err := derive.Bip39Addr(mnemonic, idx)
		if err != nil {
			fmt.Fprintf(m.cfg.ProgressOut, "derive error: %v\n", err)
			return
		}
		m.attempts.Add(1)

		if !m.matches(addr) {
			continue
		}
		if err := m.emit(addr, mnemonic, &idx); err != nil {
			fmt.Fprintf(m.cfg.ProgressOut, "sink error: %v\n", err)
		}
		if m.cfg.LuckyStrike {
			m.struck.Store(true)
			m.cancel()
			return
		}
	}
}

func (m *Miner) matches(addr string) bool {
	if m.cfg.Mode == "mine" {
		return true
	}
	return match.MatchesSequence(addr, m.cfg.Phrases, m.cfg.Sequence, m.cfg.Occurrence)
}

func (m *Miner) progress(ctx context.Context, done chan struct{}) {
	defer close(done)
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	start := time.Now()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			cur := m.attempts.Load()
			yld := m.yielded.Load()
			elapsed := time.Since(start).Seconds()
			if elapsed <= 0 {
				elapsed = 1
			}
			rate := float64(cur) / elapsed
			fmt.Fprintf(m.cfg.ProgressOut, "attempts=%d rate=%.1f addr/s yielded=%d\n", cur, rate, yld)
		}
	}
}
