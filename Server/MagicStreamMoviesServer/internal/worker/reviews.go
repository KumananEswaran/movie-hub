// Package worker analyses queued reviews in the background.
package worker

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"time"

	"github.com/KumananEswaran/MagicStreamMovies/Server/MagicStreamMoviesServer/internal/models"
	"github.com/KumananEswaran/MagicStreamMovies/Server/MagicStreamMoviesServer/internal/repository"
)

const (
	rankTimeout = 35 * time.Second
	jobTimeout  = 45 * time.Second
	stuckAfter  = 2 * time.Minute
)

type Queue interface {
	Claim(ctx context.Context, now time.Time) (models.Review, error)
	Complete(ctx context.Context, review models.Review, ranking models.Ranking, now time.Time) error
	Retry(ctx context.Context, review models.Review, runAfter time.Time) error
	Fail(ctx context.Context, review models.Review, now time.Time) error
	Release(ctx context.Context, claimedBefore time.Time) error
}

type Ranker interface {
	Rank(ctx context.Context, text string) (models.Ranking, error)
}

type Pool struct {
	queue  Queue
	ranker Ranker
	log    *slog.Logger
	size   int
	poll   time.Duration
	delays []time.Duration
	wake   chan struct{}
}

func New(queue Queue, ranker Ranker, log *slog.Logger, size int) *Pool {
	return &Pool{
		queue:  queue,
		ranker: ranker,
		log:    log,
		size:   size,
		poll:   2 * time.Second,
		delays: []time.Duration{5 * time.Second, 30 * time.Second},
		wake:   make(chan struct{}, size),
	}
}

func (p *Pool) Wake() {
	select {
	case p.wake <- struct{}{}:
	default:
	}
}

func (p *Pool) Run(ctx context.Context) {
	var wg sync.WaitGroup
	for range p.size {
		wg.Go(func() { p.work(ctx) })
	}
	defer wg.Wait()

	ticker := time.NewTicker(stuckAfter / 2)
	defer ticker.Stop()
	for {
		if err := p.queue.Release(ctx, time.Now().Add(-stuckAfter)); err != nil && ctx.Err() == nil {
			p.log.Error("release stuck reviews", "error", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func (p *Pool) work(ctx context.Context) {
	ticker := time.NewTicker(p.poll)
	defer ticker.Stop()
	for {
		for ctx.Err() == nil && p.next(ctx) {
		}
		select {
		case <-ctx.Done():
			return
		case <-p.wake:
		case <-ticker.C:
		}
	}
}

func (p *Pool) next(ctx context.Context) bool {
	review, err := p.queue.Claim(ctx, time.Now())
	if err != nil {
		if !errors.Is(err, repository.ErrNotFound) && ctx.Err() == nil {
			p.log.Error("claim review", "error", err)
		}
		return false
	}

	// A claimed review is finished even during shutdown, so it isn't left half done.
	jobCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), jobTimeout)
	defer cancel()
	if err := p.analyse(jobCtx, review); err != nil {
		p.log.Error("save review result", "review", review.ID.Hex(), "error", err)
	}
	return true
}

func (p *Pool) analyse(ctx context.Context, review models.Review) error {
	attempts := len(p.delays) + 1
	// Over the limit means earlier workers died on this review without reporting.
	if review.Attempts > attempts {
		return p.queue.Fail(ctx, review, time.Now())
	}

	rankCtx, cancel := context.WithTimeout(ctx, rankTimeout)
	defer cancel()
	ranking, err := p.ranker.Rank(rankCtx, review.Text)
	if err == nil {
		return p.queue.Complete(ctx, review, ranking, time.Now())
	}

	p.log.Warn("analyse review", "review", review.ID.Hex(), "attempt", review.Attempts, "error", err)
	if review.Attempts >= attempts {
		return p.queue.Fail(ctx, review, time.Now())
	}
	return p.queue.Retry(ctx, review, time.Now().Add(p.delays[max(review.Attempts, 1)-1]))
}
