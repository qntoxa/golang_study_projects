package main

import (
	"context"
	"net/http"
	"tictactoe/internal/di"
	"tictactoe/internal/web"
	"go.uber.org/fx"
)

func startServer(lifecycle fx.Lifecycle, handler *web.GameHandler) {
	mux := http.NewServeMux()

	mux.HandleFunc("/game/", handler.HandlePostGame)

	server := &http.Server{
		Addr:	":8080",
		Handler: mux,
	}

	lifecycle.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			go func() {
				if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
					panic(err)
				}
			}()
			return nil
		},
		OnStop: func(ctx context.Context) error {
			return server.Shutdown(ctx)
		},
	})
}

func main() {
	fx.New(
		di.Module,
		fx.Invoke(startServer),
	).Run()
}
