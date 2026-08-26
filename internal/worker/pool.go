package worker

import (
	"context"
	"example.com/georaster/internal/application"
	"example.com/georaster/internal/domain/job"
	"example.com/georaster/internal/domain/raster"
	"log/slog"
	"sync"
	"time"
)

type Pool struct {
	svc     *application.Service
	workers int
	logger  *slog.Logger
	cancel  context.CancelFunc
	wg      sync.WaitGroup
}

func New(s *application.Service, n int, l *slog.Logger) *Pool {
	if n < 1 {
		n = 1
	}
	if n > 32 {
		n = 32
	}
	return &Pool{svc: s, workers: n, logger: l}
}
func (p *Pool) Start(ctx context.Context) {
	ctx, cancel := context.WithCancel(ctx)
	p.cancel = cancel
	for i := 0; i < p.workers; i++ {
		p.wg.Add(1)
		go p.loop(ctx, i)
	}
}
func (p *Pool) Stop() {
	if p.cancel != nil {
		p.cancel()
	}
	p.wg.Wait()
}
func (p *Pool) loop(ctx context.Context, index int) {
	defer p.wg.Done()
	for {
		select {
		case <-ctx.Done():
			return
		case id := <-p.svc.JobsQueue:
			p.run(ctx, id, index)
		}
	}
}
func (p *Pool) run(ctx context.Context, id raster.JobID, index int) {
	j, err := p.svc.Jobs.Get(ctx, id)
	if err != nil {
		return
	}
	if j.Status != job.Running {
		p.logger.Info("job skipped", "worker", index, "job_id", id, "status", j.Status)
		return
	}
	p.logger.Info("job started", "worker", index, "job_id", id, "type", j.Type)
	for i := 0; i <= 20; i++ {
		select {
		case <-ctx.Done():
			return
		case <-time.After(10 * time.Millisecond):
		}
		cur, err := p.svc.Jobs.Get(ctx, id)
		if err != nil || cur.Status != job.Running {
			p.logger.Info("job aborted", "job_id", id, "status", cur.Status)
			return
		}
		cur.Progress = float64(i) / 20
		if err := p.svc.Jobs.Update(ctx, cur); err != nil {
			return
		}
	}
	cur, err := p.svc.Jobs.Get(ctx, id)
	if err != nil {
		return
	}
	if cur.Status != job.Running {
		p.logger.Info("job not marked succeeded", "job_id", id, "status", cur.Status)
		return
	}
	if err := cur.Transition(job.Succeeded); err != nil {
		p.logger.Info("job could not transition to succeeded", "job_id", id, "status", cur.Status, "error", err)
		return
	}
	cur.Progress = 1
	_ = p.svc.Jobs.Update(ctx, cur)
	p.logger.Info("job completed", "job_id", id)
}
