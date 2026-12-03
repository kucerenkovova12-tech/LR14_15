package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

const fileStamp = "20060102T150405"

func main() {
	if err := run(); err != nil {
		slog.Error("сборщик упал", "err", err)
		os.Exit(1)
	}
}

func run() error {
	src := flag.String("sources", strings.Join(defaultSources, ","), "источники через запятую")
	dir := flag.String("out", "data", "куда писать .jsonl")
	every := flag.Duration("interval", 10*time.Second, "период опроса")
	batch := flag.Int("batch", defaultBatch, "строк в пачке")
	wait := flag.Duration("flush", 3*time.Second, "сброс пачки не реже чем раз в")
	single := flag.Bool("once", false, "один проход")
	limit := flag.Duration("duration", 0, "время работы, 0 = до Ctrl+C")
	reqTimeout := flag.Duration("timeout", 5*time.Second, "таймаут запроса")
	flag.Parse()

	if err := os.MkdirAll(*dir, 0o755); err != nil {
		return err
	}
	name := fmt.Sprintf("%s-%s.jsonl", datasetName, time.Now().UTC().Format(fileStamp))
	path := filepath.Join(*dir, name)
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt, syscall.SIGTERM)
	go func() {
		select {
		case s := <-sig:
			slog.Info("сигнал", "sig", s.String())
			cancel()
		case <-ctx.Done():
		}
	}()
	if *limit > 0 {
		time.AfterFunc(*limit, cancel)
	}

	h := NewHarvester(Options{
		Sources:   strings.Split(*src, ","),
		Every:     *every,
		Batch:     *batch,
		FlushWait: *wait,
		Single:    *single,
		ReqTimout: *reqTimeout,
	}, &http.Client{}, parse)

	slog.Info("старт", "file", path)
	if err := h.Start(ctx, f); err != nil {
		return err
	}
	s := h.Summary()
	slog.Info("итог", "polls", s.Polls, "failed", s.Failed, "rows", s.Rows, "writes", s.Writes)
	return nil
}
