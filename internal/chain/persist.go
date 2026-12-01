package chain

import (
	"bufio"
	"bytes"
	"encoding/json"
	"io"
	"os"
	"sync"
)

func encodeBlocks(out io.Writer, blocks []Block) error {
	w := bufio.NewWriter(out)
	for _, b := range blocks {
		data, err := json.Marshal(b)
		if err != nil {
			return err
		}
		w.Write(data)
		w.WriteByte('\n')
	}
	return w.Flush()
}

// writeBlocks writes all blocks (one JSON line each) to a temporary file,
// flushes it to disk and renames it over path, so a crash never leaves a
// half written file.
func writeBlocks(path string, blocks []Block) error {
	tmp := path + ".tmp"
	f, err := os.OpenFile(tmp, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	if err := encodeBlocks(f, blocks); err != nil {
		f.Close()
		return err
	}
	if err := f.Sync(); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// appendBlocks adds blocks at the end of an existing chain file and
// flushes them to disk.
func appendBlocks(path string, blocks []Block) error {
	f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	if err := encodeBlocks(f, blocks); err != nil {
		f.Close()
		return err
	}
	if err := f.Sync(); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

// Save writes every block (one JSON line each) to a file.
func (c *Chain) Save(path string) error {
	c.mu.RLock()
	blocks := append([]Block(nil), c.blocks...)
	c.mu.RUnlock()
	return writeBlocks(path, blocks)
}

// Store keeps a chain file up to date by appending only the new blocks.
// After a reorganisation, when the file no longer matches the start of the
// chain, it rewrites the whole file once.
type Store struct {
	mu   sync.Mutex
	path string
	n    int    // number of blocks already in the file
	tip  string // hash of the last block in the file
}

// NewStore assumes the file at path already holds exactly the chain c
// (it was just loaded or just saved).
func NewStore(path string, c *Chain) *Store {
	c.mu.RLock()
	defer c.mu.RUnlock()
	n := len(c.blocks)
	return &Store{path: path, n: n, tip: c.blocks[n-1].Hash}
}

// Sync brings the file up to date with the chain and returns how many
// blocks it wrote.
func (s *Store) Sync(c *Chain) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	c.mu.RLock()
	intact := s.n > 0 && s.n <= len(c.blocks) && c.blocks[s.n-1].Hash == s.tip
	var blocks []Block
	if intact {
		blocks = append([]Block(nil), c.blocks[s.n:]...)
	} else {
		blocks = append([]Block(nil), c.blocks...)
	}
	c.mu.RUnlock()

	if intact {
		if len(blocks) == 0 {
			return 0, nil
		}
		if err := appendBlocks(s.path, blocks); err != nil {
			return 0, err
		}
		s.n += len(blocks)
	} else {
		if err := writeBlocks(s.path, blocks); err != nil {
			return 0, err
		}
		s.n = len(blocks)
	}
	s.tip = blocks[len(blocks)-1].Hash
	return len(blocks), nil
}

// RepairTornTail removes an incomplete last line, which a crash in the
// middle of an append can leave. The removed bytes are kept in path+".torn".
// It reports whether anything was removed.
func RepairTornTail(path string) (bool, error) {
	f, err := os.Open(path)
	if err != nil {
		return false, err
	}
	st, err := f.Stat()
	if err != nil {
		f.Close()
		return false, err
	}
	if st.Size() == 0 {
		f.Close()
		return false, nil
	}
	last := make([]byte, 1)
	_, err = f.ReadAt(last, st.Size()-1)
	f.Close()
	if err != nil {
		return false, err
	}
	if last[0] == '\n' {
		return false, nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return false, err
	}
	cut := bytes.LastIndexByte(data, '\n') + 1
	if err := os.WriteFile(path+".torn", data[cut:], 0o600); err != nil {
		return false, err
	}
	if err := os.Truncate(path, int64(cut)); err != nil {
		return false, err
	}
	return true, nil
}
