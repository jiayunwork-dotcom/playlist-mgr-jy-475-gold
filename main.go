package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"playlist-mgr/internal/m3u"
	"playlist-mgr/internal/merge"
	"playlist-mgr/internal/stats"
)

const usageText = `usage: playlist-mgr <command> [args]

commands:
  stats   <file>                          show playlist statistics
  dedupe  <in> -o <out>                   remove duplicate tracks (by path)
  merge   <base> <a> <b> -o <out>         three-way merge two variants
  shuffle <in> -o <out> -seed <n>         deterministic shuffle
`

func fatalUsage() {
	fmt.Fprint(os.Stderr, usageText)
	os.Exit(2)
}

func main() {
	if len(os.Args) < 2 {
		fatalUsage()
	}
	var err error
	switch os.Args[1] {
	case "stats":
		err = cmdStats(os.Args[2:])
	case "dedupe":
		err = cmdDedupe(os.Args[2:])
	case "merge":
		err = cmdMerge(os.Args[2:])
	case "shuffle":
		err = cmdShuffle(os.Args[2:])
	default:
		fatalUsage()
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func cmdStats(args []string) error {
	fs := flag.NewFlagSet("stats", flag.ContinueOnError)
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 1 {
		fatalUsage()
	}
	ts, err := m3u.Parse(fs.Arg(0))
	if err != nil {
		return err
	}
	fmt.Printf("tracks:      %d\n", len(ts))
	fmt.Printf("total time:  %.1f sec\n", m3u.TotalDuration(ts))
	fmt.Println("by artist:")
	for _, s := range stats.ArtistCounts(ts) {
		fmt.Printf("  %-12s %2d tracks  %8.1f sec\n", s.Artist, s.Count, s.TotalSec)
	}
	short, long, err := stats.Extremes(ts)
	if err != nil {
		return err
	}
	fmt.Printf("shortest:    %.1f sec  %s\n", short.Duration, short.Path)
	fmt.Printf("longest:     %.1f sec  %s\n", long.Duration, long.Path)
	return nil
}

func writePlaylist(path string, ts []m3u.Track) error {
	return os.WriteFile(path, []byte(m3u.Serialize(ts)), 0o644)
}

// reorderFlags moves flags (with their values) before positional arguments so
// the flag package parses them no matter where they appear on the command line.
func reorderFlags(args []string) []string {
	var flags, pos []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		if strings.HasPrefix(a, "-") && a != "-" {
			flags = append(flags, a)
			if !strings.Contains(a, "=") && i+1 < len(args) && !strings.HasPrefix(args[i+1], "-") {
				flags = append(flags, args[i+1])
				i++
			}
			continue
		}
		pos = append(pos, a)
	}
	return append(flags, pos...)
}

func cmdDedupe(args []string) error {
	fs := flag.NewFlagSet("dedupe", flag.ContinueOnError)
	out := fs.String("o", "", "output file")
	if err := fs.Parse(reorderFlags(args)); err != nil {
		return err
	}
	if *out == "" || fs.NArg() != 1 {
		fatalUsage()
	}
	ts, err := m3u.Parse(fs.Arg(0))
	if err != nil {
		return err
	}
	deduped := merge.Dedupe(ts)
	if err := writePlaylist(*out, deduped); err != nil {
		return err
	}
	fmt.Printf("deduped: %d -> %d tracks -> %s\n", len(ts), len(deduped), *out)
	return nil
}

func cmdMerge(args []string) error {
	fs := flag.NewFlagSet("merge", flag.ContinueOnError)
	out := fs.String("o", "", "output file")
	if err := fs.Parse(reorderFlags(args)); err != nil {
		return err
	}
	if *out == "" || fs.NArg() != 3 {
		fatalUsage()
	}
	base, err := m3u.Parse(fs.Arg(0))
	if err != nil {
		return err
	}
	a, err := m3u.Parse(fs.Arg(1))
	if err != nil {
		return err
	}
	b, err := m3u.Parse(fs.Arg(2))
	if err != nil {
		return err
	}
	merged, conflicts := merge.ThreeWay(base, a, b)
	if err := writePlaylist(*out, merged); err != nil {
		return err
	}
	for _, c := range conflicts {
		fmt.Fprintf(os.Stderr, "conflict: %s (in a: %v, in b: %v)\n", c.Path, c.InA, c.InB)
	}
	fmt.Printf("merged: %d tracks (%d conflicts) -> %s\n", len(merged), len(conflicts), *out)
	return nil
}

func cmdShuffle(args []string) error {
	fs := flag.NewFlagSet("shuffle", flag.ContinueOnError)
	out := fs.String("o", "", "output file")
	seed := fs.Int64("seed", 0, "shuffle seed")
	if err := fs.Parse(reorderFlags(args)); err != nil {
		return err
	}
	if *out == "" || fs.NArg() != 1 {
		fatalUsage()
	}
	ts, err := m3u.Parse(fs.Arg(0))
	if err != nil {
		return err
	}
	shuffled := stats.Shuffle(ts, *seed)
	if err := writePlaylist(*out, shuffled); err != nil {
		return err
	}
	fmt.Printf("shuffled %d tracks (seed %d) -> %s\n", len(shuffled), *seed, *out)
	return nil
}
