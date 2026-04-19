// Package hub implements the hub routing and event dispatch logic.
package hub

import (
	"encoding/json"
	"log/slog"
	"time"

	"github.com/relayhub/relayhub/internal/backplane"
	"github.com/relayhub/relayhub/internal/observability"
	"github.com/relayhub/relayhub/internal/protocol"
	"github.com/relayhub/relayhub/internal/session"
)

// Manager orchestrates message routing across hubs, groups, and connections.
// It is the central dispatch point for all incoming client events.
type Manager struct {
	connRegistry  *session.ConnectionRegistry
	groupRegistry *session.GroupRegistry
	backplane     backplane.Backplane
	metrics       *observability.Metrics

	// hooks holds lifecycle callbacks.
	hooks Hooks
}

// Hooks defines connection lifecycle callbacks.
type Hooks struct {
	OnConnect    func(conn *session.Connection)
	OnDisconnect func(conn *session.Connection)
	OnError      func(conn *session.Connection, err error)
}

// NewManager creates a new hub Manager.
func NewManager(
	connRegistry *session.ConnectionRegistry,
	groupRegistry *session.GroupRegistry,
	bp backplane.Backplane,
	metrics *observability.Metrics,
) *Manager {
	return &Manager{
		connRegistry:  connRegistry,
		groupRegistry: groupRegistry,
		backplane:     bp,
		metrics:       metrics,
	}
}

// SetHooks configures lifecycle hooks.
func (m *Manager) SetHooks(hooks Hooks) {
	m.hooks = hooks
}

// HandleConnect is called when a new connection is established.
func (m *Manager) HandleConnect(conn *session.Connection) {
	m.connRegistry.Add(conn)
	m.metrics.ConnectionsActive.Inc()
	m.metrics.ConnectionsTotal.Inc()

	// Send welcome message
	welcome := protocol.NewWelcome(conn.ID, time.Now().UnixMilli())
	conn.Send(welcome)

	if m.hooks.OnConnect != nil {
		m.hooks.OnConnect(conn)
	}

	slog.Info("client connected",
		"connectionId", conn.ID,
	)
}

// HandleDisconnect is called when a connection is closed.
func (m *Manager) HandleDisconnect(conn *session.Connection) {
	// Remove from all groups
	emptiedGroups := m.groupRegistry.RemoveFromAll(conn.ID)

	// Unsubscribe empty groups from backplane
	for _, groupKey := range emptiedGroups {
		if err := m.backplane.Unsubscribe(groupKey); err != nil {
			slog.Warn("failed to unsubscribe from backplane",
				"channel", groupKey,
				"error", err,
			)
		}
	}

	m.connRegistry.Remove(conn.ID)
	m.metrics.ConnectionsActive.Dec()

	if m.hooks.OnDisconnect != nil {
		m.hooks.OnDisconnect(conn)
	}

	slog.Info("client disconnected",
		"connectionId", conn.ID,
		"duration", time.Since(conn.ConnectedAt).String(),
	)
}

// HandleFrame processes an incoming protocol frame from a client connection.
func (m *Manager) HandleFrame(conn *session.Connection, frame *protocol.Frame) {
	m.metrics.MessagesReceived.Inc()
	start := time.Now()

	defer func() {
		m.metrics.MessageProcessingDuration.Observe(time.Since(start).Seconds())
	}()

	switch frame.Type {
	case protocol.TypePing:
		conn.Send(&protocol.Frame{Type: protocol.TypePong})

	case protocol.TypeHubJoin:
		m.handleHubJoin(conn, frame)

	case protocol.TypeHubLeave:
		m.handleHubLeave(conn, frame)

	case protocol.TypeGroupJoin:
		m.handleGroupJoin(conn, frame)

	case protocol.TypeGroupLeave:
		m.handleGroupLeave(conn, frame)

	case protocol.TypeGroupSend:
		m.handleGroupSend(conn, frame)

	case protocol.TypeBroadcastSend:
		m.handleBroadcast(conn, frame)

	case protocol.TypeDirectSend:
		m.handleDirectSend(conn, frame)

	default:
		conn.Send(protocol.NewError(protocol.ErrInvalidFrame, "unknown event type: "+frame.Type))
	}
}

