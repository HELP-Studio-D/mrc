package main

import (
	"context"
	"errors"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/HELP-Studio-D/mrc"
)

func main() {
	server, err := mrc.NewWithOptions(
		mrc.WithBindIP("127.0.0.1"),
		mrc.WithPort(8080),
		mrc.WithSystemNotifications(true),
	)
	if err != nil {
		log.Fatal(err)
	}
	defer server.Close()

	server.Use(
		server.Middleware.Logger(),
		server.Middleware.Recovery(),
	)

	server.Handle("hello", func(c *mrc.Context) {
		c.String(mrc.StatusOK, "World!")
	})

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := server.Run(ctx); err != nil && !errors.Is(err, context.Canceled) {
		log.Fatal(err)
	}
}
