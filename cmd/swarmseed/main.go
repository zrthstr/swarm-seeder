package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/zrthstr/swarm-seeder/internal/client"
	"github.com/zrthstr/swarm-seeder/internal/config"
	"github.com/zrthstr/swarm-seeder/internal/magnet"
	"github.com/zrthstr/swarm-seeder/internal/manifest"
	"github.com/zrthstr/swarm-seeder/internal/selector"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	switch os.Args[1] {
	case "generate-config":
		if err := generateConfig(os.Args[2:]); err != nil {
			fail(err)
		}
	case "run":
		if err := run(os.Args[2:]); err != nil {
			fail(err)
		}
	default:
		usage()
		os.Exit(2)
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage: swarmseed <generate-config [path]|run [-config path]>")
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "swarmseed:", err)
	os.Exit(1)
}

func generateConfig(args []string) error {
	path := "config.json"
	if len(args) > 0 {
		path = args[0]
	}
	b, err := json.MarshalIndent(config.Example(), "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(b, '\n'), 0o600)
}

func configPath(args []string) string {
	path := "config.json"
	for i := 0; i+1 < len(args); i++ {
		if args[i] == "-config" {
			path = args[i+1]
		}
	}
	return path
}

func run(args []string) error {
	cfg, err := config.Load(configPath(args))
	if err != nil {
		return err
	}
	ctx := context.Background()

	mpw, err := cfg.Manifest.ResolvePassword()
	if err != nil {
		return fmt.Errorf("resolve manifest password: %w", err)
	}
	timeout := time.Duration(cfg.Manifest.TimeoutSeconds) * time.Second
	torrents, err := manifest.LoadFirst(ctx, cfg.Manifest.Sources, timeout, cfg.Manifest.Username, mpw)
	if err != nil {
		return fmt.Errorf("load manifest: %w", err)
	}

	cl, err := client.New(cfg.Client)
	if err != nil {
		return err
	}
	current, err := cl.Current(ctx)
	if err != nil {
		return fmt.Errorf("query client: %w", err)
	}

	have := make(map[string]bool, len(current))
	var used int64
	for _, t := range current {
		have[strings.ToLower(t.InfoHash)] = true
		used += t.SizeBytes
	}
	remaining := cfg.Selection.MaxDiskBytes - used

	strat, err := selector.New(cfg.Selection)
	if err != nil {
		return err
	}
	picks := strat.Select(normalize(torrents), selector.State{
		Have:           have,
		RemainingBytes: remaining,
		MaxAdd:         cfg.Selection.MaxAddPerRun,
	})

	fmt.Printf("manifest=%d seeding=%d used=%.2fGiB budget=%.2fGiB remaining=%.2fGiB picks=%d\n",
		len(torrents), len(current), gib(used), gib(cfg.Selection.MaxDiskBytes), gib(remaining), len(picks))

	added := 0
	for _, t := range picks {
		mag := magnet.Build(t.InfoHash, t.Name, t.Trackers)
		if err := cl.Add(ctx, mag, t.Name); err != nil {
			fmt.Fprintf(os.Stderr, "  add %s (%s): %v\n", short(t.InfoHash), t.Name, err)
			continue
		}
		added++
		fmt.Printf("  + %s seeders=%d %.2fGiB %s\n", short(t.InfoHash), t.Seeders, gib(t.SizeBytes), t.Name)
	}
	fmt.Printf("added %d/%d\n", added, len(picks))
	return nil
}

func normalize(ts []manifest.Torrent) []manifest.Torrent {
	out := make([]manifest.Torrent, len(ts))
	copy(out, ts)
	for i := range out {
		out[i].InfoHash = strings.ToLower(out[i].InfoHash)
	}
	return out
}

func gib(b int64) float64 {
	return float64(b) / (1 << 30)
}

func short(h string) string {
	if len(h) > 12 {
		return h[:12]
	}
	return h
}
