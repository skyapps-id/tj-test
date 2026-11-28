// Package rabbitmq is a small wrapper over amqp091 for this service: declare
// the topology, register a handler per queue, connect, publish. It reconnects
// after the connection drops and restarts the consumers.
//
//	client := rabbitmq.New(rabbitmq.Config{URL: "amqp://guest:guest@localhost:5672/", Setup: declare})
//	client.Consume("geofence_alerts", handler.Handle)
//	if err := client.Connect(); err != nil { ... }
//	defer client.Close()
package rabbitmq

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"
	amqp "github.com/rabbitmq/amqp091-go"

	"github.com/skyapps-id/tj-test/internal/pkg/logger"
)

// Message is one received message.
type Message struct {
	RoutingKey string
	Body       []byte
}

// Handler processes one message. nil acks it; an error drops it (nack
// without requeue), since redelivering the same bytes rarely helps.
type Handler func(ctx context.Context, msg Message) error

type Config struct {
	// URL such as amqp://guest:guest@localhost:5672/.
	URL string
	// Setup declares exchanges, queues and bindings. It runs on every
	// (re)connect, so it must be idempotent.
	Setup func(ch *amqp.Channel) error
	// HandlerTimeout bounds one handler call. Default 5s.
	HandlerTimeout time.Duration
	// ConnectTimeout is how long Connect keeps retrying. Default 30s.
	ConnectTimeout time.Duration
	// Prefetch is the most unacked messages a consumer holds. Default 10.
	Prefetch int
	// Concurrency is the goroutines handling each queue. Default 1, which
	// keeps messages in order.
	Concurrency int
}

type Client struct {
	cfg Config

	mu        sync.Mutex
	conn      *amqp.Connection
	pubCh     *amqp.Channel
	consumers map[string]Handler

	done      chan struct{}
	closeOnce sync.Once
}

func New(cfg Config) *Client {
	if cfg.HandlerTimeout <= 0 {
		cfg.HandlerTimeout = 5 * time.Second
	}
	if cfg.ConnectTimeout <= 0 {
		cfg.ConnectTimeout = 30 * time.Second
	}
	if cfg.Concurrency <= 0 {
		cfg.Concurrency = 1
	}
	if cfg.Prefetch < cfg.Concurrency {
		cfg.Prefetch = max(10, cfg.Concurrency)
	}
	return &Client{cfg: cfg, consumers: map[string]Handler{}, done: make(chan struct{})}
}

// Consume registers handler for queue. Call it before Connect.
func (c *Client) Consume(queue string, handler Handler) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.consumers[queue] = handler
}

// Connect dials the broker, retrying until ConnectTimeout.
func (c *Client) Connect() error {
	deadline := time.Now().Add(c.cfg.ConnectTimeout)
	for {
		err := c.connect()
		if err == nil {
			return nil
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("rabbitmq connect: %w", err)
		}
		logger.Warn("rabbitmq not connected yet, retrying", "error", err)
		time.Sleep(2 * time.Second)
	}
}

func (c *Client) connect() error {
	conn, err := amqp.Dial(c.cfg.URL)
	if err != nil {
		return err
	}
	closed := conn.NotifyClose(make(chan *amqp.Error, 1))

	ch, err := conn.Channel()
	if err != nil {
		conn.Close()
		return err
	}
	if c.cfg.Setup != nil {
		if err := c.cfg.Setup(ch); err != nil {
			conn.Close()
			return fmt.Errorf("setup: %w", err)
		}
	}
	if err := ch.Confirm(false); err != nil {
		conn.Close()
		return err
	}

	c.mu.Lock()
	c.conn, c.pubCh = conn, ch
	consumers := make(map[string]Handler, len(c.consumers))
	for q, h := range c.consumers {
		consumers[q] = h
	}
	c.mu.Unlock()

	for queue, h := range consumers {
		if err := c.consume(conn, queue, h); err != nil {
			conn.Close()
			return err
		}
	}

	logger.Info("rabbitmq connected")
	go c.reconnect(closed)
	return nil
}

