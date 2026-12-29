package vfs

import (
	"github.com/astralp2p/astral-go/api/vfs"
	"github.com/astralp2p/astral-go/astral"
	"github.com/astralp2p/astral-go/astral/channel"
)

// Statfs returns the facts about the VFS of vfsID and the client's name. After
// a change in the VFS, the target computes and stores the new root before it
// answers, so a Statfs after each write slows the writes down.
func (client *Client) Statfs(ctx *astral.Context, vfsID *astral.Identity) (*vfs.Info, error) {
	ch, err := client.astral.WithTarget(client.targetID).QueryChannel(ctx, vfs.MethodStatfs, client.vfsArgs(vfsID))
	if err != nil {
		return nil, err
	}
	defer ch.Close()

	var info *vfs.Info
	err = ch.Switch(channel.Expect(&info), channel.PassErrors, channel.FailOnEOF(), channel.WithContext(ctx))
	return info, ctxErr(ctx, err)
}
