package sqlite

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
)

const HeaderSize = 100

var magic = []byte("SQLite format 3\x00")

type Header struct {
	PageSize      int
	PageCount     uint32
	FreelistTrunk uint32
	FreelistPages uint32
	FileSize      int64
}

func ReadHeader(path string) (Header, error) {
	f, err := os.Open(path)
	if err != nil {
		return Header{}, err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return Header{}, err
	}
	return ParseHeader(f, info.Size())
}

func ParseHeader(r io.Reader, fileSize int64) (Header, error) {
	buf := make([]byte, HeaderSize)
	if _, err := io.ReadFull(r, buf); err != nil {
		return Header{}, fmt.Errorf("read header: %w", err)
	}
	if string(buf[:16]) != string(magic) {
		return Header{}, errors.New("not a SQLite 3 database")
	}
	raw := binary.BigEndian.Uint16(buf[16:18])
	pageSize := int(raw)
	if raw == 1 {
		pageSize = 65536
	}
	if pageSize < 512 || pageSize > 65536 || pageSize&(pageSize-1) != 0 {
		return Header{}, fmt.Errorf("invalid page size %d", pageSize)
	}
	h := Header{
		PageSize:      pageSize,
		PageCount:     binary.BigEndian.Uint32(buf[28:32]),
		FreelistTrunk: binary.BigEndian.Uint32(buf[32:36]),
		FreelistPages: binary.BigEndian.Uint32(buf[36:40]),
		FileSize:      fileSize,
	}
	if h.PageCount == 0 && fileSize > 0 {
		h.PageCount = uint32(fileSize / int64(pageSize))
	}
	if err := h.Validate(); err != nil {
		return Header{}, err
	}
	return h, nil
}

func (h Header) Validate() error {
	if h.PageSize <= 0 {
		return errors.New("page size must be positive")
	}
	if h.PageCount == 0 {
		return errors.New("database has no pages")
	}
	if h.FreelistPages > h.PageCount {
		return fmt.Errorf("freelist pages %d exceed page count %d", h.FreelistPages, h.PageCount)
	}
	return nil
}

func (h Header) LivePages() uint32 {
	return h.PageCount - h.FreelistPages
}

func (h Header) Reclaimable(limit int) int {
	if limit <= 0 {
		return 0
	}
	free := int(h.FreelistPages)
	if limit < free {
		return limit
	}
	return free
}
