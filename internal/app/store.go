package app

import (
	"context"
	"fmt"
	"net"
	"os"
	"sync"
	"time"

	"github.com/hashicorp/raft"
	raftbolt "github.com/hashicorp/raft-boltdb/v2"
)

const (
	ratainSnapshotCount = 2
)

type Config struct {
	ServerID    string
	RaftDir     string
	RaftBind    string
	Timeout     time.Duration
	MaxPool     int
	ClusterMode bool
}

type store struct {
	mu   *sync.RWMutex
	data map[string][]byte

	raft *raft.Raft
}

func New(c Config) (*store, error) {
	raftboltStore, err := raftbolt.New(raftbolt.Options{})
	if err != nil {
		return nil, fmt.Errorf("store: error creating bolt store: %w", err)
	}

	config := raft.DefaultConfig()
	config.LocalID = raft.ServerID(c.ServerID)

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
		mu:   &sync.RWMutex{},
		data: make(map[string][]byte),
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
	s.mu.Lock()
	defer s.mu.Unlock()

	s.data[key] = value

	return nil
}
