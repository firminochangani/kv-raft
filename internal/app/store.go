package app

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"

	"net"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/hashicorp/raft"
	raftbolt "github.com/hashicorp/raft-boltdb/v2"
	"go.etcd.io/bbolt"

	"github.com/firminochangani/raft-lab/internal/common/log"
)

const (
	ratainSnapshotCount = 2
)

type Config struct {
	ServerID    string
	RaftDir     string
	RaftBind    string
	MaxPool     int
	ClusterMode bool
	Timeout     time.Duration
	Logger      *slog.Logger
}

type store struct {
	mu      *sync.RWMutex
	data    map[string][]byte
	timeout time.Duration

	raft *raft.Raft
}

func NewStore(c Config) (*store, error) {
	raftboltStore, err := raftbolt.New(raftbolt.Options{
		Path: filepath.Join(c.RaftDir, "kv.db"),
		BoltOptions: &bbolt.Options{
			Logger: log.NewBBoltLogger(c.Logger),
		},
	})
	if err != nil {
		return nil, fmt.Errorf("store: error creating bolt store at '%s': %w", c.RaftDir, err)
	}

	config := raft.DefaultConfig()
	config.LocalID = raft.ServerID(c.ServerID)
	config.Logger = log.NewRaftLogger(c.Logger)

	snapshots, err := raft.NewFileSnapshotStore(c.RaftDir, ratainSnapshotCount, os.Stderr)
	if err != nil {
		return nil, fmt.Errorf("store: error creating snapshot store: %w", err)
	}

	addr, err := net.ResolveTCPAddr("tcp", c.RaftBind)
	if err != nil {
		return nil, fmt.Errorf("store: error resolving tcp address: %w", err)
	}

	transport, err := raft.NewTCPTransport(c.RaftBind, addr, c.MaxPool, c.Timeout, os.Stderr)
	if err != nil {
		return nil, fmt.Errorf("store: error creating tcp transport: %w", err)
	}

	s := &store{
		timeout: c.Timeout,
		mu:      &sync.RWMutex{},
		data:    make(map[string][]byte),
	}
	r, err := raft.NewRaft(config, (*fsm)(s), raftboltStore, raftboltStore, snapshots, transport)
	if err != nil {
		return nil, fmt.Errorf("store: error creating raft: %w", err)
	}

	s.raft = r

	if c.ClusterMode {
		s.raft.BootstrapCluster(raft.Configuration{
			Servers: []raft.Server{
				{
					ID:      raft.ServerID(c.ServerID),
					Address: transport.LocalAddr(),
				},
			},
		})
	}

	return s, nil
}

func (s *store) Set(ctx context.Context, key string, value []byte) error {
	if s.raft.State() != raft.Leader {
		return fmt.Errorf("not a leader node")
	}

	c, err := json.Marshal(&command{
		Op:    "set",
		Key:   key,
		Value: value,
	})
	if err != nil {
		return err
	}

	return s.raft.Apply(c, s.timeout).Error()
}

func (s *store) Get(ctx context.Context, key string) ([]byte, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	item, exists := s.data[key]
	if !exists {
		return nil, fmt.Errorf("key '%s' not found", key)
	}

	return item, nil
}
