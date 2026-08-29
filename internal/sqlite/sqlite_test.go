package sqlite

import (
	"bytes"
	"encoding/binary"
	"strings"
	"testing"
)

func testHeader(pageSize uint16, pageCount, trunk, free uint32) []byte {
	buf := make([]byte, HeaderSize)
	copy(buf[:16], magic)
	binary.BigEndian.PutUint16(buf[16:18], pageSize)
	binary.BigEndian.PutUint32(buf[28:32], pageCount)
	binary.BigEndian.PutUint32(buf[32:36], trunk)
	binary.BigEndian.PutUint32(buf[36:40], free)
	return buf
}

func TestParseHeader(t *testing.T) {
	tests := []struct {
		name string
		data []byte
		want int
		free uint32
		err  string
	}{
		{"normal", testHeader(4096, 10, 2, 3), 4096, 3, ""},
		{"max page size", testHeader(1, 7, 0, 0), 65536, 0, ""},
		{"bad magic", []byte(strings.Repeat("x", HeaderSize)), 0, 0, "not a SQLite"},
		{"bad page size", testHeader(300, 10, 0, 0), 0, 0, "invalid page size"},
		{"free exceeds count", testHeader(4096, 2, 1, 3), 0, 0, "exceed page count"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h, err := ParseHeader(bytes.NewReader(tt.data), int64(len(tt.data)))
			if tt.err != "" {
				if err == nil || !strings.Contains(err.Error(), tt.err) {
					t.Fatalf("got error %v, want %q", err, tt.err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if h.PageSize != tt.want || h.FreelistPages != tt.free {
				t.Fatalf("got page size %d free %d", h.PageSize, h.FreelistPages)
			}
		})
	}
}

func TestReclaimable(t *testing.T) {
	h := Header{PageSize: 4096, PageCount: 10, FreelistPages: 7}
	tests := []struct {
		limit int
		want  int
	}{{0, 0}, {3, 3}, {7, 7}, {20, 7}}
	for _, tt := range tests {
		if got := h.Reclaimable(tt.limit); got != tt.want {
			t.Errorf("Reclaimable(%d) = %d, want %d", tt.limit, got, tt.want)
		}
	}
}
