package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/Mayankkaira/darkwave/internal/probe"
	"github.com/Mayankkaira/darkwave/internal/scheduler"
	"github.com/Mayankkaira/darkwave/internal/stats"
)

func printSnapshot(snap map[string]stats.URLStats) {

}

func main() {
	interval := flag.Duration("interval", 5*time.Second, "how often to probe the URLs")
	timeout := flag.Duration("timeout", 3*time.Second, "per-request HTTP request")
	workers := flag.Int("workers", 4, "concurrent worker count")
	flag.Parse()
	urls := flag.Args()
	if len(urls) == 0 {
		fmt.Fprintf(os.Stderr, "usage: darkwave [-interval 5s] [-timeout 3s] [-workers 4] <url1> [url2...]\n")
		os.Exit(1)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	client := probe.NewClient(*timeout)
	store := stats.NewStore()
	sched := scheduler.NewScheduler(client, store, urls, *workers, *interval)
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		sched.Run(ctx)
	}()
	ticker := time.NewTicker(*interval)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			snap := store.Snapshot()
			fmt.Println(snap)
		case <-ctx.Done():
			wg.Wait()
			snap := store.Snapshot()
			fmt.Println(snap)
			return
		}
	}

}
