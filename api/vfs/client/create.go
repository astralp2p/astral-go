package vfs

import (
	"github.com/astralp2p/astral-go/api/vfs"
	"github.com/astralp2p/astral-go/astral"
	"github.com/astralp2p/astral-go/astral/channel"
)

// Create creates the VFS of vfsID and the client's name on the target. A VFS
// that exists stays as it is.
func (client *Client) Create(ctx *astral.Context, vfsID *astral.Identity) error {
	ch, err := client.astral.WithTarget(client.targetID).QueryChannel(ctx, vfs.MethodCreate, client.vfsArgs(vfsID))
	if err != nil {
		return err
	}
	defer ch.Close()

	err = ch.Switch(channel.ExpectAck, channel.PassErrors, channel.FailOnEOF(), channel.WithContext(ctx))
	return ctxErr(ctx, err)
}
