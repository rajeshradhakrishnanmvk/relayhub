package backplane

import (
	"context"
	"encoding/json"
	"log/slog"
	"sync"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"github.com/relayhub/relayhub/internal/config"
	"github.com/relayhub/relayhub/internal/observability"
	"github.com/relayhub/relayhub/internal/protocol"
)

// RedisBackplane implements the Backplane interface using Redis Pub/Sub.
type RedisBackplane struct {
	client     *redis.Client
	pubsub     *redis.PubSub
	instanceID string
	metrics    *observability.Metrics

	mu      sync.RWMutex
	handlers map[string]func([]byte)

	ctx    context.Context
	cancel context.CancelFunc
}

// NewRedisBackplane creates a new Redis-backed backplane.
func NewRedisBackplane(cfg config.RedisConfig, metrics *observability.Metrics) (*RedisBackplane, error) {
	client := redis.NewClient(&redis.Options{
		Addr:     cfg.Addr,
		Password: cfg.Password,
		DB:       cfg.DB,
	})

	ctx, cancel := context.WithCancel(context.Background())

	// Verify connection
	if err := client.Ping(ctx).Err(); err != nil {
		cancel()
		return nil, err
	}

	bp := &RedisBackplane{
		client:     client,
		instanceID: uuid.New().String(),
		metrics:    metrics,
		handlers:   make(map[string]func([]byte)),
		ctx:        ctx,
		cancel:     cancel,
	}

	// Create a pub/sub connection
	bp.pubsub = client.Subscribe(ctx)

	// Start the receive loop
	go bp.receiveLoop()

	return bp, nil
}

// Publish sends a message to a Redis channel wrapped in an Envelope.
func (b *RedisBackplane) Publish(channel string, frame *protocol.Frame) error {
	envelope := Envelope{
		Origin: b.instanceID,
		Frame:  frame,
	}

	data, err := json.Marshal(envelope)
	if err != nil {
		return err
	}

	timer := observability.NewTimer()
	err = b.client.Publish(b.ctx, channel, data).Err()
	b.metrics.BackplaneLatency.Observe(timer.Elapsed())

	if err != nil {
		b.metrics.BackplaneErrors.Inc()
		return err
	}

	b.metrics.BackplanePublished.Inc()
	return nil
}

// Subscribe registers a handler for a Redis channel.
func (b *RedisBackplane) Subscribe(channel string, handler func([]byte)) error {
	b.mu.Lock()
	b.handlers[channel] = handler
	b.mu.Unlock()

	if err := b.pubsub.Subscribe(b.ctx, channel); err != nil {
		b.metrics.BackplaneErrors.Inc()
		return err
	}

	slog.Debug("subscribed to backplane channel", "channel", channel)
	return nil
}

// Unsubscribe removes a Redis channel subscription.
func (b *RedisBackplane) Unsubscribe(channel string) error {
	b.mu.Lock()
	delete(b.handlers, channel)
	b.mu.Unlock()

	if err := b.pubsub.Unsubscribe(b.ctx, channel); err != nil {
		return err
	}

	slog.Debug("unsubscribed from backplane channel", "channel", channel)
	return nil
}

// InstanceID returns this instance's unique identifier.
func (b *RedisBackplane) InstanceID() string {
	return b.instanceID
}

// IsReady returns true if the Redis connection is healthy.
func (b *RedisBackplane) IsReady() bool {
	return b.client.Ping(b.ctx).Err() == nil
}

// Close gracefully shuts down the Redis connections.
func (b *RedisBackplane) Close() error {
	b.cancel()

	if b.pubsub != nil {
		b.pubsub.Close()
	}

	return b.client.Close()
}

// receiveLoop reads messages from the Redis pub/sub connection and dispatches
// them to registered handlers.
func (b *RedisBackplane) receiveLoop() {
	ch := b.pubsub.Channel()

	for {
		select {
		case msg, ok := <-ch:
			if !ok {
				return
			}

			b.mu.RLock()
			handler, exists := b.handlers[msg.Channel]
			b.mu.RUnlock()

			if exists {
				handler([]byte(msg.Payload))
			}

		case <-b.ctx.Done():
			return
		}
	}
}
