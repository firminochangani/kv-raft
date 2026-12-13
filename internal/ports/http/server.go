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
	Join(ctx context.Context, nodeID string, addr string) error
}

type Config struct {
	Addr    string
	Context context.Context
	Store   Store
}

func New(c Config) *server {
	router := echo.New()
	h := handler{
		store: c.Store,
	}

	router.Use(middleware.RequestLogger())
	router.Use(middleware.Recover())
	router.GET("/items", h.getItems)
	router.POST("/join", h.join)

	return &server{
		httpServer: &http.Server{
			Addr:    c.Addr,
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

type handler struct {
	store Store
}

func (h *handler) getItems(c *echo.Context) error {
	return c.NoContent(http.StatusOK)
}

type JoinRequest struct {
	NodeID   string `json:"node_id"`
	Addr     string `json:"addr"`
	RaftAddr string `json:"raft-addr"`
}

func (h *handler) join(c *echo.Context) error {
	var body JoinRequest
	if err := c.Bind(&body); err != nil {
		return err
	}

	err := h.store.Join(c.Request().Context(), body.NodeID, body.Addr)
	if err != nil {
		return err
	}

	return c.NoContent(http.StatusOK)
}
