package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"time"
)

const (
	defaultBatch = 100
	sinkBufBytes = 64 << 10
	maxBodyBytes = 16 << 20
	defaultQueue = 256
)

// sink копит строки JSON Lines в буфере и сбрасывает их на диск пачкой,
// чтобы не делать системный вызов записи на каждую запись.
type sink struct {
	w       *bufio.Writer
	enc     *json.Encoder
	limit   int
	pending int
	rows    int
	flushes int
}

func newSink(out io.Writer, limit int) *sink {
	if limit <= 0 {
		limit = defaultBatch
	}
	w := bufio.NewWriterSize(out, sinkBufBytes)
	return &sink{w: w, enc: json.NewEncoder(w), limit: limit}
}

func (s *sink) add(rec any) error {
	if err := s.enc.Encode(rec); err != nil {
		return fmt.Errorf("encode: %w", err)
	}
	s.pending++
	if s.pending >= s.limit {
		return s.flush()
	}
	return nil
}

func (s *sink) flush() error {
	if s.pending == 0 {
		return nil
	}
	if err := s.w.Flush(); err != nil {
		return fmt.Errorf("flush: %w", err)
	}
	s.rows += s.pending
	s.flushes++
	s.pending = 0
	return nil
}

// drain читает канал до закрытия; пачка уходит на диск по размеру или по таймеру.
// После закрытия канала остаток тоже записывается.
func (s *sink) drain(in <-chan any, every time.Duration) error {
	tick := time.NewTicker(every)
	defer tick.Stop()
	var firstErr error
	keep := func(err error) {
		if err != nil && firstErr == nil {
			firstErr = err
		}
	}
	for {
		select {
		case rec, ok := <-in:
			if !ok {
				keep(s.flush())
				return firstErr
			}
			keep(s.add(rec))
		case <-tick.C:
			keep(s.flush())
		}
	}
}
