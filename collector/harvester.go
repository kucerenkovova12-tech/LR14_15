package main

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"sync"
	"sync/atomic"
	"time"
)

// Parser превращает ответ источника в записи.
type Parser func(source string, body []byte, now time.Time) ([]any, error)

type Options struct {
	Sources   []string
	Every     time.Duration // период опроса
	Batch     int
	FlushWait time.Duration
	Single    bool // один проход
	ReqTimout time.Duration
	Queue     int
}

type Summary struct {
	Polls  int64
	Failed int64
	Rows   int64
	Writes int64
}

type Harvester struct {
	opt    Options
	http   *http.Client
	parser Parser
	polls  atomic.Int64
	failed atomic.Int64
	sum    Summary
}

func NewHarvester(opt Options, client *http.Client, p Parser) *Harvester {
	if opt.Queue <= 0 {
		opt.Queue = defaultQueue
	}
	return &Harvester{opt: opt, http: client, parser: p}
}

func (h *Harvester) Summary() Summary {
	s := h.sum
	s.Polls = h.polls.Load()
	s.Failed = h.failed.Load()
	return s
}

// Start крутится до отмены ctx или до конца одиночного прохода.
// При остановке новые опросы не стартуют, начатые запросы дорабатывают,
// и только потом закрывается очередь и сбрасывается sink.
func (h *Harvester) Start(ctx context.Context, out io.Writer) error {
	queue := make(chan any, h.opt.Queue)
	snk := newSink(out, h.opt.Batch)
	sinkErr := make(chan error, 1)
	go func() { sinkErr <- snk.drain(queue, h.opt.FlushWait) }()

	var active sync.WaitGroup
	round := func() {
		for _, src := range h.opt.Sources {
			active.Add(1)
			go func() {
				defer active.Done()
				h.harvest(src, queue)
			}()
		}
	}

	round()
	if !h.opt.Single {
		h.repeat(ctx, round)
	}

	active.Wait()
	close(queue)
	err := <-sinkErr
	h.sum.Rows = int64(snk.rows)
	h.sum.Writes = int64(snk.flushes)
	return err
}

func (h *Harvester) repeat(ctx context.Context, round func()) {
	tick := time.NewTicker(h.opt.Every)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			slog.Info("остановка: жду активные запросы")
			return
		case <-tick.C:
			round()
		}
	}
}

func (h *Harvester) harvest(src string, queue chan<- any) {
	recs, err := h.fetch(src)
	if err != nil {
		h.failed.Add(1)
		slog.Error("источник не ответил", "src", src, "err", err)
		return
	}
	h.polls.Add(1)
	for _, r := range recs {
		queue <- r
	}
	slog.Info("получено", "src", src, "records", len(recs))
}

// Таймаут запроса берётся от Background, а не от ctx: сигнал не рвёт уже начатый запрос.
func (h *Harvester) fetch(src string) ([]any, error) {
	ctx, cancel := context.WithTimeout(context.Background(), h.opt.ReqTimout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, src, nil)
	if err != nil {
		return nil, err
	}
	resp, err := h.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("status %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxBodyBytes))
	if err != nil {
		return nil, fmt.Errorf("read: %w", err)
	}
	recs, err := h.parser(src, body, time.Now().UTC())
	if err != nil {
		return nil, fmt.Errorf("parse: %w", err)
	}
	return recs, nil
}
