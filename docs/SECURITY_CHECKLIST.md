# RelayHub — Security Review Checklist

This checklist should be reviewed before each release.

## Authentication & Authorization

- [ ] JWT secret is not hardcoded; loaded from environment variables or Kubernetes secrets
- [ ] JWT token expiry is validated
- [ ] JWT issuer and audience claims are validated when configured
- [ ] API keys are stored securely (env vars / secrets, not in config files committed to VCS)
- [ ] Auth can be enforced globally — no code path allows unauthenticated access when auth is enabled
- [ ] Connection identity cannot be spoofed (server injects `from` field, ignores client-provided value)

## Transport Security

- [ ] TLS is terminated at the load balancer / reverse proxy (RelayHub does not handle TLS directly)
- [ ] WebSocket `Origin` header validation is configurable (CORS at reverse proxy)
- [ ] `Upgrade` header is validated during WebSocket handshake
- [ ] Connection limits are enforced (`maxConnectionsPerInstance`) to prevent resource exhaustion
- [ ] Message size limits are enforced (`maxMessageSize`) to prevent memory exhaustion
- [ ] Read deadlines are set to detect and close zombie connections

## Input Validation

- [ ] All incoming frames are validated (required `type` field, valid JSON)
- [ ] Hub names and group names are length-limited
- [ ] Connection IDs are server-generated UUIDs (not user-controlled)
- [ ] `data` payload is treated as opaque — no server-side interpretation without validation
- [ ] No user-controlled data is logged in raw form at default log levels

## Backplane Security

- [ ] Redis connection uses AUTH when password is configured
- [ ] Redis is not exposed to the public internet
- [ ] Redis TLS is supported (via `rediss://` scheme) for production deployments
- [ ] Backplane channel names use fixed prefixes — no user-controlled channel injection

## Denial of Service

- [ ] Connection limits prevent single-client connection flooding
- [ ] Message size limits prevent memory exhaustion
- [ ] Send buffer overflow drops messages (doesn't block or crash)
- [ ] Graceful shutdown drains connections within timeout, then force-closes
- [ ] No unbounded allocations in message processing path

## Dependency Security

- [ ] Go module dependencies are pinned to specific versions
- [ ] `go.sum` is committed for integrity verification
- [ ] No known CVEs in dependencies (check with `govulncheck`)
- [ ] Container image uses `distroless` / `scratch` base — minimal attack surface
- [ ] Container runs as non-root user

## Kubernetes Security

- [ ] Pods run as non-root (`runAsNonRoot: true`)
- [ ] No privileged containers
- [ ] Secrets are mounted from Kubernetes Secrets, not ConfigMaps
- [ ] Network policies restrict Redis access to RelayHub pods only
- [ ] RBAC is properly scoped — no cluster-admin access needed

## Observability & Audit

- [ ] Authentication failures are logged at WARN level
- [ ] Connection open/close events are logged at INFO level
- [ ] Error responses include error codes, not stack traces
- [ ] Prometheus metrics do not leak PII (no user names in labels)
- [ ] Health probes do not expose sensitive information
