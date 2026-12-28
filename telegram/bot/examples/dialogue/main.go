// The example models a small presentation-only draft, not a commerce operation.
package main

import (
	"context"
	"errors"
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unicode/utf8"

	"github.com/mymmrac/telego"
	"github.com/mymmrac/telego/telegohandler"
	"github.com/notrodans/noxrail/telegram/bot/callback"
	"github.com/notrodans/noxrail/telegram/bot/dialogue"
	"github.com/notrodans/noxrail/telegram/bot/dialogue/memory"
	"github.com/notrodans/noxrail/telegram/bot/ingress/webhook"
	"github.com/notrodans/noxrail/telegram/bot/middleware"
	botruntime "github.com/notrodans/noxrail/telegram/bot/runtime"
	"github.com/notrodans/noxrail/telegram/bot/ui"
)

type step string

const (
	awaitName    step = "name"
	awaitConfirm step = "confirm"
)

type draft struct{ Name string }
type action struct {
	Kind     string
	Revision dialogue.Revision
}

func encode(a action) (string, error) {
	if a.Kind == "begin" {
		return "begin", nil
	}
	if (a.Kind != "yes" && a.Kind != "no") || a.Revision.Session == "" || a.Revision.Version == 0 {
		return "", errors.New("invalid draft action")
	}
	return a.Kind + ":" + a.Revision.Session + ":" + strconv.FormatUint(a.Revision.Version, 36), nil
}
func decode(raw string) (action, error) {
	if raw == "begin" {
		return action{Kind: "begin"}, nil
	}
	p := strings.Split(raw, ":")
	if len(p) != 3 || (p[0] != "yes" && p[0] != "no") || len(p[1]) != 32 {
		return action{}, errors.New("invalid draft action")
	}
	v, err := strconv.ParseUint(p[2], 36, 64)
	if err != nil || v == 0 {
		return action{}, errors.New("invalid revision")
	}
	return action{Kind: p[0], Revision: dialogue.Revision{Session: p[1], Version: v}}, nil
}

func main() {
	mode := flag.String("mode", "polling", "polling or webhook")
	listen := flag.String("listen", "127.0.0.1:8080", "webhook HTTP address")
	path := flag.String("path", "/telegram", "webhook path")
	flag.Parse()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx, botruntime.Options{Mode: botruntime.Mode(*mode), Listen: *listen, Path: *path, Webhook: webhook.Options{Secret: os.Getenv("TELEGRAM_WEBHOOK_SECRET")}}); err != nil {
		log.Fatal(err)
	}
}

