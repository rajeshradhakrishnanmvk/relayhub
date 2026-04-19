package backplane

import (
	"sync"

	"github.com/google/uuid"
	"github.com/relayhub/relayhub/internal/protocol"
)

// LocalBackplane is an in-memory backplane for single-instance deployments.
// Messages published are delivered only to subscribers within the same process.
// This is useful for development and testing.
type LocalBackplane struct {
	instanceID   string
	mu           sync.RWMutex
	subscribers  map[string][]func([]byte)
}

// NewLocalBackplane creates a new in-memory backplane.
func NewLocalBackplane() *LocalBackplane {
	return &LocalBackplane{
		instanceID:  uuid.New().String(),
		subscribers: make(map[string][]func([]byte)),
	}
}

// Publish sends a message to all local subscribers of the channel.
func (b *LocalBackplane) Publish(channel string, frame *protocol.Frame) error {
	// For local backplane, messages are already delivered directly.
	// This is a no-op because local delivery happens in the hub manager.
	return nil
}

// Subscribe registers a handler for a channel.
func (b *LocalBackplane) Subscribe(channel string, handler func([]byte)) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.subscribers[channel] = append(b.subscribers[channel], handler)
	return nil
}

// Unsubscribe removes all handlers for a channel.
func (b *LocalBackplane) Unsubscribe(channel string) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	delete(b.subscribers, channel)
	return nil
}

// InstanceID returns the unique identifier for this instance.
func (b *LocalBackplane) InstanceID() string {
	return b.instanceID
}

// IsReady always returns true for local backplane.
func (b *LocalBackplane) IsReady() bool {
	return true
}

// Close is a no-op for local backplane.
func (b *LocalBackplane) Close() error {
	return nil
}
