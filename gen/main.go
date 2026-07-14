package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/ernestoCruz05/mangolsp/internal/db"
)

func main() {
	mango := flag.String("mango", "", "path to mango source checkout (required)")
	out := flag.String("out", "db/options.json", "output file")
	flag.Parse()
	if *mango == "" {
		fmt.Fprintln(os.Stderr, "gen: -mango is required")
		os.Exit(2)
	}

	srcPath := filepath.Join(*mango, "src", "config", "parse_config.h")
	src, err := os.ReadFile(srcPath)
	die(err)

	opts, actions, err := Extract(string(src))
	die(err)

	if len(opts) < 150 {
		fatalf("only %d options extracted (expected >=150) — parser layout changed?", len(opts))
	}
	if len(actions) < 50 {
		fatalf("only %d actions extracted (expected >=50) — parser layout changed?", len(actions))
	}
	if old, err := os.ReadFile(*out); err == nil {
		var prev db.Database
		if json.Unmarshal(old, &prev) == nil && len(prev.Options) > 0 &&
			float64(len(opts)) < 0.9*float64(len(prev.Options)) {
			fatalf("option count dropped %d -> %d (>10%%) — refusing to overwrite; "+
				"fix extraction or delete %s to force", len(prev.Options), len(opts), *out)
		}
	}

	commit := "unknown"
	if raw, err := exec.Command("git", "-C", *mango, "rev-parse", "HEAD").Output(); err == nil {
		commit = strings.TrimSpace(string(raw))
	}

	blob, err := json.MarshalIndent(db.Database{
		MangoCommit: commit, Options: opts, Actions: actions,
	}, "", "  ")
	die(err)
	die(os.WriteFile(*out, append(blob, '\n'), 0o644))
	fmt.Printf("gen: %d options, %d actions -> %s (mango %s)\n",
		len(opts), len(actions), *out, commit[:min(12, len(commit))])
}

func die(err error) {
	if err != nil {
		fatalf("%v", err)
	}
}

func fatalf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "gen: FATAL: "+format+"\n", args...)
	os.Exit(1)
}
