// Command worker runs only the background e-mail queue workers (no HTTP).
//
// Use it when you scale out: run several API servers with QUEUE_WORKERS=0 and
// one or more of these workers. Jobs are shared through Redis, so adding more
// worker processes simply drains the queue faster.
package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/zolido/backend/internal/app"
	"github.com/zolido/backend/internal/notify"
	"github.com/zolido/backend/internal/queue"
)

func main() {
	a, err := app.New(context.Background())
	if err != nil {
		panic(err)
	}
	defer a.Close()

	if !a.Redis.Available() {
		a.Logger.Error("worker needs Redis (REDIS_URL) to read the job queue")
		os.Exit(1)
	}

	n := a.Config.Redis.QueueWorkers
	if n <= 0 {
		n = 4
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	dispatcher := notify.NewDispatcher(a.Config, a.Logger)
	w := queue.NewWorkers(a.Redis.Raw(), dispatcher.Email, a.Logger)
	w.Start(ctx, n)

	<-ctx.Done()
	a.Logger.Info("worker shutting down; finishing in-flight jobs")
	w.Wait()
}
