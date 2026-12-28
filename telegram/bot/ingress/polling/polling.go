// Package polling receives Bot API updates without acknowledging failed work.
package polling

import (
	"cmp"
	"context"
	"errors"
	"math"
	"slices"
	"time"

	"github.com/mymmrac/telego"
	"github.com/notrodans/noxrail/telegram/bot/ingress"
)

// Client is the Bot API polling operation.
type Client interface {
	GetUpdates(context.Context, *telego.GetUpdatesParams) ([]telego.Update, error)
}

// Options configures long polling and bounded retry backoff. Zero values use defaults.
type Options struct {
	TimeoutSeconds int
	Limit          int
	AllowedUpdates []string
	InitialOffset  int
	InitialBackoff time.Duration
	MaxBackoff     time.Duration
	OnError        ingress.OnError
}

// Run processes each batch sequentially. A failure leaves the offset at the
// failed update (or the next position after the last successful update). The
// next getUpdates request confirms only the successful prefix. Run returns when
// the caller's context ends; it does not change setWebhook configuration.
func Run(ctx context.Context, client Client, dispatch ingress.Dispatch, opts Options) error {
	if client == nil || dispatch == nil {
		return errors.New("polling: nil client or dispatcher")
	}
	if opts.TimeoutSeconds == 0 {
		opts.TimeoutSeconds = 30
	}
	if opts.Limit == 0 {
		opts.Limit = 100
	}
	if opts.InitialBackoff == 0 {
		opts.InitialBackoff = time.Second
	}
	if opts.MaxBackoff == 0 {
		opts.MaxBackoff = 30 * time.Second
	}
	if opts.TimeoutSeconds < 1 || int64(opts.TimeoutSeconds) > maxTimeoutSeconds || opts.Limit < 1 || opts.Limit > 100 || opts.InitialOffset < 0 || opts.InitialBackoff <= 0 || opts.MaxBackoff < opts.InitialBackoff {
		return errors.New("polling: invalid options")
	}
	offset := opts.InitialOffset
	params := telego.GetUpdatesParams{Timeout: opts.TimeoutSeconds, Limit: opts.Limit, AllowedUpdates: slices.Clone(opts.AllowedUpdates)}
	backoff := opts.InitialBackoff
	for ctx.Err() == nil {
		var id int
		var err error
		offset, id, err = pollOnce(ctx, client, dispatch, params, offset)
		if err == nil {
			backoff = opts.InitialBackoff
			continue
		}
		if ctx.Err() != nil {
			break
		}
		ingress.Report(ctx, opts.OnError, id, err)
		timer := time.NewTimer(backoff)
		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
		}
		if backoff >= opts.MaxBackoff/2 {
			backoff = opts.MaxBackoff
		} else {
			backoff *= 2
		}
	}
	return ctx.Err()
}

const (
	responseGrace     = 10 * time.Second
	maxTimeoutSeconds = int64((time.Duration(math.MaxInt64) - responseGrace) / time.Second)
)

func pollOnce(ctx context.Context, client Client, dispatch ingress.Dispatch, params telego.GetUpdatesParams, offset int) (next, failedID int, err error) {
	params.Offset = offset
	// The SDK default fasthttp caller honors deadlines, but not in-flight cancellation.
	requestCtx, cancel := context.WithTimeout(ctx, time.Duration(params.Timeout)*time.Second+responseGrace)
	batch, err := client.GetUpdates(requestCtx, &params)
	cancel()
	if err != nil {
		return offset, 0, err
	}
	return DispatchBatch(ctx, dispatch, batch, offset)
}

// DispatchBatch processes a fetched page sequentially for applications that own
// their polling loop (for example, maintenance tasks between pages). The
// returned offset confirms only the successfully processed prefix. A failed
// update and the rest of the page remain unconfirmed. The input slice is not
// modified.
func DispatchBatch(ctx context.Context, dispatch ingress.Dispatch, batch []telego.Update, offset int) (next, failedID int, err error) {
	if dispatch == nil || offset < 0 {
		return offset, 0, errors.New("polling: invalid dispatcher or offset")
	}
	batch = slices.Clone(batch)
	// Process the full successful prefix even if a transport returns the batch out of order.
	slices.SortFunc(batch, func(a, b telego.Update) int { return cmp.Compare(a.UpdateID, b.UpdateID) })
	for _, update := range batch {
		if update.UpdateID <= 0 {
			return offset, 0, errors.New("polling: invalid update ID")
		}
		if update.UpdateID < offset {
			continue
		}
		if err = ctx.Err(); err != nil {
			return offset, update.UpdateID, err
		}
		if err = dispatch(ctx, update); err != nil {
			return offset, update.UpdateID, err
		}
		offset = update.UpdateID + 1
	}
	return offset, 0, nil
}
