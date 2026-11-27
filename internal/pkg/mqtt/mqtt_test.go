package mqtt

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/skyapps-id/tj-test/internal/pkg/logger"
)

func TestWrapPassesMessageWithTraceAndDeadline(t *testing.T) {
	var got Message
	var ctx context.Context
	wrap(func(c context.Context, m Message) error {
		got, ctx = m, c
		return nil
	}, time.Second)(Message{Topic: "/a", Payload: []byte("x")})

	if got.Topic != "/a" || string(got.Payload) != "x" {
		t.Fatalf("message = %+v", got)
	}
	if logger.TraceID(ctx) == "" {
		t.Fatal("no trace ID on the handler context")
	}
	if _, ok := ctx.Deadline(); !ok {
		t.Fatal("no deadline on the handler context")
	}
}

func TestWrapGivesEachMessageItsOwnTraceID(t *testing.T) {
	var ids []string
	h := wrap(func(c context.Context, _ Message) error {
		ids = append(ids, logger.TraceID(c))
		return nil
	}, time.Second)
	h(Message{})
	h(Message{})

	if ids[0] == ids[1] {
		t.Fatalf("both messages got trace ID %q", ids[0])
	}
}

func TestWrapRecoversPanic(t *testing.T) {
	calls := 0
	h := wrap(func(context.Context, Message) error {
		calls++
		panic("boom")
	}, time.Second)

	h(Message{Topic: "/a"})
	h(Message{Topic: "/a"})
	if calls != 2 {
		t.Fatalf("handler ran %d times, want 2: a panic must not stop later messages", calls)
	}
}

func TestWrapSurvivesHandlerError(t *testing.T) {
	h := wrap(func(context.Context, Message) error {
		return errors.New("db down")
	}, time.Second)
	h(Message{Topic: "/a"}) // must log, not panic
}

func TestNewAppliesDefaults(t *testing.T) {
	c := New(Config{Broker: "tcp://localhost:1", ClientID: "t"})
	if c.cfg.QoS != 1 || c.cfg.HandlerTimeout != 5*time.Second || c.cfg.ConnectTimeout != 30*time.Second {
		t.Fatalf("defaults = %+v", c.cfg)
	}
}

func TestSubscribeBeforeConnectOnlyRegisters(t *testing.T) {
	c := New(Config{Broker: "tcp://localhost:1", ClientID: "t"})
	c.Subscribe("/a", func(context.Context, Message) error { return nil })
	c.Subscribe("/b", func(context.Context, Message) error { return nil })

	if len(c.handlers) != 2 {
		t.Fatalf("registered %d topics, want 2", len(c.handlers))
	}
}
