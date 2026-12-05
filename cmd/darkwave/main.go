package main

import (
	"bufio"
	"context"
	"flag"
	"fmt"
	"maps"
	"net/url"
	"os"
	"os/signal"
	"slices"
	"strings"
	"sync"
	"syscall"
	"text/tabwriter"
	"time"

	"github.com/Mayankkaira/darkwave/internal/probe"
	"github.com/Mayankkaira/darkwave/internal/scheduler"
	"github.com/Mayankkaira/darkwave/internal/stats"
)

func printSnapshot(snap map[string]stats.URLStats) {
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 3, ' ', 0)
	fmt.Fprintln(w, "URL\tHEALTHY\tSTATUS\tCHECKS\tUPTIME\tAVG LATENCY\tERROR")
	for _, url := range slices.Sorted(maps.Keys(snap)) {
		u := snap[url]
		errMsg := "-"
		if u.LastError != "" {
			errMsg = u.LastError
			if len(errMsg) > 45 {
				errMsg = errMsg[:42] + "..."
			}
		}
		fmt.Fprintf(w, "%s\t%t\t%d\t%d\t%.1f%%\t%s\t%s\n", url, u.IsHealthy, u.LastStatus, u.TotalChecks, u.UpTimePercent(), u.AvgLatency().Round(time.Millisecond), errMsg)
	}
	w.Flush()
	fmt.Println()
}

func loadURLs(path string) ([]string, error) {
	var s []string
	file, err := os.Open(path)
	if err != nil {
		return s, err
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		value := strings.TrimSpace(scanner.Text())
		if value == "" {
			continue
		}
		if strings.HasPrefix(value, "#") {
			continue
		}
		s = append(s, value)
	}
	if err = scanner.Err(); err != nil {
		return s, err
	}
	return s, nil
}

func prepareURL(raw []string) ([]string, error) {
	var clean []string
	seen := make(map[string]struct{})
	for _, rawURL := range raw {
		u, err := url.Parse(rawURL)
		if err != nil {
			return nil, fmt.Errorf("url parse %v", err)
		}
		if (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
			return nil, fmt.Errorf("invalid url %q", rawURL)
		}
		_, exits := seen[rawURL]
		if exits {
			continue
		}
		seen[rawURL] = struct{}{}
		clean = append(clean, rawURL)
	}
	return clean, nil
}

func main() {
	interval := flag.Duration("interval", 5*time.Second, "how often to probe the URLs")
	timeout := flag.Duration("timeout", 3*time.Second, "per-request HTTP timeout")
	workers := flag.Int("workers", 4, "concurrent worker count")
	file := flag.String("file", "", "path to file containing URLs")
	flag.Parse()
	urls := flag.Args()
	if *file != "" {
		values, err := loadURLs(*file)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		urls = append(urls, values...)
	}
	if len(urls) == 0 {
		fmt.Fprintf(os.Stderr, "usage: darkwave [-interval 5s] [-timeout 3s] [-workers 4] [-file path] <url1> [url2...]\n")
		os.Exit(1)
	}
	validurls, err := prepareURL(urls)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	client := probe.NewClient(*timeout)
	store := stats.NewStore()
	sched := scheduler.NewScheduler(client, store, validurls, *workers, *interval)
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
			printSnapshot(snap)
		case <-ctx.Done():
			wg.Wait()
			snap := store.Snapshot()
			fmt.Println()
			printSnapshot(snap)
			return
		}
	}

}
