# ADR-005: Authentication — JWT + API Key

## Status
Accepted

## Context
The server needs to authenticate clients before allowing WebSocket connections. Must support both human users (via web apps) and service-to-service communication.

## Decision
Two authentication methods, selectable via configuration:
1. **JWT tokens** — for user-facing applications
2. **API keys** — for service-to-service communication

Authentication is **optional** and can be disabled for development.

## Authentication Flow

### JWT Authentication
```
Client → GET /ws?token=<jwt> → Server validates JWT → Upgrade to WebSocket
```
- Token passed as `token` query parameter or `Authorization: Bearer <token>` header
- Server validates signature (HS256 or RS256), expiry, and required claims
- Claims (`sub`, `name`, custom claims) are attached to the connection context

### API Key Authentication
```
Client → GET /ws with header X-API-Key: <key> → Server validates key → Upgrade to WebSocket
```
- Keys are configured in server config or environment variables
- Each key maps to an identity (service name, permissions)

## Configuration
```yaml
auth:
  enabled: true
  method: "jwt"          # "jwt", "apikey", or "none"
  jwt:
    secret: "..."        # For HS256
    publicKey: "..."     # For RS256
    issuer: "my-app"
    audience: "relayhub"
  apiKeys:
    - key: "sk_live_abc123"
      identity: "dashboard-service"
    - key: "sk_live_def456"
      identity: "notification-service"
```

## Consequences
- No built-in user management — auth is delegated to the application's identity provider
- Stateless validation — no database lookup for JWT
- API keys require secure storage (environment variables, Kubernetes secrets)
- Auth middleware is composable — custom auth can be injected
