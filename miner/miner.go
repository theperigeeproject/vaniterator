package miner

import (
	"context"
	"fmt"
	"io"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/theperigeeproject/vaniterator/derive"
	"github.com/theperigeeproject/vaniterator/sink"
)

type Config struct {
	Mode        string // "mine" or "search"
	Bip39       bool
	Phrases     []string
	Workers     int
	Sink        sink.Sink
	LuckyStrike bool
	ProgressOut io.Writer
}

type Miner struct {
	cfg      Config
	attempts atomic.Uint64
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

func (m *Miner) worker(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		default:
		}

		var addr, priv string
		var err error
		if m.cfg.Bip39 {
			addr, priv, err = derive.Bip39()
		} else {
			addr, priv, err = derive.Hex()
		}
		if err != nil {
			fmt.Fprintf(m.cfg.ProgressOut, "derive error: %v\n", err)
			continue
		}

		m.attempts.Add(1)

		hit := m.cfg.Mode == "mine" || matches(addr, m.cfg.Phrases)
		if !hit {
			continue
		}

		line := addr + ":" + priv + ";\n"
		if err := m.cfg.Sink.Write(line); err != nil {
			fmt.Fprintf(m.cfg.ProgressOut, "sink error: %v\n", err)
		}
		if m.cfg.LuckyStrike {
			m.struck.Store(true)
			m.cancel()
			return
		}
	}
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
			elapsed := time.Since(start).Seconds()
			if elapsed <= 0 {
				elapsed = 1
			}
			rate := float64(cur) / elapsed
			fmt.Fprintf(m.cfg.ProgressOut, "attempts=%d rate=%.1f addr/s\n", cur, rate)
		}
	}
}

func matches(addr string, phrases []string) bool {
	for _, p := range phrases {
		if strings.Contains(addr, p) {
			return true
		}
	}
	return false
}
