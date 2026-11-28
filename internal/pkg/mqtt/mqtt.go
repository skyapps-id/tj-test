package mqtt

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"time"

	paho "github.com/eclipse/paho.mqtt.golang"
	"github.com/google/uuid"

	"github.com/skyapps-id/tj-test/internal/pkg/logger"
)

type Message struct {
	Topic   string
	Payload []byte
}

type Handler func(ctx context.Context, msg Message) error

type Config struct {
	Broker         string
	ClientID       string
	QoS            byte
	HandlerTimeout time.Duration
	ConnectTimeout time.Duration
}

type Client struct {
	cfg    Config
	client paho.Client

	mu       sync.Mutex
	handlers map[string]Handler
}

func New(cfg Config) *Client {
	if cfg.QoS == 0 {
		cfg.QoS = 1
	}
	if cfg.HandlerTimeout <= 0 {
		cfg.HandlerTimeout = 5 * time.Second
	}
	if cfg.ConnectTimeout <= 0 {
		cfg.ConnectTimeout = 30 * time.Second
	}

	c := &Client{cfg: cfg, handlers: map[string]Handler{}}

	opts := paho.NewClientOptions().
		AddBroker(cfg.Broker).
		SetClientID(cfg.ClientID).
		SetCleanSession(true).
		SetAutoReconnect(true).
		SetConnectRetry(true).
		SetConnectRetryInterval(2 * time.Second).
		SetMaxReconnectInterval(10 * time.Second).
		// A clean session forgets subscriptions when the connection drops,
		// so subscribe again on every (re)connect.
		SetOnConnectHandler(func(paho.Client) {
			logger.Info("mqtt connected", "broker", cfg.Broker, "client_id", cfg.ClientID)
			c.subscribeAll()
		}).
		SetConnectionLostHandler(func(_ paho.Client, err error) {
			logger.Warn("mqtt connection lost", "broker", cfg.Broker, "error", err)
		}).
		SetReconnectingHandler(func(paho.Client, *paho.ClientOptions) {
			logger.Info("mqtt reconnecting", "broker", cfg.Broker)
		})
	c.client = paho.NewClient(opts)
	return c
}

func (c *Client) Subscribe(topic string, handler Handler) {
	c.mu.Lock()
	c.handlers[topic] = handler
	c.mu.Unlock()

	if c.client.IsConnectionOpen() {
		c.subscribe(topic, handler)
	}
}

func (c *Client) Connect() error {
	token := c.client.Connect()
	if !token.WaitTimeout(c.cfg.ConnectTimeout) {
		logger.Warn("mqtt not connected yet, retrying in background", "broker", c.cfg.Broker)
		return nil
	}
	if err := token.Error(); err != nil {
		return fmt.Errorf("mqtt connect to %s: %w", c.cfg.Broker, err)
	}
	return nil
}

func (c *Client) Publish(ctx context.Context, topic string, payload []byte) error {
	token := c.client.Publish(topic, c.cfg.QoS, false, payload)
	select {
	case <-token.Done():
		if err := token.Error(); err != nil {
			return fmt.Errorf("mqtt publish to %s: %w", topic, err)
		}
		return nil
	case <-ctx.Done():
		return fmt.Errorf("mqtt publish to %s: %w", topic, ctx.Err())
	}
}

func (c *Client) PublishJSON(ctx context.Context, topic string, v interface{}) error {
	payload, err := json.Marshal(v)
	if err != nil {
		return fmt.Errorf("mqtt publish to %s: marshal: %w", topic, err)
	}
	return c.Publish(ctx, topic, payload)
}

func (c *Client) Close() {
	c.client.Disconnect(250)
	logger.Info("mqtt disconnected", "broker", c.cfg.Broker)
}

func (c *Client) subscribeAll() {
	c.mu.Lock()
	handlers := make(map[string]Handler, len(c.handlers))
	for topic, h := range c.handlers {
		handlers[topic] = h
	}
	c.mu.Unlock()

	for topic, h := range handlers {
		c.subscribe(topic, h)
	}
}

func (c *Client) subscribe(topic string, handler Handler) {
	wrapped := wrap(handler, c.cfg.HandlerTimeout)
	token := c.client.Subscribe(topic, c.cfg.QoS, func(_ paho.Client, m paho.Message) {
		wrapped(Message{Topic: m.Topic(), Payload: m.Payload()})
	})
	token.Wait()
	if err := token.Error(); err != nil {
		logger.Error("mqtt subscribe failed", "topic", topic, "error", err)
		return
	}
	logger.Info("mqtt subscribed", "topic", topic)
}

func wrap(handler Handler, timeout time.Duration) func(Message) {
	return func(msg Message) {
		ctx, cancel := context.WithTimeout(context.Background(), timeout)
		defer cancel()
		ctx = logger.WithTraceID(ctx, uuid.NewString())

		defer func() {
			if r := recover(); r != nil {
				logger.ErrorCtx(ctx, "mqtt handler panic", "topic", msg.Topic, "panic", fmt.Sprint(r))
			}
		}()

		if err := handler(ctx, msg); err != nil {
			level := logger.ErrorCtx
			if errors.Is(err, context.DeadlineExceeded) {
				level = logger.WarnCtx
			}
			level(ctx, "mqtt handler failed", "topic", msg.Topic, "error", err)
		}
	}
}
