package vfs

import (
	"github.com/astralp2p/astral-go/api/vfs"
	"github.com/astralp2p/astral-go/astral"
	"github.com/astralp2p/astral-go/astral/channel"
)

// Move moves or renames the entry at from to the path to, in the VFS of vfsID
// and the client's name, and returns the moved entry. It creates the missing
// parents of to, and the entry keeps its modification time.
func (client *Client) Move(ctx *astral.Context, vfsID *astral.Identity, from, to string) (*vfs.Entry, error) {
	args := client.vfsArgs(vfsID)
	args["from"], args["to"] = from, to

	ch, err := client.astral.WithTarget(client.targetID).QueryChannel(ctx, vfs.MethodMove, args)
	if err != nil {
		return nil, err
	}
	defer ch.Close()

	var entry *vfs.Entry
	err = ch.Switch(channel.Expect(&entry), channel.PassErrors, channel.FailOnEOF(), channel.WithContext(ctx))
	return entry, ctxErr(ctx, err)
}
