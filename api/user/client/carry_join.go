package user

import (
	"github.com/astralp2p/astral-go/api/user"
	"github.com/astralp2p/astral-go/astral"
	"github.com/astralp2p/astral-go/astral/channel"
)

// CarryJoin asks the target, a member of a swarm, to carry the calling node
// into the swarm. The target files the join request and the membership
// proposal, and waits for the outcome while the caller stays connected. The
// user answers the proposal, or the target signs it as issuer when the target
// holds ManageSwarmAction and its node or appointed manager started the join
// with a local user.adopt. A later call re-attaches to the same request.
//
// got runs for each object the target sends, in order: the target's chain,
// root first, ending with the target's own membership; the request; the
// proposal while the target still needs the joiner's signature on it; the
// answers to the request as they arrive; and last the joiner's membership. A
// target whose membership the user issued, and which does not issue the
// joiner's, sends its own membership alone as its chain. Otherwise the chain
// holds each node-issued link with its issuer's membership and ManageSwarm
// contract, then the target's ManageSwarm contract when the target issues the
// joiner's membership. The joiner verifies each link and takes the user from
// the root issuer.
//
// A reply that got returns goes back to the target, which reads it before it
// sends more: the joiner replies to the proposal with its signature. An object
// of a type this process has no blueprint for arrives as an
// *astral.UnparsedObject.
//
// The call ends with nil at the target's eos. It returns an error that got
// returns, and an end the target sends, such as a refusal or an expired
// request. A stream that ends before its eos returns io.ErrUnexpectedEOF.
func (client *Client) CarryJoin(ctx *astral.Context, got func(astral.Object) (reply astral.Object, err error)) error {
	ch, err := client.queryCh(ctx, user.OpCarryJoin, nil, channel.AllowUnparsed(true))
	if err != nil {
		return err
	}
	defer ch.Close()

	return ctxErr(ctx, ch.Switch(
		channel.BreakOnEOS,
		channel.PassErrors,
		func(obj astral.Object) error {
			reply, err := got(obj)
			if err != nil || reply == nil {
				return err
			}
			return ch.Send(reply)
		},
		channel.FailOnEOF(),
		channel.WithContext(ctx),
	))
}

// CarryJoin calls the operation on the default client.
func CarryJoin(ctx *astral.Context, got func(astral.Object) (reply astral.Object, err error)) error {
	return Default().CarryJoin(ctx, got)
}
