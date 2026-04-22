package autosave

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"
	"time"

	"github.com/simple-demo-app-for-bmad/todo/internal/domain"
	"github.com/simple-demo-app-for-bmad/todo/internal/store"
)

// DefaultMaxConsecutiveFailures bounds how many recoverable autosave failures (e.g.
// transient lock contention or permission flaps) the runner will tolerate before
// returning a terminal error from [Runner.Run]. Cmd layer surfaces that error on
// stderr and exits non-zero (FR15: never silently lose work).
const DefaultMaxConsecutiveFailures = 5

// ErrorLogger is invoked for non-fatal autosave failures. Implementations should
// write a single line to stderr (or wherever the cmd layer routes diagnostics).
// A nil logger is treated as a no-op.
type ErrorLogger func(format string, args ...any)

// Option configures a [Runner] at construction time.
type Option func(*Runner)

// WithErrorLogger installs a logger for recoverable save failures. Without one,
// recoverable failures are still tracked (dirty stays true, counter advances)
// but produce no diagnostic output until the threshold trips.
func WithErrorLogger(fn ErrorLogger) Option {
	return func(r *Runner) {
		if fn != nil {
			r.errLog = fn
		}
	}
}

// WithMaxConsecutiveFailures overrides [DefaultMaxConsecutiveFailures]. Values <= 0
// are ignored (default is preserved).
func WithMaxConsecutiveFailures(n int) Option {
	return func(r *Runner) {
		if n > 0 {
			r.maxConsecutiveFailures = n
		}
	}
}

// Runner periodically persists in-memory tasks when marked dirty. On recoverable
// save errors it keeps state dirty and retries on the next tick; on terminal
// errors (or after too many consecutive recoverable failures) it returns from
// [Runner.Run]. On context cancel, it performs one best-effort final save when
// dirty so a Ctrl+C never silently drops the last in-memory edits (FR15).
type Runner struct {
	path                   string
	interval               time.Duration
	maxConsecutiveFailures int
	errLog                 ErrorLogger

	mu                  sync.Mutex
	tasks               []domain.Task
	dirty               bool
	consecutiveFailures int
}

// NewRunner builds a runner whose initial snapshot is treated as clean relative to disk
// (caller should pass the same tasks last loaded from or written to path).
func NewRunner(storePath string, interval time.Duration, initial []domain.Task, opts ...Option) *Runner {
	r := &Runner{
		path:                   storePath,
		interval:               interval,
		maxConsecutiveFailures: DefaultMaxConsecutiveFailures,
		errLog:                 func(string, ...any) {},
		tasks:                  cloneTasks(initial),
	}
	for _, opt := range opts {
		opt(r)
	}
	return r
}

// ReplaceTasks updates in-memory tasks and marks state dirty (unsaved vs last successful Save).
func (r *Runner) ReplaceTasks(tasks []domain.Task) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.tasks = cloneTasks(tasks)
	r.dirty = true
}

// Run blocks until ctx is canceled or a terminal save error occurs. If interval <= 0,
// no ticker is started and the function only waits for ctx (periodic autosave disabled).
//
// On ctx cancel, if state is dirty Run performs ONE best-effort final [store.Save]
// before returning. A successful flush returns ctx.Err() (the canonical clean-shutdown
// signal); a failed flush returns a wrapped error so the cmd layer can surface it on
// stderr and exit non-zero.
func (r *Runner) Run(ctx context.Context) error {
	if r.interval <= 0 {
		<-ctx.Done()
		return r.flushOnShutdown(ctx.Err())
	}

	ticker := time.NewTicker(r.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return r.flushOnShutdown(ctx.Err())
		case <-ticker.C:
			if err := r.tick(); err != nil {
				return err
			}
		}
	}
}

// tick performs one save attempt when dirty. Recoverable failures keep dirty=true,
// log via errLog, and advance the consecutive-failure counter. Terminal failures
// (or counter > threshold) return a non-nil error to stop the loop.
func (r *Runner) tick() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if !r.dirty {
		return nil
	}
	tasks := cloneTasks(r.tasks)
	if err := store.Save(r.path, tasks); err != nil {
		if isTerminalSaveErr(err) {
			return fmt.Errorf("autosave: terminal error saving %q: %w", r.path, err)
		}
		r.consecutiveFailures++
		r.errLog("cannot write task store at %q: %v; will retry on next tick (%d consecutive failures)", r.path, err, r.consecutiveFailures)
		// Trip the circuit breaker on the Nth failure (>=), matching the documented
		// "after N consecutive failures, exit non-zero" contract in README/architecture.
		if r.consecutiveFailures >= r.maxConsecutiveFailures {
			return fmt.Errorf("autosave: %d consecutive recoverable failures saving %q reached threshold (%d); last error: %w", r.consecutiveFailures, r.path, r.maxConsecutiveFailures, err)
		}
		return nil
	}
	r.consecutiveFailures = 0
	r.dirty = false
	return nil
}

// flushOnShutdown attempts ONE store.Save when dirty. Returns ctxErr unchanged on
// success (or when nothing was dirty); returns a wrapped flush error on failure.
func (r *Runner) flushOnShutdown(ctxErr error) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if !r.dirty {
		return ctxErr
	}
	tasks := cloneTasks(r.tasks)
	if err := store.Save(r.path, tasks); err != nil {
		r.errLog("flush on shutdown: cannot write task store at %q: %v", r.path, err)
		return fmt.Errorf("autosave: flush on shutdown saving %q: %w", r.path, err)
	}
	r.dirty = false
	return ctxErr
}

// isTerminalSaveErr classifies errors that cannot be expected to clear by retrying.
// Everything else is treated as recoverable — the consecutive-failure threshold acts
// as a circuit breaker for persistent transient failures (FR15 spirit: surface, do
// not silently swallow).
func isTerminalSaveErr(err error) bool {
	if errors.Is(err, store.ErrEmptyStorePath) ||
		errors.Is(err, store.ErrInvalidStorePath) ||
		errors.Is(err, store.ErrMarshalTask) {
		// Marshal failures are deterministic: retrying with the same in-memory data
		// will fail again, so this must be terminal (do not loop silently).
		return true
	}
	var sv store.SchemaVersionError
	return errors.As(err, &sv)
}

// isRecoverableSaveErr is exposed for tests that want to assert the classification
// table directly. It returns true for any non-nil, non-terminal error: the runner
// retries unknown IO/lock/permission failures and lets the consecutive-failure
// circuit breaker (DefaultMaxConsecutiveFailures) decide when to give up.
func isRecoverableSaveErr(err error) bool {
	if err == nil {
		return false
	}
	return !isTerminalSaveErr(err)
}

func cloneTasks(t []domain.Task) []domain.Task {
	if t == nil {
		return nil
	}
	return slices.Clone(t)
}
