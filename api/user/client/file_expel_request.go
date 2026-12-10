package user

import (
	"github.com/astralp2p/astral-go/api/user"
	"github.com/astralp2p/astral-go/astral"
	"github.com/astralp2p/astral-go/astral/channel"
	"github.com/astralp2p/astral-go/lib/query"
)

// FileExpelRequest asks the target, a member of a swarm, to file in SwarmState
// a request, signed by the target, to expel nodeID, and waits for the outcome
// while the caller stays connected. A later call for the same node re-attaches
// to the request still open.
//
// got runs for each object the target sends, in order: the request's entry ID
// as an *astral.ObjectID, the answers to the request as they arrive, a
// *user.SignedApproval or a *user.SignedDecline, and last the
// *user.SignedExpulsion that answers the request. An object of a type this
// process has no blueprint for arrives as an *astral.UnparsedObject.
//
// The call ends with nil at the target's eos. It returns an error that got
// returns, and an end the target sends, such as a refusal or an expired
// request. A stream that ends before its eos returns io.ErrUnexpectedEOF.
func (client *Client) FileExpelRequest(ctx *astral.Context, nodeID *astral.Identity, got func(astral.Object) error) error {
	ch, err := client.queryCh(ctx, user.OpFileExpelRequest, query.Args{"identity": nodeID.String()}, channel.AllowUnparsed(true))
	if err != nil {
		return err
	}
	defer ch.Close()

	return ctxErr(ctx, ch.Switch(
		channel.BreakOnEOS,
		channel.PassErrors,
		got,
		channel.FailOnEOF(),
		channel.WithContext(ctx),
	))
}

// FileExpelRequest calls the operation on the default client.
func FileExpelRequest(ctx *astral.Context, nodeID *astral.Identity, got func(astral.Object) error) error {
	return Default().FileExpelRequest(ctx, nodeID, got)
}
