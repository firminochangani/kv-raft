package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/firminochangani/raft-lab/internal/app"
	httpport "github.com/firminochangani/raft-lab/internal/ports/http"
	"github.com/urfave/cli/v3"
	"golang.org/x/sync/errgroup"
)

func main() {
	cmd := &cli.Command{
		Name:        "kv",
		Description: "Distributed key-value store backed by Raft",
		Commands: []*cli.Command{
			serverCmd(),
		},
	}

	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	if err := cmd.Run(ctx, os.Args); err != nil {
		panic(err)
	}
}

func serverCmd() *cli.Command {
	return &cli.Command{
		Name:   "server",
		Action: runServer,
		Flags: []cli.Flag{
			&cli.IntFlag{
				Name:  "port",
				Value: 8080,
				Usage: "Server port",
			},
			&cli.IntFlag{
				Name:  "termination-deadline",
				Value: 5,
				Usage: "Deadline in seconds until the server is forcefully shutdown",
			},
			&cli.StringFlag{
				Name:  "node-name",
				Value: "node-1",
				Usage: "The node name",
			},
			&cli.StringFlag{
				Name:  "raft-dir",
				Value: "/tmp/kv",
				Usage: "Raft directory",
			},
			&cli.StringFlag{
				Name:  "raft-bind",
				Value: "localhost:9090",
				Usage: "Raft bind",
			},
			&cli.BoolFlag{
				Name:  "cluster-mode",
				Value: false,
				Usage: "Cluster mode",
			},
			&cli.StringFlag{
				Name:  "log-level",
				Value: "INFO",
				Usage: "Cluster mode",
			},
		},
	}
}

func runServer(ctx context.Context, c *cli.Command) error {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))

	store, err := app.NewStore(app.Config{
		ServerID:    c.String("node-name"),
		RaftDir:     c.String("raft-dir"),
		RaftBind:    c.String("raft-bind"),
		MaxPool:     3,
		ClusterMode: c.Bool("cluster-mode"),
		Timeout:     time.Second * 15,
		Logger:      logger,
	})
	if err != nil {
		return err
	}

	httpServer := httpport.New(httpport.Config{
		Port:    c.Int("port"),
		Context: ctx,
		Store:   store,
	})

	g, ctx := errgroup.WithContext(ctx)
	g.Go(func() error {
		logger.Info("kv: the server is running")
		return httpServer.Run()
	})

	g.Go(func() error {
		<-ctx.Done()

		tctx, cancel := context.WithTimeout(ctx, time.Duration(c.Int("termiantion-deadline"))*time.Second)
		defer cancel()

		err := httpServer.Stop(tctx)
		if err != nil {
			return err
		}

		logger.Info("kv: server shutdown gracefully")

		return nil
	})

	return g.Wait()
}
