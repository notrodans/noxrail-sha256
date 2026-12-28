// Package runtime provides an explicit single-bot process lifecycle.
package runtime

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/mymmrac/telego"
	"github.com/mymmrac/telego/telegohandler"
	"github.com/notrodans/noxrail/telegram/bot/ingress"
	"github.com/notrodans/noxrail/telegram/bot/ingress/polling"
	"github.com/notrodans/noxrail/telegram/bot/ingress/webhook"
)

// Mode selects the ingress used by this process.
type Mode string

const (
	Polling Mode = "polling"
	Webhook Mode = "webhook"
)

// Options configures the selected transport and HTTP lifecycle.
type Options struct {
	Mode            Mode
	Polling         polling.Options
	Webhook         webhook.Options
	Listen, Path    string
	ShutdownTimeout time.Duration
}

// Run binds one ingress to a configured native router. Webhook mode serves HTTP
// behind an HTTPS endpoint configured independently by the application operator.
func Run(ctx context.Context, bot *telego.Bot, root *telegohandler.HandlerGroup, opts Options) error {
	if bot == nil || root == nil {
		return errors.New("bot runtime: bot and router required")
	}
	dispatch := ingress.Native(bot, root)
	switch opts.Mode {
	case Polling:
		err := polling.Run(ctx, bot, dispatch, opts.Polling)
		if errors.Is(err, context.Canceled) && ctx.Err() != nil {
			return nil
		}
		return err
	case Webhook:
		if opts.Listen == "" {
			opts.Listen = "127.0.0.1:8080"
		}
		if opts.Path == "" {
			opts.Path = "/telegram"
		}
		parsed, pathErr := url.ParseRequestURI(opts.Path)
		if pathErr != nil || !strings.HasPrefix(opts.Path, "/") || parsed.Path != opts.Path || parsed.RawQuery != "" {
			return errors.New("bot runtime: invalid webhook path")
		}
		if opts.ShutdownTimeout == 0 {
			opts.ShutdownTimeout = 10 * time.Second
		}
		if opts.ShutdownTimeout < 0 {
			return errors.New("bot runtime: invalid shutdown timeout")
		}
		h, err := webhook.New(dispatch, opts.Webhook)
		if err != nil {
			return err
		}
		handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != opts.Path {
				http.NotFound(w, r)
				return
			}
			h.ServeHTTP(w, r)
		})
		srv := &http.Server{Addr: opts.Listen, Handler: handler, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: 30 * time.Second, IdleTimeout: 60 * time.Second}
		done := make(chan error, 1)
		go func() { done <- srv.ListenAndServe() }()
		select {
		case err := <-done:
			if errors.Is(err, http.ErrServerClosed) {
				return nil
			}
			return err
		case <-ctx.Done():
			stop, cancel := context.WithTimeout(context.Background(), opts.ShutdownTimeout)
			defer cancel()
			err = srv.Shutdown(stop)
			if err != nil {
				_ = srv.Close()
				return err
			}
			err = <-done
			if errors.Is(err, http.ErrServerClosed) {
				return nil
			}
			return err
		}
	default:
		return errors.New("bot runtime: choose polling or webhook")
	}
}
