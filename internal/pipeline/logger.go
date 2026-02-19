package pipeline

import (
	"log/slog"
	"sync"
	"time"

	"github.com/kuntardivyang/cortexapi/internal/store"
)

type LogEntry struct {
	Timestamp    time.Time
	RouteID      string
	ConsumerID   string
	Method       string
	Path         string
	StatusCode   int
	LatencyMs    float64
	RequestSize  int
	ResponseSize int
	IP           string
	UserAgent    string
	Error        string
}

type Pipeline struct {
	store    *store.Store
	ch       chan LogEntry
	wg       sync.WaitGroup
	stopCh   chan struct{}
	handlers []func(LogEntry)
}

func New(s *store.Store, bufferSize int) *Pipeline {
	if bufferSize <= 0 {
		bufferSize = 10000
	}
	return &Pipeline{
		store:  s,
		ch:     make(chan LogEntry, bufferSize),
		stopCh: make(chan struct{}),
	}
}

// OnLog registers a handler called for each log entry (for sampling, metrics, etc.)
func (p *Pipeline) OnLog(fn func(LogEntry)) {
	p.handlers = append(p.handlers, fn)
}

// Push sends a log entry to the pipeline. Non-blocking — drops if buffer is full.
func (p *Pipeline) Push(entry LogEntry) {
	select {
	case p.ch <- entry:
	default:
		slog.Warn("log pipeline buffer full, dropping entry")
	}
}

// Start begins the pipeline workers.
func (p *Pipeline) Start(workers int) {
	if workers <= 0 {
		workers = 2
	}
	for i := 0; i < workers; i++ {
		p.wg.Add(1)
		go p.worker()
	}
	slog.Info("log pipeline started", "workers", workers, "buffer", cap(p.ch))
}

// Stop gracefully drains and stops the pipeline.
func (p *Pipeline) Stop() {
	close(p.stopCh)
	close(p.ch)
	p.wg.Wait()
	slog.Info("log pipeline stopped")
}

func (p *Pipeline) worker() {
	defer p.wg.Done()

	batch := make([]LogEntry, 0, 100)
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()

	for {
		select {
		case entry, ok := <-p.ch:
			if !ok {
				// Channel closed, flush remaining
				p.flushBatch(batch)
				return
			}
			// Notify handlers
			for _, h := range p.handlers {
				h(entry)
			}
			batch = append(batch, entry)
			if len(batch) >= 100 {
				p.flushBatch(batch)
				batch = batch[:0]
			}

		case <-ticker.C:
			if len(batch) > 0 {
				p.flushBatch(batch)
				batch = batch[:0]
			}

		case <-p.stopCh:
			// Drain remaining
			for entry := range p.ch {
				for _, h := range p.handlers {
					h(entry)
				}
				batch = append(batch, entry)
			}
			p.flushBatch(batch)
			return
		}
	}
}

func (p *Pipeline) flushBatch(batch []LogEntry) {
	for _, entry := range batch {
		log := &store.RequestLog{
			Timestamp:    entry.Timestamp,
			RouteID:      entry.RouteID,
			ConsumerID:   entry.ConsumerID,
			Method:       entry.Method,
			Path:         entry.Path,
			StatusCode:   entry.StatusCode,
			LatencyMs:    entry.LatencyMs,
			RequestSize:  entry.RequestSize,
			ResponseSize: entry.ResponseSize,
			IP:           entry.IP,
			UserAgent:    entry.UserAgent,
			Error:        entry.Error,
		}
		if err := p.store.InsertLog(log); err != nil {
			slog.Error("failed to insert log", "error", err)
		}
	}
}
