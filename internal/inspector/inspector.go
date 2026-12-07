package inspector

import (
	"bufio"
	"fmt"
	"os"
)

var maxbuffersize = 64 << 10

var procFiles = [4]string{
	"proc/net/tcp",
	"proc/net/TCP6",
	"proc/net/UDP",
	"proc/net/UDP6",
}

type Pool struct {
	reader chan *bufio.Reader
}

func newInspector() *Pool {
	readerPool := &Pool{
		reader: make(chan *bufio.Reader, 4),
	}
	for range 4 {
		readerPool.reader <- bufio.NewReaderSize(nil, maxbuffersize)
	}
	return readerPool
}

func (readerPool *Pool) ParseFile(path string) error {
	r := <-readerPool.reader
	defer func() {
		r.Reset(nil)
		readerPool.reader <- r
	}()

	f, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("error with %v opening file Error: %w", path, err)
	}
	defer f.Close()
	r.Reset(f)
	return nil
}

func path() string
