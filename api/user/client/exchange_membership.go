package user

import (
	"github.com/astralp2p/astral-go/api/auth"
	"github.com/astralp2p/astral-go/api/user"
	"github.com/astralp2p/astral-go/astral"
)

// ExchangeMembership sends m, the calling node's Membership, to the target, a
// member of the same swarm, and returns the target's Membership. The target
// adds m to its SwarmState, which admits it by its signatures and its anchor
// as every entry, then authorizes the caller under SeeSwarm and answers its
// own Membership. Two members that no member links hold none of each other's
// Membership, so each would refuse the other's follow; user.introduce runs this
// exchange first. No contract is pushed.
//
// A refusal returns as the error: a caller that is no member of the target's
// swarm once m is added, such as one whose m belongs to another swarm, gets
// auth.ErrNotPermitted. A stream that ends before the answer returns
// io.ErrUnexpectedEOF.
func (client *Client) ExchangeMembership(ctx *astral.Context, m *auth.SignedContract) (theirs *auth.SignedContract, err error) {
	ch, err := client.queryCh(ctx, user.OpExchangeMembership, nil)
	if err != nil {
		return
	}
	defer ch.Close()

	if err = ch.Send(m); err != nil {
		return
	}

	err = readAnswer(ctx, ch, &theirs)
	return
}

// ExchangeMembership calls the operation on the default client.
func ExchangeMembership(ctx *astral.Context, m *auth.SignedContract) (*auth.SignedContract, error) {
	return Default().ExchangeMembership(ctx, m)
}
