package user

import (
	"github.com/astralp2p/astral-go/api/auth"
	"github.com/astralp2p/astral-go/api/user"
	"github.com/astralp2p/astral-go/astral"
	"github.com/astralp2p/astral-go/astral/channel"
	"github.com/astralp2p/astral-go/lib/query"
)

// Adopt, called on a member node, brings node into the swarm at tier and
// returns the membership node now holds. Join runs on the node that asks to
// enter; Adopt lets a member bring a node in, so the node needs no setup step
// of its own. The member invites node, which then joins through the member.
// Mirrors the astrald op OpAdopt.
//
// ctx bounds the wait for the answer. A refusal returns as the error, and a
// stream that ends before the membership returns io.ErrUnexpectedEOF.
func (client *Client) Adopt(ctx *astral.Context, node string, tier user.Tier) (signed *auth.SignedContract, err error) {
	ch, err := client.queryCh(ctx, user.OpAdopt, query.Args{"node": node, "tier": tier})
	if err != nil {
		return
	}
	defer ch.Close()

	err = ctxErr(ctx, ch.Switch(channel.Expect(&signed), channel.PassErrors, channel.FailOnEOF(), channel.WithContext(ctx)))
	return
}

// Adopt calls the operation on the default client.
func Adopt(ctx *astral.Context, node string, tier user.Tier) (*auth.SignedContract, error) {
	return Default().Adopt(ctx, node, tier)
}
