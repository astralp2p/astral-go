package apphost

import (
	"fmt"

	"github.com/astralp2p/astral-go/api/apphost"
	"github.com/astralp2p/astral-go/astral"
	"github.com/astralp2p/astral-go/astral/channel"
	"github.com/astralp2p/astral-go/lib/query"
)

// RequestOutcome re-attaches to the calling app's request id, the entry ID
// RequestApproval passed to progress, on the target node, its host. It answers
// as RequestApproval does from the answers on: progress runs for each answer,
// and it acks and returns the result, or acks and returns the
// apphost.ErrRequestExpired end. The host answers only the app that filed the
// request, and answers after any restart; a refusal returns as the error. A
// nil id is refused with apphost.ErrProtocolError before anything is sent.
func (client *Client) RequestOutcome(ctx *astral.Context, id *astral.ObjectID, progress func(astral.Object)) (*apphost.SignedCustomRequestResult, error) {
	if id == nil {
		return nil, fmt.Errorf("%w: nil request id", apphost.ErrProtocolError)
	}

	ch, err := client.queryCh(ctx, apphost.MethodRequestOutcome, query.Args{"id": id}, channel.AllowUnparsed(true))
	if err != nil {
		return nil, err
	}
	defer ch.Close()

	// the call sends no input, so nothing races the ack
	sent := make(chan struct{})
	close(sent)
	return awaitOutcome(ctx, ch, progress, sent)
}

// RequestOutcome calls the operation on the default client.
func RequestOutcome(ctx *astral.Context, id *astral.ObjectID, progress func(astral.Object)) (*apphost.SignedCustomRequestResult, error) {
	return Default().RequestOutcome(ctx, id, progress)
}
