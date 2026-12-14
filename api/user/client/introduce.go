package user

import (
	"github.com/astralp2p/astral-go/api/user"
	"github.com/astralp2p/astral-go/astral"
	"github.com/astralp2p/astral-go/astral/channel"
	"github.com/astralp2p/astral-go/lib/query"
)

// Introduce asks the target node to meet node, another member of its swarm,
// through SwarmState. The target calls user.exchange_membership on node: it
// sends its Membership, which node admits by its signatures and its anchor,
// and adds the Membership node answers to its own SwarmState. The target then
// follows the set of node and acks once it counts node as a member. The target
// pushes no contract. Mirrors the astrald op OpIntroduce.
//
// The call blocks until the target answers. The target bounds the route, the
// exchange and the wait for the membership of node by 30 seconds; a wait that
// runs out answers with an error that starts with "wait for the membership
// of". A stream that ends before the ack returns io.ErrUnexpectedEOF.
//
// The target refuses a query of network origin. It refuses without an active
// contract with user.ErrNoActiveContract, and with an expired one with
// auth.ErrContractExpired. It refuses a node that does not resolve with
// dir.ErrUnknownIdentity, the zero identity with astral.ErrZeroIdentity, node
// naming the target or its user with user.ErrIntroduceSelf, and an expelled
// node with user.ErrExpelled. It refuses a banned caller, and a caller without
// user.AdminSwarmAction over node, with auth.ErrNotPermitted.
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
