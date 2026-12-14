package apphost

import (
	"github.com/astralp2p/astral-go/api/apphost"
	"github.com/astralp2p/astral-go/astral"
	"github.com/astralp2p/astral-go/lib/query"
)

// WithdrawHostedApp takes back, on the target node, its hosted_app contract to
// identity, an app or a mailbox identity, named by identity or alias. The
// node answers an ack once the contract is withdrawn. A refusal, or "hosted_app
// contract not found" when the node holds no such contract to identity,
// returns as the error.
//
// The withdrawal holds on the target alone, and the op is local: a query
// arriving over a link is refused.
func (client *Client) WithdrawHostedApp(ctx *astral.Context, identity string) error {
	ch, err := client.queryCh(ctx, apphost.MethodWithdrawHostedApp, query.Args{"identity": identity})
	if err != nil {
		return err
	}
	defer ch.Close()

	return expectAck(ctx, ch)
}

// WithdrawHostedApp calls the operation on the default client.
func WithdrawHostedApp(ctx *astral.Context, identity string) error {
	return Default().WithdrawHostedApp(ctx, identity)
}
