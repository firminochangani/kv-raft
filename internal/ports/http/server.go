package http

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"

	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
)

type server struct {
	httpServer *http.Server
}

type Store interface {
	Get(ctx context.Context, key string) ([]byte, error)
	Set(ctx context.Context, key string, value []byte) error
}

type Config struct {
	Port    int
	Context context.Context
	Store   Store
}

func New(c Config) *server {
	router := echo.New()
	h := handler{}

	router.Use(middleware.RequestLogger())
	router.Use(middleware.Recover())
	router.GET("/items", h.getItems)

	return &server{
		httpServer: &http.Server{
			Addr:    fmt.Sprintf(":%d", c.Port),
			Handler: router,
			BaseContext: func(net.Listener) context.Context {
				return c.Context
			},
		},
	}
}

func (s *server) Run() error {
	err := s.httpServer.ListenAndServe()
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("http-server: error ocurred while running the server: %w", err)
	}

	return nil
}

func (s *server) Stop(ctx context.Context) error {
	err := s.httpServer.Shutdown(ctx)
	if err != nil {
		return fmt.Errorf("http-server: error shutting down http server: %w", err)
	}

	return nil
}

type handler struct{}

func (h *handler) getItems(c *echo.Context) error {
	return c.NoContent(http.StatusOK)
}
