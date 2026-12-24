package vacuum

import (
	"context"
	"encoding/binary"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type fakeRunner struct {
	out    []byte
	err    error
	called bool
}

func (f *fakeRunner) Run(ctx context.Context, name string, args ...string) ([]byte, error) {
	f.called = true
	return f.out, f.err
}

func TestParsePageCounts(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want int
		err  string
	}{
		{"two counts", "1842\n1531\n", 2, ""},
		{"blank lines", "\n10\n\n7\n", 2, ""},
		{"carriage return", "10\r\n7\r\n", 2, ""},
		{"one count", "10\n", 0, "at least 2"},
		{"junk", "10\nnot-a-number\n", 0, "unexpected"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParsePageCounts([]byte(tt.in))
			if tt.err != "" {
				if err == nil || !strings.Contains(err.Error(), tt.err) {
					t.Fatalf("got error %v, want %q", err, tt.err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if len(got) != tt.want {
				t.Fatalf("got %d counts, want %d", len(got), tt.want)
			}
		})
	}
}

func TestRunDryRun(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "app.db")
	if err := os.WriteFile(path, testHeader(4096, 10, 0, 4), 0o600); err != nil {
		t.Fatal(err)
	}
	r := &fakeRunner{}
	res, err := Run(context.Background(), r, "sqlite3", path, 3, true)
	if err != nil {
		t.Fatal(err)
	}
	if r.called {
		t.Fatal("runner called during dry run")
	}
	if res.PlannedPages != 3 || res.Reclaimed() != 0 {
		t.Fatalf("unexpected result: %+v", res)
	}
}

func TestRunRejectsZeroPages(t *testing.T) {
	_, err := Run(context.Background(), &fakeRunner{}, "sqlite3", "missing.db", 0, false)
	if err == nil {
		t.Fatal("expected error")
	}
}

func testHeader(pageSize uint16, pageCount, trunk, free uint32) []byte {
	buf := make([]byte, 100)
	copy(buf[:16], []byte("SQLite format 3\x00"))
	binary.BigEndian.PutUint16(buf[16:18], pageSize)
	binary.BigEndian.PutUint32(buf[28:32], pageCount)
	binary.BigEndian.PutUint32(buf[32:36], trunk)
	binary.BigEndian.PutUint32(buf[36:40], free)
	return buf
}
