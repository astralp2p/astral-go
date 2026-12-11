package user

import (
	"github.com/astralp2p/astral-go/api/user"
	"github.com/astralp2p/astral-go/astral"
	"github.com/astralp2p/astral-go/astral/channel"
	"github.com/astralp2p/astral-go/lib/query"
)

// Expel asks the target user node to permanently ban nodeID from the swarm and
// returns the signed ban. A stream that ends before the ban returns
// io.ErrUnexpectedEOF.
func (client *Client) Expel(ctx *astral.Context, nodeID *astral.Identity) (signed *user.SignedExpulsion, err error) {
	ch, err := client.queryCh(ctx, user.OpExpel, query.Args{"identity": nodeID.String()})
	if err != nil {
		return
	}
	defer ch.Close()

	err = ctxErr(ctx, ch.Switch(channel.Expect(&signed), channel.PassErrors, channel.FailOnEOF(), channel.WithContext(ctx)))
	return
}
