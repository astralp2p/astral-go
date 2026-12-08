package user

import (
	"io"

	"github.com/astralp2p/astral-go/api/user"
	"github.com/astralp2p/astral-go/astral"
	"github.com/astralp2p/astral-go/astral/channel"
)

// ReadSwarmStateEntries reads the entries that ids name from the target
// node's SwarmState, in one batch. got runs once for each answer, in the
// order of ids: with the entry, or with the error the target answered for
// that ID. An entry of a type this process has no blueprint for arrives as an
// *astral.UnparsedObject. ids must hold no nil.
//
// The target answers only the user and the members of its swarm. A refusal
// sent as its only answer reaches got, and the call returns it: a stream the
// target ends before its eos returns the last error it answered, or
// io.ErrUnexpectedEOF.
func (client *Client) ReadSwarmStateEntries(ctx *astral.Context, ids []*astral.ObjectID, got func(entry astral.Object, err error)) error {
	ch, err := client.queryCh(ctx, user.OpReadSwarmStateEntry, nil, channel.AllowUnparsed(true))
	if err != nil {
		return err
	}
	defer ch.Close()

	// why: the target answers an ID before it reads the next one, so a caller
	// that sent every ID before reading would stall on an unbuffered
	// transport, such as an in-process pipe.
	go sendIDs(ch, ids)

	var last error
	var sawEOS bool
	err = ctxErr(ctx, ch.Switch(
		func(e astral.Error) error {
			last = e
			got(nil, e)
			return nil
		},
		func(entry astral.Object) error {
			got(entry, nil)
			return nil
		},
		channel.MarkEOS(&sawEOS),
		channel.WithContext(ctx),
	))
	switch {
	case err != nil:
		return err
	case sawEOS:
		return nil
	case last != nil:
		return last
	}
	return io.ErrUnexpectedEOF
}

// ReadSwarmStateEntries calls the operation on the default client.
func ReadSwarmStateEntries(ctx *astral.Context, ids []*astral.ObjectID, got func(entry astral.Object, err error)) error {
	return Default().ReadSwarmStateEntries(ctx, ids, got)
}

// sendIDs sends ids, then the eos that asks the target to end its answers
// with eos. It stops at the first failed send: the channel is closed.
func sendIDs(ch *channel.Channel, ids []*astral.ObjectID) {
	for _, id := range ids {
		if ch.Send(id) != nil {
			return
		}
	}
	_ = ch.Send(&astral.EOS{})
}
