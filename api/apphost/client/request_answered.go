package apphost

import (
	"fmt"

	"github.com/astralp2p/astral-go/api/apphost"
	"github.com/astralp2p/astral-go/astral"
	"github.com/astralp2p/astral-go/astral/channel"
	"github.com/astralp2p/astral-go/lib/query"
	"github.com/astralp2p/astral-go/lib/routing"
)

// HandleRequestAnswered serves one apphost.request_answered query, the
// callback by which the host tells an app the outcome of a request it filed
// with RequestApproval once the app's stream is gone. An app routes
// apphost.MethodRequestAnswered to it. It accepts q, reads one
// apphost.RequestAnsweredMsg, runs got, and replies *astral.Ack when got
// returns nil. When got returns an error, it replies nothing and returns that
// error, so the host delivers the outcome again later.
//
// Delivery is at least once: got may see one RequestID more than once and
// dedups on it. The message is the caller's claim. The host sends it as
// itself, but HandleRequestAnswered checks neither the caller nor the
// signatures; a got that acts on the outcome checks them, for example that
// Result's Host signed it and is the app's host.
func HandleRequestAnswered(ctx *astral.Context, q *routing.IncomingQuery, got func(*apphost.RequestAnsweredMsg) error) error {
	_, params := query.Parse(q.QueryString())
	ch := q.Accept(channel.WithFormats(params["in"], params["out"]))
	defer ch.Close()

	var msg *apphost.RequestAnsweredMsg
	err := ch.Switch(channel.Expect(&msg), channel.PassErrors, channel.FailOnEOF(), channel.WithContext(ctx))
	if msg == nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if err == nil {
			err = fmt.Errorf("%w: no request_answered message", apphost.ErrProtocolError)
		}
		return err
	}

	if err := got(msg); err != nil {
		return err
	}
	return ch.Send(&astral.Ack{})
}
