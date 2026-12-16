// Package vfs is the client of the vfs module.
package vfs

import (
	"github.com/astralp2p/astral-go/astral"
	"github.com/astralp2p/astral-go/lib/astrald"
)

// Client sends vfs queries to one target. A nil target names the local node.
type Client struct {
	astral   *astrald.Client
	targetID *astral.Identity
}

func New(targetID *astral.Identity, a *astrald.Client) *Client {
	if a == nil {
		a = astrald.Default()
	}
	return &Client{astral: a, targetID: targetID}
}