func (m *Manager) handleHubJoin(conn *session.Connection, frame *protocol.Frame) {
	hubName := frame.HubOrDefault()
	conn.SetMetadata("hub:"+hubName, "joined")

	slog.Debug("client joined hub", "connectionId", conn.ID, "hub", hubName)

	if frame.Ack {
		conn.Send(protocol.NewAck(frame.ID, "ok", ""))
	}
}

func (m *Manager) handleHubLeave(conn *session.Connection, frame *protocol.Frame) {
	hubName := frame.HubOrDefault()
	conn.SetMetadata("hub:"+hubName, "")

	slog.Debug("client left hub", "connectionId", conn.ID, "hub", hubName)

	if frame.Ack {
		conn.Send(protocol.NewAck(frame.ID, "ok", ""))
	}
}

func (m *Manager) handleGroupJoin(conn *session.Connection, frame *protocol.Frame) {
	hubName := frame.HubOrDefault()
	if frame.Group == "" {
		conn.Send(protocol.NewError(protocol.ErrInvalidFrame, "group name is required"))
		return
	}

	firstMember := m.groupRegistry.Join(hubName, frame.Group, conn.ID)

	// Subscribe to backplane if first local member
	if firstMember {
		channel := backplane.GroupChannel(hubName, frame.Group)
		if err := m.backplane.Subscribe(channel, m.handleBackplaneMessage); err != nil {
			slog.Error("failed to subscribe to backplane",
				"channel", channel,
				"error", err,
			)
		}
	}

	// Notify other group members
	notification := &protocol.Frame{
		Type:         protocol.TypeGroupJoined,
		Hub:          hubName,
		Group:        frame.Group,
		ConnectionID: conn.ID,
		Ts:           time.Now().UnixMilli(),
	}
	m.sendToGroupLocal(hubName, frame.Group, notification, conn.ID)

	if frame.Ack {
		conn.Send(protocol.NewAck(frame.ID, "ok", ""))
	}
}

func (m *Manager) handleGroupLeave(conn *session.Connection, frame *protocol.Frame) {
	hubName := frame.HubOrDefault()
	if frame.Group == "" {
		conn.Send(protocol.NewError(protocol.ErrInvalidFrame, "group name is required"))
		return
	}

	empty := m.groupRegistry.Leave(hubName, frame.Group, conn.ID)

	// Unsubscribe from backplane if last local member
	if empty {
		channel := backplane.GroupChannel(hubName, frame.Group)
		if err := m.backplane.Unsubscribe(channel); err != nil {
			slog.Warn("failed to unsubscribe from backplane",
				"channel", channel,
				"error", err,
			)
		}
	}

	// Notify remaining group members
	notification := &protocol.Frame{
		Type:         protocol.TypeGroupLeft,
		Hub:          hubName,
		Group:        frame.Group,
		ConnectionID: conn.ID,
		Ts:           time.Now().UnixMilli(),
	}
	m.sendToGroupLocal(hubName, frame.Group, notification, "")

	if frame.Ack {
		conn.Send(protocol.NewAck(frame.ID, "ok", ""))
	}
}

func (m *Manager) handleGroupSend(conn *session.Connection, frame *protocol.Frame) {
	hubName := frame.HubOrDefault()
	if frame.Group == "" {
		conn.Send(protocol.NewError(protocol.ErrInvalidFrame, "group name is required"))
		return
	}

	outgoing := &protocol.Frame{
		ID:    frame.ID,
		Type:  protocol.TypeGroupMessage,
		Hub:   hubName,
		Group: frame.Group,
		From:  conn.ID,
		Data:  frame.Data,
		Ts:    time.Now().UnixMilli(),
	}

	// Send to local group members
	m.sendToGroupLocal(hubName, frame.Group, outgoing, conn.ID)

	// Publish to backplane for other instances
	channel := backplane.GroupChannel(hubName, frame.Group)
	if err := m.backplane.Publish(channel, outgoing); err != nil {
		slog.Error("failed to publish to backplane", "channel", channel, "error", err)
	}

	m.metrics.MessagesBroadcast.Inc()

	if frame.Ack {
		conn.Send(protocol.NewAck(frame.ID, "ok", ""))
	}
}

