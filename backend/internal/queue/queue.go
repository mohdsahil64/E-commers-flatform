// Package queue is a small Redis-backed job queue.
//
// Why: e-mails (order placed, password reset, payouts, ...) used to be sent
// from a goroutine inside the API request. If the process restarted, or SMTP
// was slow, mails were lost or piled up as goroutines. Now the API only pushes
// a job into a Redis list (fast) and worker goroutines send it in the
// background, with retries. Any number of API instances can push, and any
// number of workers (in the API or in the separate cmd/worker process) can pop:
// Redis hands each job to exactly one worker.
//
// When Redis is not available the queue falls back to sending directly, so
// local development keeps working without Redis.
package queue

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/zolido/backend/internal/notify"
)

const (
	// EmailQueueKey holds pending e-mail jobs (LPUSH in, BRPOP out = FIFO).
	EmailQueueKey = "zolido:queue:email"
	// EmailDeadKey holds jobs that failed MaxAttempts times, for inspection.
	EmailDeadKey = "zolido:queue:email:dead"
	// MaxAttempts is how many times a job is tried before it is dead-lettered.
	MaxAttempts = 4
)

type emailJob struct {
	Msg      notify.EmailMessage `json:"msg"`
	Attempts int                 `json:"attempts"`
	Created  time.Time           `json:"created"`
}

// EmailSender implements notify.EmailSender by enqueueing the message.
// Drop it into the Dispatcher in place of the real sender.
type EmailSender struct {
	rdb    *redis.Client
	direct notify.EmailSender
	logger *slog.Logger
}

// NewEmailSender wraps the real sender. rdb may be nil (no Redis): then Send
// delivers directly.
func NewEmailSender(rdb *redis.Client, direct notify.EmailSender, logger *slog.Logger) *EmailSender {
	return &EmailSender{rdb: rdb, direct: direct, logger: logger}
}

// Name reports the underlying provider name (callers use it to detect "log").
func (q *EmailSender) Name() string { return q.direct.Name() }

// Send enqueues the message. It only fails if Redis rejects the push; in that
// case it falls back to a direct send so the mail is not lost.
func (q *EmailSender) Send(ctx context.Context, msg notify.EmailMessage) error {
	if q.rdb == nil {
		return q.direct.Send(ctx, msg)
	}
	data, err := json.Marshal(emailJob{Msg: msg, Created: time.Now()})
	if err != nil {
		return err
	}
	pushCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := q.rdb.LPush(pushCtx, EmailQueueKey, data).Err(); err != nil {
		q.logger.Warn("email enqueue failed; sending directly", "error", err)
		return q.direct.Send(ctx, msg)
	}
	return nil
}

// Workers pops e-mail jobs and sends them with the real sender.
type Workers struct {
	rdb    *redis.Client
	direct notify.EmailSender
	logger *slog.Logger
	wg     sync.WaitGroup
}

// NewWorkers builds a worker pool. Call Start, then Stop on shutdown.
func NewWorkers(rdb *redis.Client, direct notify.EmailSender, logger *slog.Logger) *Workers {
	return &Workers{rdb: rdb, direct: direct, logger: logger}
}

// Start launches n worker goroutines. They exit when ctx is cancelled.
// Does nothing when Redis is unavailable or n <= 0.
func (w *Workers) Start(ctx context.Context, n int) {
	if w.rdb == nil || n <= 0 {
		return
	}
	w.logger.Info("email queue workers started", "workers", n)
	for i := 0; i < n; i++ {
		w.wg.Add(1)
		go func() {
			defer w.wg.Done()
			w.loop(ctx)
		}()
	}
}

// Wait blocks until all workers have exited (after ctx was cancelled).
func (w *Workers) Wait() { w.wg.Wait() }

func (w *Workers) loop(ctx context.Context) {
	for {
		if ctx.Err() != nil {
			return
		}
		// Block up to 5s waiting for a job, then loop to re-check ctx.
		res, err := w.rdb.BRPop(ctx, 5*time.Second, EmailQueueKey).Result()
		if err != nil {
			if errors.Is(err, redis.Nil) || ctx.Err() != nil {
				continue
			}
			w.logger.Warn("email queue pop failed", "error", err)
			time.Sleep(2 * time.Second)
			continue
		}
		if len(res) != 2 {
			continue
		}
		w.handle(res[1])
	}
}

func (w *Workers) handle(raw string) {
	var job emailJob
	if err := json.Unmarshal([]byte(raw), &job); err != nil {
		w.logger.Warn("email queue: bad job dropped", "error", err)
		return
	}
	sendCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	err := w.direct.Send(sendCtx, job.Msg)
	cancel()
	if err == nil {
		return
	}

	job.Attempts++
	data, _ := json.Marshal(job)
	bg := context.Background()
	if job.Attempts >= MaxAttempts {
		w.logger.Error("email permanently failed; moved to dead-letter list",
			"to", job.Msg.To, "subject", job.Msg.Subject, "error", err)
		_ = w.rdb.LPush(bg, EmailDeadKey, data).Err()
		return
	}
	// Back off a little (2s, 4s, 8s) and put it back on the queue.
	w.logger.Warn("email send failed; will retry", "to", job.Msg.To, "attempt", job.Attempts, "error", err)
	delay := time.Duration(1<<job.Attempts) * time.Second
	go func() {
		time.Sleep(delay)
		_ = w.rdb.LPush(bg, EmailQueueKey, data).Err()
	}()
}
