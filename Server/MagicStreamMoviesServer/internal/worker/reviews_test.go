package worker

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"sync"
	"testing"
	"time"

	"github.com/KumananEswaran/MagicStreamMovies/Server/MagicStreamMoviesServer/internal/models"
	"github.com/KumananEswaran/MagicStreamMovies/Server/MagicStreamMoviesServer/internal/repository"
)

var discard = slog.New(slog.NewTextHandler(io.Discard, nil))

type fakeQueue struct {
	mu        sync.Mutex
	pending   []models.Review
	completed map[string]int
	retried   []time.Duration
	failed    int
	done      chan struct{}
}

func (q *fakeQueue) Claim(context.Context, time.Time) (models.Review, error) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if len(q.pending) == 0 {
		return models.Review{}, repository.ErrNotFound
	}
	review := q.pending[0]
	q.pending = q.pending[1:]
	review.Attempts++
	return review, nil
}

func (q *fakeQueue) Complete(ctx context.Context, r models.Review, _ models.Ranking, _ time.Time) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	q.mu.Lock()
	defer q.mu.Unlock()
	q.completed[r.Text]++
	if q.done != nil {
		q.done <- struct{}{}
	}
	return nil
}

func (q *fakeQueue) Retry(_ context.Context, r models.Review, runAfter time.Time) error {
	q.retried = append(q.retried, time.Until(runAfter).Round(time.Second))
	q.pending = append(q.pending, r)
	return nil
}

func (q *fakeQueue) Fail(context.Context, models.Review, time.Time) error {
	q.failed++
	return nil
}

func (q *fakeQueue) Release(context.Context, time.Time) error { return nil }

type rankFunc func(context.Context) error

func (f rankFunc) Rank(ctx context.Context, _ string) (models.Ranking, error) {
	return models.Ranking{RankingValue: 1}, f(ctx)
}

func TestEachReviewHandledOnce(t *testing.T) {
	const count = 50
	queue := &fakeQueue{completed: map[string]int{}, done: make(chan struct{}, count)}
	for i := range count {
		queue.pending = append(queue.pending, models.Review{Text: string(rune('A' + i))})
	}
	pool := New(queue, rankFunc(func(context.Context) error { return nil }), discard, 3)

	ctx, cancel := context.WithCancel(context.Background())
	stopped := make(chan struct{})
	go func() { pool.Run(ctx); close(stopped) }()
	for range count {
		select {
		case <-queue.done:
		case <-time.After(5 * time.Second):
			t.Fatal("reviews not processed")
		}
	}
	cancel()
	<-stopped

	if len(queue.completed) != count {
		t.Errorf("completed %d reviews, want %d", len(queue.completed), count)
	}
	for text, times := range queue.completed {
		if times != 1 {
			t.Errorf("%s completed %d times", text, times)
		}
	}
}

func TestRetriesThenFails(t *testing.T) {
	queue := &fakeQueue{pending: []models.Review{{Text: "review"}}}
	pool := New(queue, rankFunc(func(context.Context) error { return errors.New("model down") }), discard, 1)

	for pool.next(context.Background()) {
	}

	if len(queue.retried) != 2 || queue.retried[0] != 5*time.Second || queue.retried[1] != 30*time.Second {
		t.Errorf("retry delays = %v", queue.retried)
	}
	if queue.failed != 1 {
		t.Errorf("failed %d times, want 1", queue.failed)
	}
}

func TestShutdownFinishesReviewInHand(t *testing.T) {
	queue := &fakeQueue{completed: map[string]int{}, pending: []models.Review{{Text: "first"}, {Text: "second"}}}
	ctx, cancel := context.WithCancel(context.Background())
	// The server is told to stop while the model is still working.
	pool := New(queue, rankFunc(func(jobCtx context.Context) error {
		cancel()
		return jobCtx.Err()
	}), discard, 1)

	pool.Run(ctx)

	if queue.completed["first"] != 1 {
		t.Error("review in hand was not saved")
	}
	if len(queue.pending) != 1 {
		t.Errorf("%d reviews left, want the second still queued", len(queue.pending))
	}
}
