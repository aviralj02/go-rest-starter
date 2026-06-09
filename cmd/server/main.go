package main

import (
	"go-rest-starter/internal/config"
	"go-rest-starter/internal/controllers"
	"go-rest-starter/internal/database"
	"go-rest-starter/internal/repositories"
	"go-rest-starter/internal/server"
	"go-rest-starter/internal/services"
	"go-rest-starter/pkg/logger"
	"context"

	"go.uber.org/fx"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

func main() {
	app := fx.New(
		fx.Provide(
			config.New,
			logger.New,
			database.New,

			// Repositories
			repositories.NewUserRepository,

			// Services
			services.NewUserService,

			// Controllers
			controllers.NewUserController,

			// Server
			server.New,
		),
		fx.Invoke(runMigrations, startServer),
	)

	app.Run()
}

func runMigrations(db *gorm.DB, log *zap.Logger) error {
	log.Info("running database migrations")
	return database.AutoMigrate(db)
}

func startServer(lc fx.Lifecycle, srv *server.Server, log *zap.Logger) {
	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			go func() {
				if err := srv.Start(); err != nil {
					log.Error("server error", zap.Error(err))
				}
			}()
			return nil
		},
		OnStop: func(ctx context.Context) error {
			log.Info("shutting down server")
			return srv.Shutdown(ctx)
		},
	})
}
