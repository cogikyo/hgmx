package auth

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"slices"
	"sync"
	"time"

	"gorm.io/gorm"

	"github.com/cogikyo/hgmx/pg"
)

type stream struct {
	session, user pg.ID
	cancel        context.CancelFunc
}

type streams struct {
	mu   sync.Mutex
	open map[*stream]struct{}
}

// SessionContext follows r and ends when this Auth deletes the session.
// Paired and non-rolling sessions set a deadline at the session's end.
// Defer the returned stop function. Signed-out requests start cancelled.
// Deletes by other processes, including the CLI, do not cancel it.
// Neither do later refusals by [Host.Allow] or [GuestAccess.Allow].
func (a *Auth) SessionContext(r *http.Request) (context.Context, func()) {
	parent := r.Context()
	_, s, err := a.browserSession(r)
	if err != nil {
		if parent.Err() == nil && !errors.Is(err, errStale) && !errors.Is(err, errDenied) {
			slog.ErrorContext(parent, "auth: session lookup failed", "err", err)
		}
		ctx, cancel := context.WithCancel(parent)
		cancel()
		return ctx, func() {}
	}
	var ctx context.Context
	var cancel context.CancelFunc
	if s.paired || !a.lifetime.Rolling {
		ctx, cancel = context.WithDeadline(parent, a.lifetime.end(s.created, s.seen, s.expires, s.paired))
	} else {
		ctx, cancel = context.WithCancel(parent)
	}
	a.streams.watch(ctx, &stream{session: s.id, user: s.user.ID, cancel: cancel})
	var live bool
	err = a.db.WithContext(parent).Raw("SELECT EXISTS (SELECT 1 FROM auth_sessions WHERE id = ? AND ?)", s.id, a.alive(time.Now())).Scan(&live).Error
	if err != nil || !live {
		cancel()
		if err != nil && parent.Err() == nil {
			slog.ErrorContext(parent, "auth: session recheck failed", "err", err)
		}
	}
	return ctx, cancel
}

func (w *streams) watch(ctx context.Context, p *stream) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.open == nil {
		w.open = make(map[*stream]struct{})
	}
	w.open[p] = struct{}{}
	context.AfterFunc(ctx, func() {
		w.mu.Lock()
		defer w.mu.Unlock()
		delete(w.open, p)
	})
}

type endings struct {
	ids    []pg.ID
	erased pg.ID
}

func (a *Auth) sessionTx(db *gorm.DB, f func(*gorm.DB, *endings) error) error {
	if _, nested := db.Statement.ConnPool.(gorm.TxCommitter); nested {
		return gorm.ErrInvalidTransaction
	}
	request := db.Statement.Context
	ctx, cancel := context.WithCancel(context.WithoutCancel(request))
	defer cancel()
	stop := context.AfterFunc(request, cancel)
	defer stop()
	var ended endings
	var commit *time.Timer
	err := db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := f(tx, &ended); err != nil {
			return err
		}
		stop()
		if err := request.Err(); err != nil {
			return err
		}
		commit = time.AfterFunc(10*time.Second, cancel)
		return nil
	})
	if commit != nil {
		commit.Stop()
	}
	if err != nil {
		return err
	}
	w := &a.streams
	w.mu.Lock()
	defer w.mu.Unlock()
	for p := range w.open {
		if p.user == ended.erased || slices.Contains(ended.ids, p.session) {
			p.cancel()
		}
	}
	return nil
}

func (e *endings) remove(tx *gorm.DB, where string, args ...any) error {
	var ids []pg.ID
	err := tx.Raw("DELETE FROM auth_sessions WHERE "+where+" RETURNING id", args...).Scan(&ids).Error
	e.ids = append(e.ids, ids...)
	return err
}

func (e *endings) end(tx *gorm.DB, c caller) error {
	if c.token == "" {
		return nil
	}
	return e.remove(tx, "token_hash = ? AND origin = ? AND client_id IS NOT DISTINCT FROM ?", hash(c.token), c.host.origin, c.client())
}

func (a *Auth) end(ctx context.Context, c caller) error {
	return a.sessionTx(a.db.WithContext(ctx), func(tx *gorm.DB, ended *endings) error {
		return ended.end(tx, c)
	})
}

func (a *Auth) loginTx(ctx context.Context, c caller, f func(*gorm.DB, caller) error) error {
	return a.sessionTx(a.db.WithContext(ctx), func(tx *gorm.DB, ended *endings) error {
		c.replaced = ended
		return f(tx, c)
	})
}
