package vfs

import (
	"github.com/astralp2p/astral-go/api/vfs"
	"github.com/astralp2p/astral-go/astral"
	"github.com/astralp2p/astral-go/astral/channel"
)

// Stat returns the entry at path in the VFS of vfsID and the client's name.
// The ID of the entry at "/" changes when anything in the VFS changes.
func (client *Client) Stat(ctx *astral.Context, vfsID *astral.Identity, path string) (*vfs.Entry, error) {
	args := client.vfsArgs(vfsID)
	args["path"] = path

	ch, err := client.astral.WithTarget(client.targetID).QueryChannel(ctx, vfs.MethodStat, args)
	if err != nil {
		return nil, err
	}
	defer ch.Close()

	var entry *vfs.Entry
	err = ch.Switch(channel.Expect(&entry), channel.PassErrors, channel.FailOnEOF(), channel.WithContext(ctx))
	return entry, ctxErr(ctx, err)
}
