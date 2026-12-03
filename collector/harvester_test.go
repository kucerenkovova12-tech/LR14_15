package main

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func lines(b *bytes.Buffer) int { return strings.Count(b.String(), "\n") }

func TestSinkFlushesBySize(t *testing.T) {
	var buf bytes.Buffer
	s := newSink(&buf, 4)
	for i := range 10 {
		if err := s.add(map[string]int{"n": i}); err != nil {
			t.Fatal(err)
		}
	}
	if s.flushes != 2 || lines(&buf) != 8 {
		t.Fatalf("flushes=%d lines=%d", s.flushes, lines(&buf))
	}
	if err := s.flush(); err != nil {
		t.Fatal(err)
	}
	if s.rows != 10 || s.flushes != 3 {
		t.Fatalf("rows=%d flushes=%d", s.rows, s.flushes)
	}
}

func TestSinkDrainFlushesByTimer(t *testing.T) {
	var buf bytes.Buffer
	s := newSink(&buf, 500)
	in := make(chan any, 2)
	done := make(chan error)
	go func() { done <- s.drain(in, 25*time.Millisecond) }()
	in <- "a"
	in <- "b"
	time.Sleep(100 * time.Millisecond)
	if lines(&buf) != 2 {
		t.Fatalf("таймер не сбросил пачку, строк=%d", lines(&buf))
	}
	close(in)
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if s.flushes != 1 {
		t.Fatalf("flushes=%d", s.flushes)
	}
}

func fakeSource(t *testing.T) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case testPath:
			_, _ = w.Write([]byte(testBody))
		case "/garbage":
			_, _ = w.Write([]byte("not json"))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestHarvesterSinglePass(t *testing.T) {
	srv := fakeSource(t)
	var buf bytes.Buffer
	h := NewHarvester(Options{
		Sources:   []string{srv.URL + testPath, srv.URL + "/missing", srv.URL + "/garbage"},
		Batch:     2,
		FlushWait: time.Hour,
		Single:    true,
		ReqTimout: time.Second,
	}, srv.Client(), parse)
	if err := h.Start(context.Background(), &buf); err != nil {
		t.Fatal(err)
	}
	s := h.Summary()
	if s.Polls != 1 || s.Failed != 2 || s.Rows != testRecords {
		t.Fatalf("summary: %+v", s)
	}
	if lines(&buf) != testRecords {
		t.Fatalf("строк в выводе: %d", lines(&buf))
	}
}

func TestHarvesterStopsOnCancel(t *testing.T) {
	srv := fakeSource(t)
	var buf bytes.Buffer
	h := NewHarvester(Options{
		Sources:   []string{srv.URL + testPath},
		Every:     15 * time.Millisecond,
		Batch:     1000,
		FlushWait: time.Hour,
		ReqTimout: time.Second,
	}, srv.Client(), parse)

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- h.Start(ctx, &buf) }()
	time.Sleep(80 * time.Millisecond)
	cancel()

	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("Start не вернулся после cancel")
	}
	s := h.Summary()
	if s.Rows == 0 || int(s.Rows) != lines(&buf) {
		t.Fatalf("rows=%d, строк=%d", s.Rows, lines(&buf))
	}
	if s.Rows%testRecords != 0 {
		t.Fatalf("потеряна часть пачки: rows=%d", s.Rows)
	}
}
