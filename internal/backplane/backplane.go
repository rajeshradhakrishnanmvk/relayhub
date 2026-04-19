// Package backplane defines the interface and implementations for cross-instance
// message distribution in RelayHub.
package backplane

import (
	"fmt"

	"github.com/relayhub/relayhub/internal/protocol"
)

// Backplane defines the interface for cross-instance message distribution.
// Implementations must be safe for concurrent use.
type Backplane interface {
	// Publish sends a message to a named channel for all subscribed instances.
	Publish(channel string, frame *protocol.Frame) error

	// Subscribe registers a handler for messages arriving on a channel.
	// The handler receives the raw JSON bytes of the Envelope.
	Subscribe(channel string, handler func([]byte)) error

	// Unsubscribe removes a subscription for a channel.
	Unsubscribe(channel string) error

	// InstanceID returns the unique identifier for this server instance.
	InstanceID() string

	// IsReady returns true if the backplane is connected and operational.
	IsReady() bool

	// Close gracefully shuts down the backplane connection.
	Close() error
}

// Envelope is the wrapper used for messages on the backplane.
// It includes the origin instance ID for deduplication.
type Envelope struct {
	// Origin is the instance ID of the server that published this message.
	Origin string `json:"origin"`

	// Frame is the protocol frame being distributed.
	Frame *protocol.Frame `json:"frame"`
}

// Channel naming helpers.

// BroadcastChannel returns the backplane channel name for hub-wide broadcasts.
func BroadcastChannel(hub string) string {
	return fmt.Sprintf("relayhub:%s:broadcast", hub)
}

// GroupChannel returns the backplane channel name for group messages.
func GroupChannel(hub, group string) string {
	return fmt.Sprintf("relayhub:%s:group:%s", hub, group)
}

// DirectChannel returns the backplane channel name for direct messages to a connection.
func DirectChannel(hub, connectionID string) string {
	return fmt.Sprintf("relayhub:%s:conn:%s", hub, connectionID)
}