func run(ctx context.Context, opts botruntime.Options) error {
	bot, err := telego.NewBot(os.Getenv("TELEGRAM_TOKEN"), telego.WithHTTPClient(&http.Client{Timeout: 45 * time.Second}), telego.WithDiscardLogger())
	if err != nil {
		return err
	}
	me, err := bot.GetMe(ctx)
	if err != nil {
		return err
	}
	engine, err := dialogue.New[step, draft](memory.New(), 10*time.Minute)
	if err != nil {
		return err
	}
	flow, err := dialogue.NewFlow(engine)
	if err != nil {
		return err
	}
	codec, err := callback.New("draft", encode, decode)
	if err != nil {
		return err
	}
	key := func(chat, user int64, topic int) dialogue.Key {
		return dialogue.Key{BotID: me.ID, ChatID: chat, UserID: user, TopicID: topic, Flow: "draft"}
	}
	send := func(c context.Context, chat int64, topic int, text string, markup telego.ReplyMarkup) error {
		_, err := bot.SendMessage(c, &telego.SendMessageParams{ChatID: telego.ChatID{ID: chat}, MessageThreadID: topic, Text: text, ReplyMarkup: markup})
		return err
	}
	answer := func(c context.Context, id, text string) error {
		return bot.AnswerCallbackQuery(c, &telego.AnswerCallbackQueryParams{CallbackQueryID: id, Text: text})
	}
	root := &telegohandler.HandlerGroup{}
	root.Use(middleware.Recover)
	root.HandleMessage(func(c *telegohandler.Context, m telego.Message) error {
		b, err := codec.Button("Begin", action{Kind: "begin"})
		if err != nil {
			return err
		}
		return send(c, m.Chat.ID, m.MessageThreadID, "Start a short draft", &telego.InlineKeyboardMarkup{InlineKeyboard: [][]telego.InlineKeyboardButton{{b}}})
	}, telegohandler.CommandEqual("start"))
	if err = flow.On(awaitName, func(c *telegohandler.Context, u telego.Update, s dialogue.Session[step, draft]) error {
		m := u.Message
		if m == nil || m.From == nil {
			return nil
		}
		name := strings.TrimSpace(m.Text)
		if name == "" || utf8.RuneCountInString(name) > 128 {
			return send(c, m.Chat.ID, m.MessageThreadID, "Enter a name between 1 and 128 characters.", nil)
		}
		next, applied, err := engine.Transition(c, key(m.Chat.ID, m.From.ID, m.MessageThreadID), s.Revision, awaitConfirm, draft{Name: name})
		if err != nil {
			return err
		}
		if !applied {
			return send(c, m.Chat.ID, m.MessageThreadID, "Dialogue changed; please use the current buttons.", nil)
		}
		markup, err := ui.Confirmation(ui.Choice[action]{Text: "Confirm", Value: action{Kind: "yes", Revision: next.Revision}}, ui.Choice[action]{Text: "Cancel", Value: action{Kind: "no", Revision: next.Revision}}, codec)
		if err != nil {
			return err
		}
		return send(c, m.Chat.ID, m.MessageThreadID, "Confirm name: "+next.Data.Name, &markup)
	}); err != nil {
		return err
	}
	if err = flow.On(awaitConfirm, func(c *telegohandler.Context, u telego.Update, s dialogue.Session[step, draft]) error {
		if u.Message == nil {
			return nil
		}
		// A repeated text after a partially successful handler can render the same
		// confirmation again, using the current revision rather than mutating it.
		markup, err := ui.Confirmation(ui.Choice[action]{Text: "Confirm", Value: action{Kind: "yes", Revision: s.Revision}}, ui.Choice[action]{Text: "Cancel", Value: action{Kind: "no", Revision: s.Revision}}, codec)
		if err != nil {
			return err
		}
		return send(c, u.Message.Chat.ID, u.Message.MessageThreadID, "Confirm name: "+s.Data.Name, &markup)
	}); err != nil {
		return err
	}
	root.Handle(func(c *telegohandler.Context, u telego.Update) error {
		m := u.Message
		if m == nil || m.From == nil {
			return nil
		}
		handled, err := flow.Handle(c, u, key(m.Chat.ID, m.From.ID, m.MessageThreadID))
		if err != nil || handled {
			return err
		}
		return send(c, m.Chat.ID, m.MessageThreadID, "Use /start to begin.", nil)
	}, telegohandler.AnyMessageWithText())
	root.HandleCallbackQuery(codec.Handler(func(c *telegohandler.Context, q telego.CallbackQuery, a action) error {
		if q.Message == nil || q.Message.Message() == nil {
			return answer(c, q.ID, "This button is no longer available.")
		}
		m := q.Message.Message()
		k := key(m.Chat.ID, q.From.ID, m.MessageThreadID)
		if a.Kind == "begin" {
			_, created, err := engine.Start(c, k, awaitName, draft{})
			if err != nil {
				return err
			}
			if err = answer(c, q.ID, ""); err != nil {
				return err
			}
			if !created {
				session, ok, err := engine.Load(c, k)
				if err != nil {
					return err
				}
				if ok && session.Step == awaitName {
					return send(c, m.Chat.ID, m.MessageThreadID, "What is your name?", nil)
				}
				return send(c, m.Chat.ID, m.MessageThreadID, "A draft is already active. Use its current buttons.", nil)
			}
			return send(c, m.Chat.ID, m.MessageThreadID, "What is your name?", nil)
		}
		session, ok, err := engine.Load(c, k)
		if err != nil {
			return err
		}
		if !ok || session.Revision != a.Revision || session.Step != awaitConfirm {
			return answer(c, q.ID, "This button is no longer available.")
		}
		applied, err := engine.Finish(c, k, a.Revision)
		if err != nil {
			return err
		}
		if !applied {
			return answer(c, q.ID, "This button is no longer available.")
		}
		if a.Kind == "yes" {
			return answer(c, q.ID, "Draft confirmed.")
		}
		return answer(c, q.ID, "Draft canceled.")
	}, func(c *telegohandler.Context, q telego.CallbackQuery, _ error) error {
		return answer(c, q.ID, "This button is not valid.")
	}), codec.Predicate())
	return botruntime.Run(ctx, bot, root, opts)
}
