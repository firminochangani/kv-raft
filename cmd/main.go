package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"path"
	"syscall"
	"time"

	"net/http"

	"github.com/urfave/cli/v3"
	"golang.org/x/sync/errgroup"

	"github.com/firminochangani/kv-raft/internal/app"
	httpport "github.com/firminochangani/kv-raft/internal/ports/http"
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
				Name:  "termination-deadline",
				Value: 5,
				Usage: "Deadline in seconds until the server is forcefully shutdown",
			},
			&cli.StringFlag{
				Name:  "id",
				Value: "",
				Usage: "The node name",
			},
			&cli.StringFlag{
				Name:  "directory",
				Value: "",
				Usage: "Raft directory",
			},
			&cli.StringFlag{
				Name:  "raddr",
				Value: "",
				Usage: "Raft address",
			},
			&cli.StringFlag{
				Name:  "api-addr",
				Value: "",
				Usage: "HTTP API address",
			},
			&cli.StringFlag{
				Name:  "join-addr",
				Value: "",
				Usage: "Cluster leader address",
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

	dir := path.Join(c.String("directory"), c.String("id"))
	config := app.Config{
		NodeID:      c.String("id"),
		RaftDir:     dir,
		RaftBind:    c.String("raddr"),
		ClusterMode: c.String("join-addr") != "",
		MaxPool:     3,
		Timeout:     time.Second * 15,
		Logger:      logger,
	}

	err := os.Mkdir(dir, os.ModeDir)
	if err != nil && !errors.Is(err, os.ErrExist) {
		return err
	}

	store, err := app.NewStore(config)
	if err != nil {
		return err
	}

	httpServer := httpport.New(httpport.Config{
		Addr:    c.String("api-addr"),
		Context: ctx,
		Store:   store,
	})

	g, ctx := errgroup.WithContext(ctx)
	g.Go(func() error {
		logger.Info("kv: the server is running", "api-addr", c.String("api-addr"))
		return httpServer.Run()
	})

	go func() {
		if !config.ClusterMode {
			return
		}

		time.Sleep(1 * time.Second)
		err := join(c.String("join-addr"), config.RaftBind, config.NodeID)
		if err != nil {
			panic(err)
		}

		logger.Info("joined cluster successfully")
	}()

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

func join(joinAddr string, raftAddr string, nodeID string) error {
	body, err := json.Marshal(httpport.JoinRequest{
		NodeID: nodeID,
		Addr:   raftAddr,
	})
	if err != nil {
		return err
	}

	resp, err := http.Post(fmt.Sprintf("http://%s/join", joinAddr), "application/json", bytes.NewReader(body))
	if err != nil {
		return err
	}

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("join: expected status code '200' instead got '%d'", resp.StatusCode)
	}

	return nil
}
