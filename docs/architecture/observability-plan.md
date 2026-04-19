# RelayHub — Observability Plan

## Prometheus Metrics

All metrics are exposed at `GET /metrics` in Prometheus exposition format.

### Connection Metrics
| Metric | Type | Description |
|--------|------|-------------|
| `relayhub_connections_active` | Gauge | Current active WebSocket connections |
| `relayhub_connections_total` | Counter | Total connections since startup |
| `relayhub_connections_errors_total` | Counter | Connection errors (auth failures, upgrade failures) |
| `relayhub_connections_duration_seconds` | Histogram | Connection duration distribution |

### Message Metrics
| Metric | Type | Description |
|--------|------|-------------|
| `relayhub_messages_received_total` | Counter | Messages received from clients |
| `relayhub_messages_sent_total` | Counter | Messages sent to clients |
| `relayhub_messages_broadcast_total` | Counter | Broadcast messages sent |
| `relayhub_messages_size_bytes` | Histogram | Message size distribution |
| `relayhub_message_processing_duration_seconds` | Histogram | Time to process and route a message |

### Backplane Metrics
| Metric | Type | Description |
|--------|------|-------------|
| `relayhub_backplane_publish_total` | Counter | Messages published to backplane |
| `relayhub_backplane_received_total` | Counter | Messages received from backplane |
| `relayhub_backplane_errors_total` | Counter | Backplane errors |
| `relayhub_backplane_latency_seconds` | Histogram | Backplane publish latency |

### Hub & Group Metrics
| Metric | Type | Description |
|--------|------|-------------|
| `relayhub_hubs_active` | Gauge | Active hubs |
| `relayhub_groups_active` | Gauge | Active groups |
| `relayhub_group_members` | Gauge | Members per group (labeled) |

## Structured Logging

Using Go's `slog` package with JSON output:

```json
{
  "time": "2024-01-15T10:30:00.000Z",
  "level": "INFO",
  "msg": "client connected",
  "connectionId": "conn-abc-789",
  "remoteAddr": "10.0.0.1:54321",
  "hub": "chat",
  "userId": "user-123"
}
```

### Log Levels
| Level | Usage |
|-------|-------|
| `DEBUG` | Frame-level tracing, detailed routing decisions |
| `INFO` | Connection lifecycle, group joins/leaves, config loaded |
| `WARN` | Auth failures, oversized messages, slow backplane |
| `ERROR` | Unrecoverable errors, backplane disconnections |

## Health Endpoints

| Endpoint | Purpose | Checks |
|----------|---------|--------|
| `GET /healthz` | Liveness | Server process responsive |
| `GET /readyz` | Readiness | Redis connected, listener bound |
| `GET /metrics` | Prometheus | All metrics in exposition format |

## Recommended Grafana Dashboard Panels

1. **Active Connections** — time series of `relayhub_connections_active`
2. **Message Throughput** — rate of `relayhub_messages_received_total` + `relayhub_messages_sent_total`
3. **Error Rate** — rate of all `*_errors_total` metrics
4. **Backplane Latency** — p50/p95/p99 of `relayhub_backplane_latency_seconds`
5. **Connection Duration** — histogram of `relayhub_connections_duration_seconds`
6. **Groups Heatmap** — `relayhub_group_members` by group name
