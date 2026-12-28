package main

import (
	"context"
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/mymmrac/telego"
	"github.com/mymmrac/telego/telegohandler"
	"github.com/notrodans/noxrail/telegram/bot/ingress/webhook"
	"github.com/notrodans/noxrail/telegram/bot/middleware"
	botruntime "github.com/notrodans/noxrail/telegram/bot/runtime"
)

func main() {
	mode := flag.String("mode", "polling", "polling or webhook")
	listen := flag.String("listen", "127.0.0.1:8080", "webhook HTTP address")
	path := flag.String("path", "/telegram", "webhook path")
	flag.Parse()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	bot, err := telego.NewBot(os.Getenv("TELEGRAM_TOKEN"), telego.WithHTTPClient(&http.Client{Timeout: 45 * time.Second}), telego.WithDiscardLogger())
	if err != nil {
		log.Fatal(err)
	}
	root := &telegohandler.HandlerGroup{}
	root.Use(middleware.Recover)
	root.HandleMessage(func(c *telegohandler.Context, m telego.Message) error {
		_, err := bot.SendMessage(c, &telego.SendMessageParams{ChatID: telego.ChatID{ID: m.Chat.ID}, Text: "Echo: " + m.Text})
		return err
	}, telegohandler.AnyMessageWithText())
	if err = botruntime.Run(ctx, bot, root, botruntime.Options{Mode: botruntime.Mode(*mode), Listen: *listen, Path: *path, Webhook: webhook.Options{Secret: os.Getenv("TELEGRAM_WEBHOOK_SECRET")}}); err != nil {
		log.Fatal(err)
	}
}
