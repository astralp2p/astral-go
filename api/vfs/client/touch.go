package vfs

import (
	"github.com/astralp2p/astral-go/api/vfs"
	"github.com/astralp2p/astral-go/astral"
	"github.com/astralp2p/astral-go/astral/channel"
)

// Touch sets the modification time of the entry at path in the VFS of vfsID
// and the client's name to the target's time, and returns the entry. It
// creates nothing: a missing entry returns the error vfs.ErrNotFound.
func (client *Client) Touch(ctx *astral.Context, vfsID *astral.Identity, path string) (*vfs.Entry, error) {
	args := client.vfsArgs(vfsID)
	args["path"] = path

	ch, err := client.astral.WithTarget(client.targetID).QueryChannel(ctx, vfs.MethodTouch, args)
	if err != nil {
		return nil, err
	}
	defer ch.Close()

	var entry *vfs.Entry
	err = ch.Switch(channel.Expect(&entry), channel.PassErrors, channel.FailOnEOF(), channel.WithContext(ctx))
	return entry, ctxErr(ctx, err)
}
