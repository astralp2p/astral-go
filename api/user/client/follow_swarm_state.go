package user

import (
	"github.com/astralp2p/astral-go/api/user"
	"github.com/astralp2p/astral-go/astral"
	"github.com/astralp2p/astral-go/astral/channel"
	"github.com/astralp2p/astral-go/lib/query"
	"github.com/astralp2p/astral-go/sig"
)

// FollowSwarmState streams the IDs of the entries in the target node's
// SwarmState; the error pointer is valid only after the channel closes. The
// target sends the IDs of the entries it holds, then eos. With follow, a nil ID
// marks that eos, and the IDs of the entries the target adds later follow until
// ctx ends or the target ends the stream. A query that fails yields a channel
// that is already closed, with the error set.
//
// The target answers only the user and the members of its swarm, and refuses
// others. The stream ends cleanly at an eos: the first without follow, the
// second with it. A stream that ends otherwise sets io.ErrUnexpectedEOF, or
// the error of ctx once ctx ends.
func (client *Client) FollowSwarmState(ctx *astral.Context, follow bool) (<-chan *astral.ObjectID, *error) {
	out := make(chan *astral.ObjectID)
	errPtr := new(error)

	ch, err := client.queryCh(ctx, user.OpFollowSwarmState, query.Args{"follow": follow})
	if err != nil {
		// why: a range over a nil channel blocks forever, and a caller ranges
		// before it reads the error.
		close(out)
		*errPtr = err
		return out, errPtr
	}

	var live bool
	onEOS := func(*astral.EOS) error {
		if !follow || live {
			return channel.ErrBreak
		}
		live = true
		return sig.Send(ctx, out, nil)
	}

	go func() {
		defer close(out)
		defer ch.Close()

		*errPtr = ctxErr(ctx, ch.Switch(
			func(id *astral.ObjectID) error { return sig.Send(ctx, out, id) },
			onEOS,
			channel.PassErrors,
			channel.FailOnEOF(),
			channel.WithContext(ctx),
		))
	}()

	return out, errPtr
}

// FollowSwarmState calls the operation on the default client.
func FollowSwarmState(ctx *astral.Context, follow bool) (<-chan *astral.ObjectID, *error) {
	return Default().FollowSwarmState(ctx, follow)
}
