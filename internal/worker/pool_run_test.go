package worker

import (
	"context"
	"io"
	"log/slog"
	"sync"
	"testing"
	"time"

	"example.com/georaster/internal/application"
	"example.com/georaster/internal/domain/job"
	"example.com/georaster/internal/memory"
	"example.com/georaster/internal/objectstore"
)

func newPoolService() *application.Service {
	store := memory.NewStore()
	return application.New(memory.DatasetRepo{S: store}, memory.JobRepo{S: store}, memory.ArtifactRepo{S: store}, objectstore.New())
}

func newPoolLogger() *slog.Logger { return slog.New(slog.NewTextHandler(io.Discard, nil)) }

func TestPoolRunSkipsNonRunningJob(t *testing.T) {
	svc := newPoolService()
	p := New(svc, 1, newPoolLogger())
	ctx := context.Background()
	j := job.Job{ID: "job-4", DatasetID: "ds-4", Type: job.Pyramid, Status: job.Planned}
	if err := svc.Jobs.Create(ctx, j); err != nil {
		t.Fatal(err)
	}
	if err := svc.CancelJob(ctx, "job-4"); err != nil {
		t.Fatal(err)
	}
	p.run(ctx, "job-4", 0)
	got, _ := svc.Jobs.Get(ctx, "job-4")
	if got.Status != job.Cancelled {
		t.Errorf("expected cancelled, got %s", got.Status)
	}
}

func TestConcurrentCancelKeepsTerminal(t *testing.T) {
	svc := newPoolService()
	p := New(svc, 2, newPoolLogger())
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	p.Start(ctx)
	defer p.Stop()

	j := job.Job{ID: "job-3", DatasetID: "ds-3", Type: job.Mosaic, Status: job.Planned}
	if err := svc.Jobs.Create(ctx, j); err != nil {
		t.Fatal(err)
	}
	if err := svc.StartJob(ctx, "job-3"); err != nil {
		t.Fatal(err)
	}

	start := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		<-start
		_ = svc.CancelJob(context.Background(), "job-3")
	}()
	go func() {
		defer wg.Done()
		<-start
		deadline := time.Now().Add(3 * time.Second)
		var got job.Job
		for time.Now().Before(deadline) {
			got, _ = svc.Jobs.Get(context.Background(), "job-3")
			if got.Status == job.Succeeded {
				break
			}
			time.Sleep(5 * time.Millisecond)
		}
		if got.Status != job.Cancelled {
			t.Errorf("expected cancelled, got %s", got.Status)
		}
	}()
	close(start)
	wg.Wait()
}
