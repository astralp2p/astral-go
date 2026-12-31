package apphost

import (
	"github.com/astralp2p/astral-go/api/apphost"
	"github.com/astralp2p/astral-go/astral"
	"github.com/astralp2p/astral-go/astral/channel"
	"github.com/astralp2p/astral-go/lib/query"
)

// CreateGroup creates an app group in the swarm of the target node, the host of the calling app, and returns its ID.
// The app is the first member. A name that a group of the swarm has returns apphost.ErrAppGroupExists.
func (client *Client) CreateGroup(ctx *astral.Context, name, purpose string) (id *astral.ObjectID, err error) {
	ch, err := client.queryCh(ctx, apphost.MethodCreateGroup, query.Args{"name": name, "purpose": purpose})
	if err != nil {
		return nil, err
	}
	defer ch.Close()

	err = ch.Switch(channel.Expect(&id), channel.PassErrors, channel.FailOnEOF(), channel.WithContext(ctx))
	return id, err
}

// CreateGroup calls the operation on the default client.
func CreateGroup(ctx *astral.Context, name, purpose string) (*astral.ObjectID, error) {
	return Default().CreateGroup(ctx, name, purpose)
}
