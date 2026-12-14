package user

import (
	"github.com/astralp2p/astral-go/api/user"
	"github.com/astralp2p/astral-go/astral"
	"github.com/astralp2p/astral-go/astral/channel"
	"github.com/astralp2p/astral-go/lib/query"
	"github.com/astralp2p/astral-go/sig"
)

// FollowSwarmState streams a *user.SwarmStateRef for each entry in the target
// node's SwarmState; the error pointer is valid only after the channel closes.
// The target sends the name "<kind>/<id>" of each entry it holds as an
// astral.String16, then eos. With follow, a nil ref marks that eos, and the refs
// of the entries the target adds later follow until ctx ends or the target ends
// the stream. A query that fails yields a channel that is already closed, with
// the error set.
//
// The target answers only the user and the members of its swarm, and refuses
// others. The stream ends cleanly at an eos: the first without follow, the
// second with it. A name that user.ParseSwarmStateRef refuses ends the stream
// with its error. A stream that ends otherwise sets io.ErrUnexpectedEOF, or the
// error of ctx once ctx ends.
func (client *Client) FollowSwarmState(ctx *astral.Context, follow bool) (<-chan *user.SwarmStateRef, *error) {
	out := make(chan *user.SwarmStateRef)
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
			func(name *astral.String16) error {
				ref, err := user.ParseSwarmStateRef(name.String())
				if err != nil {
					return err
				}
				return sig.Send(ctx, out, ref)
			},
			onEOS,
			channel.PassErrors,
			channel.FailOnEOF(),
			channel.WithContext(ctx),
		))
	}()

	return out, errPtr
}

// FollowSwarmState calls the operation on the default client.
func FollowSwarmState(ctx *astral.Context, follow bool) (<-chan *user.SwarmStateRef, *error) {
	return Default().FollowSwarmState(ctx, follow)
}
