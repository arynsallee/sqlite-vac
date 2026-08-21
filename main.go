package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/arynsallee/sqlite-vac/internal/vacuum"
)

func main() {
	pages := flag.Int("pages", 100, "maximum freelist pages to reclaim")
	sqliteBin := flag.String("sqlite", "sqlite3", "sqlite3 executable")
	dryRun := flag.Bool("dry-run", false, "report without changing the database")
	flag.Parse()
	if flag.NArg() != 1 {
		fmt.Fprintln(os.Stderr, "usage: vac app.db --pages 200")
		os.Exit(2)
	}
	if *pages < 1 {
		fmt.Fprintln(os.Stderr, "vac: --pages must be at least 1")
		os.Exit(2)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	res, err := vacuum.Run(ctx, vacuum.CommandRunner{}, *sqliteBin, flag.Arg(0), *pages, *dryRun)
	if err != nil {
		fmt.Fprintln(os.Stderr, "vac:", err)
		os.Exit(1)
	}
	fmt.Printf("before: %d pages, %d free\n", res.BeforePages, res.Before.FreelistPages)
	if res.DryRun {
		fmt.Printf("dry-run: would reclaim up to %d pages\n", res.PlannedPages)
		return
	}
	fmt.Printf("after:  %d pages, reclaimed %d\n", res.AfterPages, res.Reclaimed())
}
