package user

import (
	"github.com/astralp2p/astral-go/api/auth"
	"github.com/astralp2p/astral-go/api/user"
	"github.com/astralp2p/astral-go/astral"
	"github.com/astralp2p/astral-go/lib/query"
)

// Join makes the unclaimed target node ask node, a member of a swarm, to carry
// it into the swarm, and returns the membership the target now holds as its
// active contract. Mirrors the astrald op OpJoin.
//
// powers is the comma list of management powers the target asks for, by word
// (see user.ParsePowers): "manage_swarm", "manage_user_data". It goes in the
// "powers" argument as is; the empty list asks for the membership alone. The
// membership the user key issues carries a permit for each power.
//
// The target waits until the user answers the join request or the request
// expires, so ctx bounds that wait. A later call re-attaches to the same
// request while it is open.
//
// The target admits a local query and an invitation: a query that arrives
// over a link from the node that node names, which Adopt sends. It refuses a
// query of any other origin, a caller that may not claim it, a target that
// already holds a membership, and a node that does not resolve or names the
// target; the call returns the refusal. A stream that ends before the
// membership returns io.ErrUnexpectedEOF.
func (client *Client) Join(ctx *astral.Context, node string, powers string) (signed *auth.SignedContract, err error) {
	ch, err := client.queryCh(ctx, user.OpJoin, query.Args{"node": node, "powers": powers})
	if err != nil {
		return
	}
	defer ch.Close()

	err = readAnswer(ctx, ch, &signed)
	return
}

// Join calls the operation on the default client.
func Join(ctx *astral.Context, node string, powers string) (*auth.SignedContract, error) {
	return Default().Join(ctx, node, powers)
}
