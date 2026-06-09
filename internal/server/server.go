package server

import (
	"go-rest-starter/internal/config"
	"go-rest-starter/internal/controllers"
	"go-rest-starter/internal/middleware"
	"go-rest-starter/internal/routes"
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/fx"
	"go.uber.org/zap"
)

type Server struct {
	http *http.Server
	log  *zap.Logger
}

type Params struct {
	fx.In

	Cfg            *config.Config
	Log            *zap.Logger
	UserController *controllers.UserController
}

func New(p Params) *Server {
	if p.Cfg.AppEnv == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.New()
	router.Use(middleware.RequestLogger(p.Log))
	router.Use(middleware.Recovery(p.Log))

	routes.Register(router, routes.Params{
		UserController: p.UserController,
	})

	return &Server{
		http: &http.Server{
			Addr:    ":" + p.Cfg.AppPort,
			Handler: router,
		},
		log: p.Log,
	}
}

func (s *Server) Start() error {
	s.log.Info("server starting", zap.String("addr", s.http.Addr))
	return s.http.ListenAndServe()
}

func (s *Server) Shutdown(ctx context.Context) error {
	return s.http.Shutdown(ctx)
}
