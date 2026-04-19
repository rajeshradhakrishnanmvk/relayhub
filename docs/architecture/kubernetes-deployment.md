# RelayHub — Kubernetes Deployment Design

## Overview

RelayHub is designed for Kubernetes-native deployment with:
- Stateless server pods (horizontal scaling via `Deployment`)
- Redis as the only stateful dependency
- Ingress with WebSocket upgrade support
- Health probes for rolling deployments
- Prometheus metrics scraping

## Architecture on Kubernetes

```mermaid
graph TB
    subgraph "Kubernetes Cluster"
        subgraph "Ingress"
            ING[Nginx Ingress Controller<br/>WebSocket Support]
        end

        subgraph "RelayHub Namespace"
            subgraph "Deployment: relayhub-server"
                P1[Pod 1]
                P2[Pod 2]
                P3[Pod N]
            end

            SVC[Service: relayhub<br/>ClusterIP, port 8080]
            CM[ConfigMap: relayhub-config]
            SEC[Secret: relayhub-secrets]

            subgraph "StatefulSet or External"
                REDIS[(Redis)]
            end
        end

        subgraph "Monitoring"
            SM[ServiceMonitor]
            PROM[Prometheus]
        end
    end

    ING -->|Route /ws| SVC
    SVC --> P1 & P2 & P3
    P1 & P2 & P3 --> CM & SEC
    P1 & P2 & P3 <--> REDIS
    SM --> SVC
    PROM --> SM
```

## Health Probes

### Liveness Probe (`/healthz`)
Returns `200 OK` if the server process is running and responsive.
```yaml
livenessProbe:
  httpGet:
    path: /healthz
    port: 8080
  initialDelaySeconds: 5
  periodSeconds: 10
```

### Readiness Probe (`/readyz`)
Returns `200 OK` if the server is ready to accept connections (Redis connected, listeners bound).
```yaml
readinessProbe:
  httpGet:
    path: /readyz
    port: 8080
  initialDelaySeconds: 5
  periodSeconds: 5
```

## Graceful Shutdown

1. Kubernetes sends `SIGTERM` to the pod
2. Pod is removed from Service endpoints (stops receiving new connections)
3. Server stops accepting new WebSocket upgrades
4. Server sends close frames to all connected clients (with configurable shutdown message)
5. Server waits for in-flight messages to drain (configurable timeout, default 30s)
6. Server unsubscribes from Redis channels
7. Server exits cleanly

```yaml
terminationGracePeriodSeconds: 60
```

## Ingress Configuration

### Nginx Ingress (WebSocket support)
```yaml
apiVersion: networking.k8s.io/v1
kind: Ingress
metadata:
  name: relayhub-ingress
  annotations:
    nginx.ingress.kubernetes.io/proxy-read-timeout: "3600"
    nginx.ingress.kubernetes.io/proxy-send-timeout: "3600"
    nginx.ingress.kubernetes.io/websocket-services: "relayhub"
    nginx.ingress.kubernetes.io/affinity: "cookie"
    nginx.ingress.kubernetes.io/session-cookie-name: "relayhub-affinity"
    nginx.ingress.kubernetes.io/session-cookie-max-age: "3600"
spec:
  rules:
    - host: relayhub.example.com
      http:
        paths:
          - path: /
            pathType: Prefix
            backend:
              service:
                name: relayhub
                port:
                  number: 8080
```

## Sticky Sessions

WebSocket connections are persistent — the initial HTTP upgrade and all subsequent frames must hit the same pod. Options:

1. **Cookie-based affinity** (recommended): Nginx Ingress sets an affinity cookie
2. **IP hash**: Less reliable with NAT/proxies
3. **Not needed if using Redis backplane**: Messages route through Redis, but the TCP session itself must stay with one pod

**Recommendation**: Use cookie-based affinity for predictable behavior.

## Resource Recommendations

| Resource | Request | Limit |
|----------|---------|-------|
| CPU | 100m | 500m |
| Memory | 64Mi | 256Mi |

### Scaling
```yaml
apiVersion: autoscaling/v2
kind: HorizontalPodAutoscaler
metadata:
  name: relayhub-hpa
spec:
  scaleTargetRef:
    apiVersion: apps/v1
    kind: Deployment
    name: relayhub-server
  minReplicas: 2
  maxReplicas: 10
  metrics:
    - type: Resource
      resource:
        name: cpu
        target:
          type: Utilization
          averageUtilization: 70
    - type: Pods
      pods:
        metric:
          name: relayhub_connections_active
        target:
          type: AverageValue
          averageValue: "5000"
```
