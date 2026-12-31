package apphost

import (
	"github.com/astralp2p/astral-go/api/apphost"
	"github.com/astralp2p/astral-go/astral"
	"github.com/astralp2p/astral-go/astral/channel"
	"github.com/astralp2p/astral-go/lib/query"
)

// ListGroup returns the app groups of the swarm that match every filter. An empty name or purpose filters nothing, and
// joined keeps only the groups the caller is a member of.
func (client *Client) ListGroup(ctx *astral.Context, name, purpose string, joined bool) (groups []*apphost.AppGroupInfo, err error) {
	args := query.Args{}
	if name != "" {
		args["name"] = name
	}
	if purpose != "" {
		args["purpose"] = purpose
	}
	if joined {
		args["joined"] = joined
	}

	ch, err := client.queryCh(ctx, apphost.MethodListGroup, args)
	if err != nil {
		return nil, err
	}
	defer ch.Close()

	err = ch.Switch(
		channel.Collect(&groups),
		channel.PassErrors,
		channel.BreakOnEOS,
		channel.FailOnEOF(),
		channel.WithContext(ctx),
	)
	return groups, err
}

// ListGroup calls the operation on the default client.
func ListGroup(ctx *astral.Context, name, purpose string, joined bool) ([]*apphost.AppGroupInfo, error) {
	return Default().ListGroup(ctx, name, purpose, joined)
}
