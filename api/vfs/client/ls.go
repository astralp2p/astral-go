package vfs

import (
	"github.com/astralp2p/astral-go/api/vfs"
	"github.com/astralp2p/astral-go/astral"
	"github.com/astralp2p/astral-go/astral/channel"
)

// Ls returns the entries of the folder at path in the VFS of vfsID and the
// client's name, in the order the target sends them. A stream that ends
// before its eos returns an error and no entries.
func (client *Client) Ls(ctx *astral.Context, vfsID *astral.Identity, path string) ([]*vfs.Entry, error) {
	args := client.vfsArgs(vfsID)
	args["path"] = path

	ch, err := client.astral.WithTarget(client.targetID).QueryChannel(ctx, vfs.MethodLs, args)
	if err != nil {
		return nil, err
	}
	defer ch.Close()

	var entries []*vfs.Entry
	err = ch.Switch(
		channel.Collect(&entries),
		channel.BreakOnEOS,
		channel.PassErrors,
		channel.FailOnEOF(),
		channel.WithContext(ctx),
	)
	if err != nil {
		return nil, ctxErr(ctx, err)
	}
	return entries, nil
}
