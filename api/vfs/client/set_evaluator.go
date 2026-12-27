package vfs

import (
	"github.com/astralp2p/astral-go/api/vfs"
	"github.com/astralp2p/astral-go/astral"
	"github.com/astralp2p/astral-go/astral/channel"
	"github.com/astralp2p/astral-go/lib/query"
)

// SetEvaluator names the evaluator of the identity vfsID on the target. An
// empty endpoint clears it. It sends no name, whatever the client's name,
// because an identity has one evaluator for all its VFSes.
func (client *Client) SetEvaluator(ctx *astral.Context, vfsID *astral.Identity, endpoint string) error {
	args := query.Args{"vfs": vfsID.String(), "endpoint": endpoint}

	ch, err := client.astral.WithTarget(client.targetID).QueryChannel(ctx, vfs.MethodSetEvaluator, args)
	if err != nil {
		return err
	}
	defer ch.Close()

	err = ch.Switch(channel.ExpectAck, channel.PassErrors, channel.FailOnEOF(), channel.WithContext(ctx))
	return ctxErr(ctx, err)
}
