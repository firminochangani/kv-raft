package app

import (
	"encoding/json"
	"fmt"
	"io"
	"maps"

	"github.com/hashicorp/raft"
)

// fsm replicatated log
type fsm store

type command struct {
	Op    string `json:"op,omitempty"`
	Key   string `json:"key,omitempty"`
	Value []byte `json:"value,omitempty"`
}

// Apply implements [raft.FSM].
func (f *fsm) Apply(l *raft.Log) interface{} {
	var c command
	if err := json.Unmarshal(l.Data, &c); err != nil {
		panic(fmt.Sprintf("unable to unmarshall command: %v", err))
	}

	switch c.Op {
	case "set":
		return f.applySet(c.Key, c.Value)
	case "delete":
		return f.applyDelete(c.Key)
	default:
		panic(fmt.Sprintf("unrecognised command '%s'", c.Key))
	}
}

func (f *fsm) applySet(key string, value []byte) interface{} {
	f.mu.Lock()
	defer f.mu.Unlock()

	f.data[key] = value

	return nil
}

func (f *fsm) applyDelete(key string) interface{} {
	f.mu.Lock()
	defer f.mu.Unlock()

	delete(f.data, key)

	return nil
}

// Restore stores the kv store to the previous state
func (f *fsm) Restore(snapshot io.ReadCloser) error {
	f.mu.Lock()
	defer f.mu.Unlock()

	o := make(map[string][]byte)
	if err := json.NewDecoder(snapshot).Decode(&o); err != nil {
		return err
	}

	f.data = o

	return nil
}

// Snapshot returns a snapshot of the key-value store
func (f *fsm) Snapshot() (raft.FSMSnapshot, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	return &fsmSnapshot{
		store: maps.Clone(f.data),
	}, nil
}

// fsmSnapshot implements raft.FSMSnapshot
type fsmSnapshot struct {
	store map[string][]byte
}

// Persist implements [raft.FSMSnapshot].
func (f *fsmSnapshot) Persist(sink raft.SnapshotSink) error {
	b, err := json.Marshal(f.store)
	if err != nil {
		return err
	}

	if _, err := sink.Write(b); err != nil {
		return err
	}

	if err = sink.Close(); err != nil {
		sink.Cancel()
		return err
	}

	return nil
}

// Release implements [raft.FSMSnapshot].
func (f *fsmSnapshot) Release() {}
