// Package transport handles WebSocket connection upgrades and management.
package transport

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/coder/websocket"
	"github.com/relayhub/relayhub/internal/auth"
	"github.com/relayhub/relayhub/internal/config"
	"github.com/relayhub/relayhub/internal/hub"
	"github.com/relayhub/relayhub/internal/observability"
	"github.com/relayhub/relayhub/internal/session"
)

// WebSocketHandler handles HTTP-to-WebSocket upgrades and manages connections.
type WebSocketHandler struct {
	hubManager    *hub.Manager
	connRegistry  *session.ConnectionRegistry
	authenticator *auth.Authenticator
	metrics       *observability.Metrics
	serverCfg     config.ServerConfig
}

// NewWebSocketHandler creates a new WebSocketHandler.
func NewWebSocketHandler(
	hubManager *hub.Manager,
	connRegistry *session.ConnectionRegistry,
	authenticator *auth.Authenticator,
	metrics *observability.Metrics,
	serverCfg config.ServerConfig,
) *WebSocketHandler {
	return &WebSocketHandler{
		hubManager:    hubManager,
		connRegistry:  connRegistry,
		authenticator: authenticator,
		metrics:       metrics,
		serverCfg:     serverCfg,
	}
}

// HandleUpgrade processes the HTTP request and upgrades it to a WebSocket connection.
func (h *WebSocketHandler) HandleUpgrade(w http.ResponseWriter, r *http.Request) {
	// Check connection limit
	if h.connRegistry.Count() >= h.serverCfg.MaxConnectionsPerInstance {
		slog.Warn("connection limit reached",
			"current", h.connRegistry.Count(),
			"max", h.serverCfg.MaxConnectionsPerInstance,
		)
		http.Error(w, "connection limit reached", http.StatusServiceUnavailable)
		h.metrics.ConnectionErrors.Inc()
		return
	}

	// Authenticate
	identity, err := h.authenticator.Authenticate(r)
	if err != nil {
		slog.Debug("authentication failed", "error", err, "remoteAddr", r.RemoteAddr)
		http.Error(w, "authentication failed", http.StatusUnauthorized)
		h.metrics.ConnectionErrors.Inc()
		return
	}

	// Accept WebSocket upgrade
	ws, err := websocket.Accept(w, r, &websocket.AcceptOptions{
		// Allow all origins in development; configure CORS properly in production via reverse proxy
		InsecureSkipVerify: true,
	})
	if err != nil {
		slog.Error("websocket upgrade failed", "error", err, "remoteAddr", r.RemoteAddr)
		h.metrics.ConnectionErrors.Inc()
		return
	}

	// Create connection
	conn := session.NewConnection(ws, identity)

	// Register and send welcome
	h.hubManager.HandleConnect(conn)

	// Create a context that cancels when the connection closes
	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()

	// Start write pump in a goroutine
	go conn.WritePump(ctx)

	// Run read pump (blocks until connection closes)
	conn.ReadPump(ctx, int64(h.serverCfg.MaxMessageSize), h.hubManager.HandleFrame)

	// Connection closed — cleanup
	h.hubManager.HandleDisconnect(conn)
}
