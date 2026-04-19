# RelayHub — Benchmark Plan

## Objectives

1. Establish baseline performance for v1.0
2. Identify bottlenecks before production release
3. Provide users with concrete performance expectations

## Key Metrics

| Metric | Target (single instance) |
|--------|--------------------------|
| Max concurrent connections | 10,000 |
| Message throughput (broadcast) | 50,000 msg/sec |
| Message latency p50 | < 1ms |
| Message latency p99 | < 10ms |
| Message latency p99 (via Redis backplane) | < 50ms |
| Memory per connection | < 10KB |
| Connection establishment rate | 1,000 conn/sec |

## Test Scenarios

### 1. Connection Saturation
- Ramp from 0 to 10,000 connections over 60 seconds
- Measure: connection success rate, memory growth, CPU utilization
- Tool: Custom Go load generator

### 2. Echo Latency
- 1,000 connected clients, each sending 1 msg/sec
- Server echoes back to sender
- Measure: round-trip latency distribution (p50, p95, p99)
- Tool: Custom Go load generator with timestamps

### 3. Group Broadcast Fan-out
- 100 groups, 100 clients per group
- 1 client per group sends 10 msg/sec
- Measure: delivery latency, message loss rate
- Tool: Custom Go load generator

### 4. Hub-wide Broadcast
- 10,000 connected clients in one hub
- 1 publisher sending 100 msg/sec
- Measure: delivery latency, CPU/memory under load
- Tool: Custom Go load generator

### 5. Multi-Instance Backplane
- 3 server instances, 10,000 total connections
- Group broadcast across instances
- Measure: cross-instance delivery latency, Redis throughput
- Tool: Docker Compose with multiple server replicas

### 6. Reconnection Storm
- 5,000 clients disconnect simultaneously
- All reconnect within 10 seconds
- Measure: reconnection success rate, server stability

## Load Testing Tools

### Primary: Custom Go Load Generator
Located at `tools/loadtest/` — purpose-built for RelayHub's protocol.

```
Usage:
  relayhub-loadtest [flags]

Flags:
  --server string      server URL (default "ws://localhost:8080/ws")
  --connections int     number of connections (default 1000)
  --ramp-duration int   seconds to ramp up connections (default 30)
  --message-rate int    messages per second per connection (default 1)
  --duration int        test duration in seconds (default 60)
  --scenario string     test scenario: echo, group-broadcast, hub-broadcast
  --output string       output format: text, json, csv
```

### Secondary: k6 (for v1.1)
WebSocket support in k6 for scriptable, CI-integrated load tests.

## Reporting

Each benchmark run produces:
1. Summary statistics (connections, throughput, latency percentiles)
2. Time-series CSV data
3. Go pprof profiles (CPU, memory, goroutines)

## Hardware Baseline

All benchmarks run on:
- **CPU**: 4 vCPU
- **Memory**: 8 GB
- **Network**: Loopback (for single-instance), Docker network (for multi-instance)
- **Redis**: Single instance, default configuration
- **OS**: Linux (Docker container)
