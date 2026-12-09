package user

import (
	"io"

	"github.com/astralp2p/astral-go/api/user"
	"github.com/astralp2p/astral-go/astral"
	"github.com/astralp2p/astral-go/astral/channel"
)

// SwarmRequests reads the requests in the target node's SwarmState. The
// target sends three objects for each request, then eos: the entry ID that
// AnswerRequest takes, the request's status, and the stored signed request.
// got runs once for each request, in the target's order. A request of a kind
// this process has no blueprint for arrives as an *astral.UnparsedObject.
//
// The target answers only the callers it lets see the swarm, and the call
// returns its refusal. A stream that ends before its eos, or inside the three
// objects of a request, returns io.ErrUnexpectedEOF, and objects out of that
// order return an *astral.ErrUnexpectedObject.
func (client *Client) SwarmRequests(ctx *astral.Context, got func(id *astral.ObjectID, status user.RequestStatus, request astral.Object)) error {
	ch, err := client.queryCh(ctx, user.OpSwarmRequests, nil, channel.AllowUnparsed(true))
	if err != nil {
		return err
	}
	defer ch.Close()

	var id *astral.ObjectID
	var status *user.RequestStatus
	return ctxErr(ctx, ch.Switch(
		func(v *astral.ObjectID) error {
			if id != nil {
				return astral.NewErrUnexpectedObject(v)
			}
			id = v
			return nil
		},
		func(v *user.RequestStatus) error {
			if id == nil || status != nil {
				return astral.NewErrUnexpectedObject(v)
			}
			status = v
			return nil
		},
		func(*astral.EOS) error {
			if id != nil {
				return io.ErrUnexpectedEOF
			}
			return channel.ErrBreak
		},
		channel.PassErrors,
		func(request astral.Object) error {
			if status == nil {
				return astral.NewErrUnexpectedObject(request)
			}
			got(id, *status, request)
			id, status = nil, nil
			return nil
		},
		channel.FailOnEOF(),
		channel.WithContext(ctx),
	))
}

// SwarmRequests calls the operation on the default client.
func SwarmRequests(ctx *astral.Context, got func(id *astral.ObjectID, status user.RequestStatus, request astral.Object)) error {
	return Default().SwarmRequests(ctx, got)
}
