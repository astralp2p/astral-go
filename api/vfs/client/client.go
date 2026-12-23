// Package vfs is the client of the vfs module.
package vfs

import (
	"github.com/astralp2p/astral-go/astral"
	"github.com/astralp2p/astral-go/lib/astrald"
	"github.com/astralp2p/astral-go/lib/query"
)

// Client sends vfs queries to one target. A nil target names the local node.
type Client struct {
	astral   *astrald.Client
	targetID *astral.Identity
	name     string // the VFS name each query sends; empty sends none
}

func New(targetID *astral.Identity, a *astrald.Client) *Client {
	if a == nil {
		a = astrald.Default()
	}
	return &Client{astral: a, targetID: targetID}
}

// WithName returns a copy of the client whose queries name the VFS name. An
// empty name sends no name, so the target acts on the VFS named
// vfs.DefaultName.
func (client *Client) WithName(name string) *Client {
	c := *client
	c.name = name
	return &c
}

// vfsArgs returns the arguments that name the VFS of vfsID and the client's
// name.
func (client *Client) vfsArgs(vfsID *astral.Identity) query.Args {
	args := query.Args{"vfs": vfsID.String()}
	if client.name != "" {
		args["name"] = client.name
	}
	return args
}

// ctxErr returns the error of ctx in place of err when ctx has ended.
//
// why: a read that ends with ctx closes the channel, so it fails as a broken
// transport and hides why.
func ctxErr(ctx *astral.Context, err error) error {
	if err != nil && ctx.Err() != nil {
		return ctx.Err()
	}
	return err
}
