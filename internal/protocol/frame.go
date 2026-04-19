// Package protocol defines the wire protocol types for RelayHub.
package protocol

import "encoding/json"

// Event type constants for the RelayHub protocol.
const (
	// Client → Server events
	TypeHubJoin      = "hub.join"
	TypeHubLeave     = "hub.leave"
	TypeGroupJoin    = "group.join"
	TypeGroupLeave   = "group.leave"
	TypeGroupSend    = "group.send"
	TypeBroadcastSend = "broadcast.send"
	TypeDirectSend   = "direct.send"
	TypePing         = "ping"

	// Server → Client events
	TypeSystemWelcome  = "system.welcome"
	TypeSystemError    = "system.error"
	TypeGroupMessage   = "group.message"
	TypeBroadcastMsg   = "broadcast.message"
	TypeDirectMessage  = "direct.message"
	TypeGroupJoined    = "group.joined"
	TypeGroupLeft      = "group.left"
	TypeAck            = "ack"
	TypePong           = "pong"
)

// Error code constants.
const (
	ErrAuthFailed        = "AUTH_FAILED"
	ErrAuthExpired       = "AUTH_EXPIRED"
	ErrHubNotFound       = "HUB_NOT_FOUND"
	ErrGroupNotFound     = "GROUP_NOT_FOUND"
	ErrConnNotFound      = "CONNECTION_NOT_FOUND"
	ErrInvalidFrame      = "INVALID_FRAME"
	ErrMessageTooLarge   = "MESSAGE_TOO_LARGE"
	ErrRateLimited       = "RATE_LIMITED"
	ErrInternalError     = "INTERNAL_ERROR"
)

// Frame is the universal message envelope for the RelayHub protocol.
// All messages between client and server use this structure.
type Frame struct {
	// ID is a unique message identifier, used for acknowledgement correlation.
	ID string `json:"id,omitempty"`

	// Type is the event type (e.g., "group.send", "broadcast.message").
	Type string `json:"type"`

	// Hub is the target hub name. Defaults to "default" if empty.
	Hub string `json:"hub,omitempty"`

	// Group is the target group name (for group operations).
	Group string `json:"group,omitempty"`

	// To is the target connection ID (for direct messages).
	To string `json:"to,omitempty"`

	// From is the sender's connection ID (server-injected, never trust from client).
	From string `json:"from,omitempty"`

	// ConnectionID is used in system events (e.g., welcome, group.joined).
	ConnectionID string `json:"connectionId,omitempty"`

	// Data is the application-level payload.
	Data json.RawMessage `json:"data,omitempty"`

	// Ack indicates whether the client requests an acknowledgement.
	Ack bool `json:"ack,omitempty"`

	// Ts is the server timestamp in milliseconds since epoch.
	Ts int64 `json:"ts,omitempty"`

	// Status is the acknowledgement status: "ok" or "error".
	Status string `json:"status,omitempty"`

	// Error is the error description (for ack and system.error).
	Error string `json:"error,omitempty"`

	// Code is the error code (for system.error).
	Code string `json:"code,omitempty"`

	// ServerTime is used in system.welcome.
	ServerTime int64 `json:"serverTime,omitempty"`
}

// NewAck creates an acknowledgement frame for a given message ID.
func NewAck(id string, status string, errMsg string) *Frame {
	return &Frame{
		ID:     id,
		Type:   TypeAck,
		Status: status,
		Error:  errMsg,
	}
}

// NewWelcome creates a system.welcome frame.
func NewWelcome(connectionID string, serverTime int64) *Frame {
	return &Frame{
		Type:         TypeSystemWelcome,
		ConnectionID: connectionID,
		ServerTime:   serverTime,
	}
}

// NewError creates a system.error frame.
func NewError(code string, message string) *Frame {
	return &Frame{
		Type:  TypeSystemError,
		Code:  code,
		Error: message,
	}
}

// Validate checks that a frame has the minimum required fields.
func (f *Frame) Validate() error {
	if f.Type == "" {
		return &ValidationError{Field: "type", Message: "type is required"}
	}
	return nil
}

// HubOrDefault returns the hub name, defaulting to "default" if empty.
func (f *Frame) HubOrDefault() string {
	if f.Hub == "" {
		return "default"
	}
	return f.Hub
}

// ValidationError represents a protocol frame validation error.
type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	return "validation error: " + e.Field + ": " + e.Message
}