// reconnect waits for the connection to drop, then dials again until it
// succeeds or Close is called.
func (c *Client) reconnect(closed <-chan *amqp.Error) {
	select {
	case <-c.done:
		return
	case err := <-closed:
		logger.Warn("rabbitmq connection lost", "error", err)
	}
	for {
		select {
		case <-c.done:
			return
		case <-time.After(2 * time.Second):
		}
		if err := c.connect(); err != nil {
			logger.Warn("rabbitmq reconnect failed", "error", err)
			continue
		}
		return
	}
}

func (c *Client) consume(conn *amqp.Connection, queue string, handler Handler) error {
	ch, err := conn.Channel()
	if err != nil {
		return err
	}
	if err := ch.Qos(c.cfg.Prefetch, 0, false); err != nil {
		return err
	}
	deliveries, err := ch.Consume(queue, "", false, false, false, false, nil)
	if err != nil {
		return fmt.Errorf("consume %s: %w", queue, err)
	}
	logger.Info("rabbitmq consuming", "queue", queue, "prefetch", c.cfg.Prefetch, "concurrency", c.cfg.Concurrency)

	wrapped := wrap(handler, c.cfg.HandlerTimeout)
	for range c.cfg.Concurrency {
		go func() {
			for d := range deliveries {
				if wrapped(queue, Message{RoutingKey: d.RoutingKey, Body: d.Body}) {
					_ = d.Ack(false)
				} else {
					_ = d.Nack(false, false)
				}
			}
		}()
	}
	return nil
}

// Publish sends body as persistent JSON and waits for the broker to confirm.
func (c *Client) Publish(ctx context.Context, exchange, routingKey string, body []byte) error {
	c.mu.Lock()
	ch := c.pubCh
	c.mu.Unlock()
	if ch == nil {
		return errors.New("rabbitmq publish: not connected")
	}

	conf, err := ch.PublishWithDeferredConfirmWithContext(ctx, exchange, routingKey, false, false, amqp.Publishing{
		ContentType:  "application/json",
		DeliveryMode: amqp.Persistent,
		Timestamp:    time.Now(),
		Body:         body,
	})
	if err != nil {
		return fmt.Errorf("rabbitmq publish to %s: %w", exchange, err)
	}
	ok, err := conf.WaitContext(ctx)
	if err != nil {
		return fmt.Errorf("rabbitmq publish to %s: %w", exchange, err)
	}
	if !ok {
		return fmt.Errorf("rabbitmq publish to %s: nacked by broker", exchange)
	}
	return nil
}

// PublishJSON marshals v and publishes it.
func (c *Client) PublishJSON(ctx context.Context, exchange, routingKey string, v any) error {
	body, err := json.Marshal(v)
	if err != nil {
		return fmt.Errorf("rabbitmq publish to %s: marshal: %w", exchange, err)
	}
	return c.Publish(ctx, exchange, routingKey, body)
}

func (c *Client) Close() {
	c.closeOnce.Do(func() {
		close(c.done)
		c.mu.Lock()
		conn := c.conn
		c.mu.Unlock()
		if conn != nil {
			_ = conn.Close()
		}
		logger.Info("rabbitmq disconnected")
	})
}

// wrap gives each message a trace ID and a timeout, logs a returned error,
// and recovers a panicking handler. It reports whether to ack.
func wrap(handler Handler, timeout time.Duration) func(queue string, msg Message) bool {
	return func(queue string, msg Message) (ok bool) {
		ctx, cancel := context.WithTimeout(context.Background(), timeout)
		defer cancel()
		ctx = logger.WithTraceID(ctx, uuid.NewString())

		defer func() {
			if r := recover(); r != nil {
				logger.ErrorCtx(ctx, "rabbitmq handler panic", "queue", queue, "panic", fmt.Sprint(r))
				ok = false
			}
		}()

		if err := handler(ctx, msg); err != nil {
			logger.ErrorCtx(ctx, "rabbitmq handler failed", "queue", queue, "error", err)
			return false
		}
		return true
	}
}
