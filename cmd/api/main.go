package main

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/rajanrajac11/go-backend/database"
	"github.com/rajanrajac11/go-backend/handler"
	"github.com/rajanrajac11/go-backend/packages/pkg"
	"github.com/rajanrajac11/go-backend/repository"
	"github.com/rajanrajac11/go-backend/route"
	"github.com/rajanrajac11/go-backend/service"
	"go.uber.org/fx"
)

func main() {

	app := fx.New(

		fx.Provide(
			database.NewDatabase,
			route.NewRouter,
		),

		pkg.Module,

		handler.Module,
		service.Module,
		repository.Module,

		fx.Invoke(StartServer),
	)

	app.Run()
}

func StartServer(
	lifecycle fx.Lifecycle,
	router *route.Router,
) {

	server := &http.Server{
		Addr:    ":8080",
		Handler: router.Engine,
	}

	lifecycle.Append(fx.Hook{

		OnStart: func(ctx context.Context) error {

			go func() {

				log.Println("Server running on :8080")

				if err := server.ListenAndServe(); err != nil &&
					err != http.ErrServerClosed {

					log.Fatal(err)
				}
			}()

			return nil
		},

		OnStop: func(ctx context.Context) error {

			ctx, cancel := context.WithTimeout(
				ctx,
				5*time.Second,
			)

			defer cancel()

			return server.Shutdown(ctx)
		},
	})
}
