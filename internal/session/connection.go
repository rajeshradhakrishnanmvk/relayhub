// Package session manages WebSocket connections and group membership.
package session

import (
	"context"
	"encoding/json"
	"log/slog"
	"sync"
	"time"

	"github.com/coder/websocket"
	"github.com/google/uuid"
	"github.com/relayhub/relayhub/internal/protocol"
)

// Connection represents a single WebSocket client connection.
type Connection struct {
	// ID is the unique connection identifier.
	ID string

	// Identity holds authenticated user information (from JWT claims or API key).
	Identity *Identity

	// ws is the underlying WebSocket connection.
	ws *websocket.Conn

	// send is a buffered channel for outgoing messages.
	send chan *protocol.Frame

	// done signals that the connection is closed.
	done chan struct{}

	// closeOnce ensures the connection is closed only once.
	closeOnce sync.Once

	// connectedAt records when the connection was established.
	ConnectedAt time.Time

	// metadata holds arbitrary key-value pairs for the connection.
	Metadata map[string]string

	// mu protects metadata.
	mu sync.RWMutex
}

// Identity represents the authenticated identity of a connection.
type Identity struct {
	Subject string            `json:"sub"`
	Name    string            `json:"name,omitempty"`
	Claims  map[string]string `json:"claims,omitempty"`
}

// NewConnection creates a new Connection wrapping a WebSocket connection.
func NewConnection(ws *websocket.Conn, identity *Identity) *Connection {
	return &Connection{
		ID:          uuid.New().String(),
		Identity:    identity,
		ws:          ws,
		send:        make(chan *protocol.Frame, 256),
		done:        make(chan struct{}),
		ConnectedAt: time.Now(),
		Metadata:    make(map[string]string),
	}
}

// Send enqueues a frame to be sent to the client.
// Returns false if the connection is closed or the send buffer is full.
func (c *Connection) Send(frame *protocol.Frame) bool {
	select {
	case c.send <- frame:
		return true
	case <-c.done:
		return false
	default:
		// Send buffer full — drop message and log
		slog.Warn("send buffer full, dropping message",
			"connectionId", c.ID,
			"frameType", frame.Type,
		)
		return false
	}
}

// WritePump reads from the send channel and writes frames to the WebSocket.
// This runs in its own goroutine.
func (c *Connection) WritePump(ctx context.Context) {
	defer c.Close("write pump exited")

	for {
		select {
		case frame, ok := <-c.send:
			if !ok {
				return
			}
			data, err := json.Marshal(frame)
			if err != nil {
				slog.Error("failed to marshal frame", "error", err, "connectionId", c.ID)
				continue
			}
			if err := c.ws.Write(ctx, websocket.MessageText, data); err != nil {
				slog.Debug("write error", "error", err, "connectionId", c.ID)
				return
			}
		case <-c.done:
			return
		case <-ctx.Done():
			return
		}
	}
}

// ReadPump reads frames from the WebSocket and invokes the handler.
// This runs in its own goroutine.
func (c *Connection) ReadPump(ctx context.Context, maxMsgSize int64, handler func(*Connection, *protocol.Frame)) {
	defer c.Close("read pump exited")

	c.ws.SetReadLimit(maxMsgSize)

	for {
		_, data, err := c.ws.Read(ctx)
		if err != nil {
			// Normal closure or context cancellation is not an error
			if websocket.CloseStatus(err) == websocket.StatusNormalClosure ||
				websocket.CloseStatus(err) == websocket.StatusGoingAway {
				slog.Debug("connection closed normally", "connectionId", c.ID)
			} else {
				slog.Debug("read error", "error", err, "connectionId", c.ID)
			}
			return
		}

		var frame protocol.Frame
		if err := json.Unmarshal(data, &frame); err != nil {
			c.Send(protocol.NewError(protocol.ErrInvalidFrame, "malformed JSON"))
			continue
		}

		if err := frame.Validate(); err != nil {
			c.Send(protocol.NewError(protocol.ErrInvalidFrame, err.Error()))
			continue
		}

		handler(c, &frame)
	}
}

// Close gracefully closes the connection.
func (c *Connection) Close(reason string) {
	c.closeOnce.Do(func() {
		slog.Debug("closing connection", "connectionId", c.ID, "reason", reason)
		close(c.done)
		c.ws.Close(websocket.StatusNormalClosure, reason)
	})
}

// Done returns a channel that is closed when the connection is closed.
func (c *Connection) Done() <-chan struct{} {
	return c.done
}

// SetMetadata sets a metadata key-value pair on the connection.
func (c *Connection) SetMetadata(key, value string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.Metadata[key] = value
}

// GetMetadata retrieves a metadata value by key.
func (c *Connection) GetMetadata(key string) (string, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	v, ok := c.Metadata[key]
	return v, ok
}
