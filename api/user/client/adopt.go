package user

import (
	"github.com/astralp2p/astral-go/api/auth"
	"github.com/astralp2p/astral-go/api/user"
	"github.com/astralp2p/astral-go/astral"
	"github.com/astralp2p/astral-go/lib/query"
)

// Adopt, called on a member node, brings node into the swarm and returns the
// membership node now holds. Join runs on the node that asks to
// enter; Adopt lets a member bring a node in, so the node needs no setup step
// of its own. The member invites node, which then joins through the member.
// Mirrors the astrald op OpAdopt.
//
// The member admits a local query from itself, its appointed manager and the
// user (user.AdoptNodeAction). It issues the Membership with its node key when
// the caller is the node or its manager and the member holds
// ManageSwarmAction. Otherwise the user key issues it: at once when the member
// holds the user key, else once the user answers the join request.
//
// ctx bounds the wait for the answer. A refusal returns as the error, and a
// stream that ends before the membership returns io.ErrUnexpectedEOF.
func (client *Client) Adopt(ctx *astral.Context, node string) (signed *auth.SignedContract, err error) {
	ch, err := client.queryCh(ctx, user.OpAdopt, query.Args{"node": node})
	if err != nil {
		return
	}
	defer ch.Close()

	err = readAnswer(ctx, ch, &signed)
	return
}

// Adopt calls the operation on the default client.
func Adopt(ctx *astral.Context, node string) (*auth.SignedContract, error) {
	return Default().Adopt(ctx, node)
}
