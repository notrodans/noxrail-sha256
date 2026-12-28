// Package ingress connects a native Telego handler group to an update source.
package ingress

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/mymmrac/telego"
	"github.com/mymmrac/telego/telegohandler"
)

// Dispatch handles exactly one update synchronously and returns its outcome.
type Dispatch func(context.Context, telego.Update) error

// Native retains Telego's routing and middleware semantics. Register every route
// before processing updates.
func Native(bot *telego.Bot, root *telegohandler.HandlerGroup) Dispatch {
	return func(ctx context.Context, update telego.Update) error {
		return root.HandleUpdate(ctx, bot, update)
	}
}

// OnError observes an unsuccessful operation. ID is zero for a transport error.
// The error may contain sensitive details; sanitize it before logging.
type OnError func(ctx context.Context, id int, err error)

// Report invokes an application-provided observer or logs metadata only.
func Report(ctx context.Context, observer OnError, id int, err error) {
	if observer != nil {
		observer(ctx, id, err)
		return
	}
	slog.ErrorContext(ctx, "telegram update failed", "update_id", id, "error_type", fmt.Sprintf("%T", err))
}
