package user

import (
	"github.com/astralp2p/astral-go/api/user"
	"github.com/astralp2p/astral-go/astral"
	"github.com/astralp2p/astral-go/astral/channel"
	"github.com/astralp2p/astral-go/lib/query"
)

// Introduce asks the target node to link to node and sync SwarmState with it,
// in both directions at once. Each node admits the other's membership through
// SwarmState, by signature and anchor, so their rosters list each other. The
// target pushes no contract. The call blocks until the target answers; the
// answer is an ack, and a stream that ends before the ack returns
// io.ErrUnexpectedEOF. Mirrors the astrald op OpIntroduce.
//
// The target refuses a query of network origin, refuses without an active
// contract with user.ErrNoActiveContract, refuses node naming the target or its
// user with user.ErrIntroduceSelf, refuses an expelled node with
// user.ErrExpelled, and refuses a caller without user.AdminSwarmAction over
// node with auth.ErrNotPermitted.
func (client *Client) Introduce(ctx *astral.Context, node *astral.Identity) (err error) {
	ch, err := client.queryCh(ctx, user.OpIntroduce, query.Args{"identity": node})
	if err != nil {
		return
	}
	defer ch.Close()

	return ctxErr(ctx, ch.Switch(channel.ExpectAck, channel.PassErrors, channel.FailOnEOF(), channel.WithContext(ctx)))
}

// Introduce calls the operation on the default client.
func Introduce(ctx *astral.Context, node *astral.Identity) error {
	return Default().Introduce(ctx, node)
}
