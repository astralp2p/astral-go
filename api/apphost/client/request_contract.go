package apphost

import (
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
// the same request. permits must hold no nil.
//
// The query carries no arguments: the permits travel on the channel, ended by
// eos. progress, when not nil, runs for each object the host sends before the
// contract, in order, such as the request's entry ID and the answers to the
// request as they arrive. An object of a type this process has no blueprint
// for arrives as an *astral.UnparsedObject.
//
// It returns the contract from the host to the app. A refusal, or an end the
// host sends, such as an expired request, returns as the error; an answer that
// ends without a contract returns io.ErrUnexpectedEOF.
func (client *Client) RequestContract(ctx *astral.Context, permits []*auth.Permit, progress func(astral.Object)) (contract *auth.SignedContract, err error) {
	ch, err := client.queryCh(ctx, apphost.MethodRequestContract, nil, channel.AllowUnparsed(true))
	if err != nil {
		return nil, err
	}
	defer ch.Close()

	for _, p := range permits {
		if err = ch.Send(p); err != nil {
			return nil, err
		}
	}
	if err = ch.Send(&astral.EOS{}); err != nil {
		return nil, err
	}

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
func RequestContract(ctx *astral.Context, permits []*auth.Permit, progress func(astral.Object)) (*auth.SignedContract, error) {
	return Default().RequestContract(ctx, permits, progress)
}
