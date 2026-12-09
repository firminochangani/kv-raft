package app

import (
	"io"

	"github.com/hashicorp/raft"
)

type fsm store

// Apply implements [raft.FSM].
func (f *fsm) Apply(*raft.Log) interface{} {
	panic("unimplemented")
}

// Restore implements [raft.FSM].
func (f *fsm) Restore(snapshot io.ReadCloser) error {
	panic("unimplemented")
}

// Snapshot implements [raft.FSM].
func (f *fsm) Snapshot() (raft.FSMSnapshot, error) {
	panic("unimplemented")
}
