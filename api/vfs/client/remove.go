package vfs

import (
	"github.com/astralp2p/astral-go/api/vfs"
	"github.com/astralp2p/astral-go/astral"
	"github.com/astralp2p/astral-go/astral/channel"
)

// Remove removes the entry at path in the VFS of vfsID and the client's name.
// A folder with entries needs recursive.
func (client *Client) Remove(ctx *astral.Context, vfsID *astral.Identity, path string, recursive bool) error {
	args := client.vfsArgs(vfsID)
	args["path"], args["recursive"] = path, recursive

	ch, err := client.astral.WithTarget(client.targetID).QueryChannel(ctx, vfs.MethodRemove, args)
	if err != nil {
		return err
	}
	defer ch.Close()

	err = ch.Switch(channel.ExpectAck, channel.PassErrors, channel.FailOnEOF(), channel.WithContext(ctx))
	return ctxErr(ctx, err)
}
