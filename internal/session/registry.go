package session

import (
	"log/slog"
	"sync"
)

// ConnectionRegistry maintains a thread-safe map of all active connections.
type ConnectionRegistry struct {
	mu    sync.RWMutex
	conns map[string]*Connection
}

// NewConnectionRegistry creates a new empty ConnectionRegistry.
func NewConnectionRegistry() *ConnectionRegistry {
	return &ConnectionRegistry{
		conns: make(map[string]*Connection),
	}
}

// Add registers a connection in the registry.
func (r *ConnectionRegistry) Add(conn *Connection) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.conns[conn.ID] = conn
	slog.Debug("connection registered", "connectionId", conn.ID, "total", len(r.conns))
}

// Remove unregisters a connection from the registry.
func (r *ConnectionRegistry) Remove(id string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.conns, id)
	slog.Debug("connection unregistered", "connectionId", id, "total", len(r.conns))
}

// Get retrieves a connection by ID.
func (r *ConnectionRegistry) Get(id string) (*Connection, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	conn, ok := r.conns[id]
	return conn, ok
}

// Count returns the number of active connections.
func (r *ConnectionRegistry) Count() int {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return len(r.conns)
}

// All returns a snapshot of all connections.
func (r *ConnectionRegistry) All() []*Connection {
	r.mu.RLock()
	defer r.mu.RUnlock()
	result := make([]*Connection, 0, len(r.conns))
	for _, conn := range r.conns {
		result = append(result, conn)
	}
	return result
}

// CloseAll gracefully closes all connections with the given reason.
func (r *ConnectionRegistry) CloseAll(reason string) {
	r.mu.RLock()
	conns := make([]*Connection, 0, len(r.conns))
	for _, conn := range r.conns {
		conns = append(conns, conn)
	}
	r.mu.RUnlock()

	for _, conn := range conns {
		conn.Close(reason)
	}
}

// GroupRegistry maintains group memberships.
type GroupRegistry struct {
	mu     sync.RWMutex
	groups map[string]map[string]bool // group name → set of connection IDs
}

// NewGroupRegistry creates a new empty GroupRegistry.
func NewGroupRegistry() *GroupRegistry {
	return &GroupRegistry{
		groups: make(map[string]map[string]bool),
	}
}

// groupKey returns a composite key for hub:group.
func groupKey(hub, group string) string {
	return hub + ":" + group
}

// Join adds a connection to a group.
// Returns true if this is the first member of the group (for backplane subscription).
func (g *GroupRegistry) Join(hub, group, connID string) bool {
	g.mu.Lock()
	defer g.mu.Unlock()

	key := groupKey(hub, group)
	if g.groups[key] == nil {
		g.groups[key] = make(map[string]bool)
	}
	firstMember := len(g.groups[key]) == 0
	g.groups[key][connID] = true

	slog.Debug("connection joined group",
		"connectionId", connID,
		"hub", hub,
		"group", group,
		"members", len(g.groups[key]),
	)

	return firstMember
}

// Leave removes a connection from a group.
// Returns true if the group is now empty (for backplane unsubscription).
func (g *GroupRegistry) Leave(hub, group, connID string) bool {
	g.mu.Lock()
	defer g.mu.Unlock()

	key := groupKey(hub, group)
	if g.groups[key] == nil {
		return false
	}

	delete(g.groups[key], connID)
	empty := len(g.groups[key]) == 0

	if empty {
		delete(g.groups, key)
	}

	slog.Debug("connection left group",
		"connectionId", connID,
		"hub", hub,
		"group", group,
	)

	return empty
}

// Members returns the connection IDs in a group.
func (g *GroupRegistry) Members(hub, group string) []string {
	g.mu.RLock()
	defer g.mu.RUnlock()

	key := groupKey(hub, group)
	members := g.groups[key]
	result := make([]string, 0, len(members))
	for id := range members {
		result = append(result, id)
	}
	return result
}

// RemoveFromAll removes a connection from all groups it belongs to.
// Returns a list of groups that became empty.
func (g *GroupRegistry) RemoveFromAll(connID string) []string {
	g.mu.Lock()
	defer g.mu.Unlock()

	var emptied []string
	for key, members := range g.groups {
		if members[connID] {
			delete(members, connID)
			if len(members) == 0 {
				delete(g.groups, key)
				emptied = append(emptied, key)
			}
		}
	}
	return emptied
}

// GroupCount returns the number of active groups.
func (g *GroupRegistry) GroupCount() int {
	g.mu.RLock()
	defer g.mu.RUnlock()
	return len(g.groups)
}
