package apphost

import (
	"fmt"

	"github.com/astralp2p/astral-go/api/apphost"
	"github.com/astralp2p/astral-go/api/auth"
	"github.com/astralp2p/astral-go/astral"
	"github.com/astralp2p/astral-go/astral/channel"
)

// RequestContract asks the target node, the host of the calling app, for a
// contract that gives the app permits, each with its constraints. The host
// answers with a contract it holds for the app that covers the permits, or
// files a contract request in SwarmState and waits for the outcome while the
// caller stays connected. A later call with the same permits re-attaches to
// the same request.
//
// For an action of a type an app registered, the host issues the contract itself
// or refuses, and files no request.
//
// The query carries no arguments: the permits travel on the channel, ended by
// eos. progress, when not nil, runs for each object the host sends before the
// contract, in order, such as the request's entry ID and the answers to the
// request as they arrive. An object of a type this process has no blueprint
// for arrives as an *astral.UnparsedObject.
//
// It returns the contract from the host to the app. A refusal, or an end the
// host sends, such as an expired request, returns as the error, even when the
// host sends it before it reads the permits; an answer that ends without a
// contract returns io.ErrUnexpectedEOF. A nil permit is refused with
// apphost.ErrProtocolError before anything is sent.
func (client *Client) RequestContract(ctx *astral.Context, clauses []*auth.Clause, progress func(astral.Object)) (contract *auth.SignedContract, err error) {
	for _, p := range clauses {
		if p == nil {
			return nil, fmt.Errorf("%w: nil permit", apphost.ErrProtocolError)
		}
	}

	ch, err := client.queryCh(ctx, apphost.MethodRequestContract, nil, channel.AllowUnparsed(true))
	if err != nil {
		return nil, err
	}

	// why: the host may refuse before it reads the permits, such as a caller
	// it does not authorize. A caller that sent every permit before reading
	// would stall on an unbuffered transport, such as an in-process pipe, or
	// lose the refusal to a failed write.
	sent := make(chan struct{})
	go sendClauses(ch, clauses, sent)
	defer func() {
		// note: closing the channel fails a send in progress, so the sender
		// ends.
		_ = ch.Close()
		<-sent
	}()

	err = ch.Switch(
		channel.Expect(&contract),
		channel.PassErrors,
		func(obj astral.Object) {
			if progress != nil {
				progress(obj)
			}
		},
		channel.FailOnEOF(),
		channel.WithContext(ctx),
	)

	// why: WithContext ends the read by closing the channel, which reads as an
	// answer cut short, not as the end of ctx.
	if contract == nil && ctx.Err() != nil {
		return nil, ctx.Err()
	}
	return contract, err
}

// RequestContract calls the operation on the default client.
func RequestContract(ctx *astral.Context, clauses []*auth.Clause, progress func(astral.Object)) (*auth.SignedContract, error) {
	return Default().RequestContract(ctx, clauses, progress)
}

// sendClauses sends permits, then the eos that ends them, and closes done. It
// stops at the first failed send: the channel is closed.
func sendClauses(ch *channel.Channel, clauses []*auth.Clause, done chan<- struct{}) {
	defer close(done)
	for _, p := range clauses {
		if ch.Send(p) != nil {
			return
		}
	}
	_ = ch.Send(&astral.EOS{})
}