func (m *Manager) handleBroadcast(conn *session.Connection, frame *protocol.Frame) {
	hubName := frame.HubOrDefault()

	outgoing := &protocol.Frame{
		ID:   frame.ID,
		Type: protocol.TypeBroadcastMsg,
		Hub:  hubName,
		From: conn.ID,
		Data: frame.Data,
		Ts:   time.Now().UnixMilli(),
	}

	// Send to all local connections
	for _, c := range m.connRegistry.All() {
		if c.ID != conn.ID {
			c.Send(outgoing)
			m.metrics.MessagesSent.Inc()
		}
	}

	// Publish to backplane
	channel := backplane.BroadcastChannel(hubName)
	if err := m.backplane.Publish(channel, outgoing); err != nil {
		slog.Error("failed to publish broadcast to backplane", "channel", channel, "error", err)
	}

	m.metrics.MessagesBroadcast.Inc()

	if frame.Ack {
		conn.Send(protocol.NewAck(frame.ID, "ok", ""))
	}
}

func (m *Manager) handleDirectSend(conn *session.Connection, frame *protocol.Frame) {
	if frame.To == "" {
		conn.Send(protocol.NewError(protocol.ErrInvalidFrame, "target connection ID is required"))
		return
	}

	hubName := frame.HubOrDefault()

	outgoing := &protocol.Frame{
		ID:   frame.ID,
		Type: protocol.TypeDirectMessage,
		Hub:  hubName,
		From: conn.ID,
		Data: frame.Data,
		Ts:   time.Now().UnixMilli(),
	}

	// Try local delivery first
	if target, ok := m.connRegistry.Get(frame.To); ok {
		target.Send(outgoing)
		m.metrics.MessagesSent.Inc()
	} else {
		// Publish to backplane for remote delivery
		channel := backplane.DirectChannel(hubName, frame.To)
		if err := m.backplane.Publish(channel, outgoing); err != nil {
			slog.Error("failed to publish direct message to backplane",
				"channel", channel,
				"error", err,
			)
			conn.Send(protocol.NewError(protocol.ErrConnNotFound, "target connection not found"))
			return
		}
	}

	if frame.Ack {
		conn.Send(protocol.NewAck(frame.ID, "ok", ""))
	}
}

// sendToGroupLocal sends a frame to all local members of a group.
func (m *Manager) sendToGroupLocal(hub, group string, frame *protocol.Frame, excludeConnID string) {
	members := m.groupRegistry.Members(hub, group)
	for _, memberID := range members {
		if memberID == excludeConnID {
			continue
		}
		if conn, ok := m.connRegistry.Get(memberID); ok {
			conn.Send(frame)
			m.metrics.MessagesSent.Inc()
		}
	}
}

// handleBackplaneMessage processes messages received from the backplane.
func (m *Manager) handleBackplaneMessage(data []byte) {
	m.metrics.BackplaneReceived.Inc()

	var envelope backplane.Envelope
	if err := json.Unmarshal(data, &envelope); err != nil {
		slog.Error("failed to unmarshal backplane message", "error", err)
		return
	}

	// Skip messages from this instance (already delivered locally)
	if envelope.Origin == m.backplane.InstanceID() {
		return
	}

	frame := envelope.Frame

	switch frame.Type {
	case protocol.TypeGroupMessage:
		m.sendToGroupLocal(frame.Hub, frame.Group, frame, "")

	case protocol.TypeBroadcastMsg:
		for _, conn := range m.connRegistry.All() {
			conn.Send(frame)
			m.metrics.MessagesSent.Inc()
		}

	case protocol.TypeDirectMessage:
		if conn, ok := m.connRegistry.Get(frame.To); ok {
			conn.Send(frame)
			m.metrics.MessagesSent.Inc()
		}
	}
}
