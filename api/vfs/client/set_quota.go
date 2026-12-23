package vfs

import (
	"github.com/astralp2p/astral-go/api/vfs"
	"github.com/astralp2p/astral-go/astral"
	"github.com/astralp2p/astral-go/astral/channel"
	"github.com/astralp2p/astral-go/lib/query"
)

// Limits are the limits of one identity, which cover all its VFSes
// together. A nil field is not sent, so the node leaves that limit as it is;
// a limit the node never set follows its configured value. A value of 0 means
// no limit.
type Limits struct {
	Bytes  *uint64
	Inodes *uint64
	VFSes  *uint64
}

// SetQuota sets the limits of the identity vfsID on the target. It sends no
// name, whatever the client's name, because the limits belong to the
// identity and not to one VFS.
func (client *Client) SetQuota(ctx *astral.Context, vfsID *astral.Identity, limits Limits) error {
	args := query.Args{"vfs": vfsID.String()}
	if limits.Bytes != nil {
		args["bytes"] = *limits.Bytes
	}
	if limits.Inodes != nil {
		args["inodes"] = *limits.Inodes
	}
	if limits.VFSes != nil {
		args["vfses"] = *limits.VFSes
	}

	ch, err := client.astral.WithTarget(client.targetID).QueryChannel(ctx, vfs.MethodSetQuota, args)
	if err != nil {
		return err
	}
	defer ch.Close()

	var ack *astral.Ack
	return ch.Switch(channel.Expect(&ack), channel.PassErrors)
}
