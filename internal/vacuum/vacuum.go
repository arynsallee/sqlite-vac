package vacuum

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strconv"
	"strings"

	"github.com/arynsallee/sqlite-vac/internal/sqlite"
)

type Runner interface {
	Run(ctx context.Context, name string, args ...string) ([]byte, error)
}

type CommandRunner struct{}

func (CommandRunner) Run(ctx context.Context, name string, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	var stderr strings.Builder
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		if msg := strings.TrimSpace(stderr.String()); msg != "" {
			return nil, fmt.Errorf("%w: %s", err, msg)
		}
		return nil, err
	}
	return out, nil
}

type Result struct {
	Before       sqlite.Header
	After        sqlite.Header
	PlannedPages int
	BeforePages  uint32
	AfterPages   uint32
	DryRun       bool
}

func (r Result) Reclaimed() int {
	if r.BeforePages <= r.AfterPages {
		return 0
	}
	return int(r.BeforePages - r.AfterPages)
}

func Run(ctx context.Context, runner Runner, sqliteBin, dbPath string, pages int, dryRun bool) (Result, error) {
	if pages < 1 {
		return Result{}, errors.New("pages must be at least 1")
	}
	before, err := sqlite.ReadHeader(dbPath)
	if err != nil {
		return Result{}, err
	}
	res := Result{
		Before:       before,
		After:        before,
		PlannedPages: before.Reclaimable(pages),
		BeforePages:  before.PageCount,
		AfterPages:   before.PageCount,
		DryRun:       dryRun,
	}
	if dryRun {
		return res, nil
	}
	script := fmt.Sprintf("PRAGMA page_count; PRAGMA incremental_vacuum(%d); PRAGMA page_count;", pages)
	out, err := runner.Run(ctx, sqliteBin, "-batch", dbPath, script)
	if err != nil {
		return Result{}, fmt.Errorf("sqlite3: %w", err)
	}
	counts, err := ParsePageCounts(out)
	if err != nil {
		return Result{}, err
	}
	if counts[0] < 0 || counts[len(counts)-1] < 0 {
		return Result{}, errors.New("negative page count")
	}
	res.BeforePages = uint32(counts[0])
	res.AfterPages = uint32(counts[len(counts)-1])
	if after, err := sqlite.ReadHeader(dbPath); err == nil {
		res.After = after
	}
	return res, nil
}

func ParsePageCounts(out []byte) ([]int, error) {
	var counts []int
	for _, line := range strings.Split(string(out), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		n, err := strconv.Atoi(line)
		if err != nil {
			return nil, fmt.Errorf("unexpected sqlite3 output %q", line)
		}
		counts = append(counts, n)
	}
	if len(counts) < 2 {
		return nil, fmt.Errorf("expected at least 2 page counts, got %d", len(counts))
	}
	return counts, nil
}
