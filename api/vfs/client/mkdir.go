package vfs

import (
	"github.com/astralp2p/astral-go/api/vfs"
	"github.com/astralp2p/astral-go/astral"
	"github.com/astralp2p/astral-go/astral/channel"
)

// Mkdir creates the folder at path in the VFS of vfsID and the client's name,
// with its missing parents. A folder that exists stays as it is; a file at
// path returns the error vfs.ErrAlreadyExists.
func (client *Client) Mkdir(ctx *astral.Context, vfsID *astral.Identity, path string) error {
	args := client.vfsArgs(vfsID)
	args["path"] = path

	ch, err := client.astral.WithTarget(client.targetID).QueryChannel(ctx, vfs.MethodMkdir, args)
	if err != nil {
		return err
	}
	defer ch.Close()

	err = ch.Switch(channel.ExpectAck, channel.PassErrors, channel.FailOnEOF(), channel.WithContext(ctx))
	return ctxErr(ctx, err)
}
