package apphost

import (
	"errors"
	"io"
	"testing"

	"github.com/astralp2p/astral-go/api/apphost"
	"github.com/astralp2p/astral-go/astral"
	"github.com/astralp2p/astral-go/astral/channel"
	"github.com/astralp2p/astral-go/lib/astrald"
	"github.com/astralp2p/astral-go/lib/routing"
)

// answeredApp routes apphost.request_answered in-process to an app that
// serves it with HandleRequestAnswered and got, and returns a client that
// queries it as the host does.
func answeredApp(t *testing.T, got func(*apphost.RequestAnsweredMsg) error) *Client {
	t.Helper()
	router := routing.NewOpRouter()
	op, err := routing.NewOp(func(ctx *astral.Context, q *routing.IncomingQuery) error {
		return HandleRequestAnswered(ctx, q, got)
	})
	if err != nil {
		t.Fatalf("NewOp: %v", err)
	}
	if err := router.AddOp(apphost.MethodRequestAnswered, op); err != nil {
		t.Fatalf("AddOp: %v", err)
	}
	return New(nil, astrald.New(&opsRouter{inner: router}))
}

// deliver sends msg as the host does and returns the app's answer.
func deliver(t *testing.T, client *Client, msg *apphost.RequestAnsweredMsg) error {
	t.Helper()
	ctx := astral.NewContext(nil)
	ch, err := client.queryCh(ctx, apphost.MethodRequestAnswered, nil)
	if err != nil {
		t.Fatalf("query: %v", err)
	}
	defer ch.Close()
	if err := ch.Send(msg); err != nil {
		t.Fatalf("send: %v", err)
	}
	return ch.Switch(channel.ExpectAck, channel.PassErrors, channel.FailOnEOF(), channel.WithContext(ctx))
}

// The app reads the message, runs got with it, and acks once got returns nil.
func TestHandleRequestAnswered_AcksWhatGotTakes(t *testing.T) {
	seen := make(chan *apphost.RequestAnsweredMsg, 1)
	client := answeredApp(t, func(m *apphost.RequestAnsweredMsg) error {
		seen <- m
		return nil
	})

	id := entryID(t)
	sent := &apphost.RequestAnsweredMsg{RequestID: id, Outcome: apphost.OutcomeApproved, Result: sampleResult()}
	if err := deliver(t, client, sent); err != nil {
		t.Fatalf("delivery: %v; want an ack", err)
	}
	got := <-seen
	if !got.RequestID.IsEqual(id) || got.Outcome != apphost.OutcomeApproved || got.Result == nil {
		t.Fatalf("got ran with %+v", got)
	}
}

// When got fails the app sends no ack, so the host delivers again.
func TestHandleRequestAnswered_NoAckWhenGotFails(t *testing.T) {
	client := answeredApp(t, func(*apphost.RequestAnsweredMsg) error { return errors.New("store is down") })

	err := deliver(t, client, &apphost.RequestAnsweredMsg{RequestID: entryID(t), Outcome: apphost.OutcomeExpired})
	if !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatalf("delivery: %v; want no ack (%v)", err, io.ErrUnexpectedEOF)
	}
}
