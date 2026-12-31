package apphost

import (
	"github.com/astralp2p/astral-go/api/apphost"
	"github.com/astralp2p/astral-go/api/auth"
	"github.com/astralp2p/astral-go/astral"
	"github.com/astralp2p/astral-go/astral/channel"
	"github.com/astralp2p/astral-go/lib/query"
)

// JoinGroup asks the swarm to let the calling app into the app group that has the name and the ID, and waits for the
// outcome while the caller stays connected. An empty name or a nil groupID is left out, but not both. A later call re-attaches to the open request. progress, when not nil, runs for each object the host
// sends before the contract: the request's entry ID, then the answers as they arrive.
//
// It returns the contract that gives the app apphost.AppGroupMemberRole for the group. With no such group it returns
// apphost.ErrAppGroupNotFound, and a member gets apphost.ErrAlreadyAppGroupMember.
func (client *Client) JoinGroup(ctx *astral.Context, name string, groupID *astral.ObjectID, progress func(astral.Object)) (contract *auth.SignedContract, err error) {
	args := query.Args{}
	if name != "" {
		args["name"] = name
	}
	if groupID != nil {
		args["id"] = groupID
	}
	ch, err := client.queryCh(ctx, apphost.MethodJoinGroup, args, channel.AllowUnparsed(true))
	if err != nil {
		return nil, err
	}
	defer ch.Close()

	err = ch.Switch(
		channel.Expect(&contract),
		channel.PassErrors,
		func(obj astral.Object) {
			if progress != nil {
				progress(obj)
			}
		},
		channel.FailOnEOF(),
		channel.WithContext(ctx),
	)

	// why: WithContext ends the read by closing the channel, which reads as an answer cut short, not as the end of ctx.
	if contract == nil && ctx.Err() != nil {
		return nil, ctx.Err()
	}
	return contract, err
}

// JoinGroup calls the operation on the default client.
func JoinGroup(ctx *astral.Context, name string, groupID *astral.ObjectID, progress func(astral.Object)) (*auth.SignedContract, error) {
	return Default().JoinGroup(ctx, name, groupID, progress)
}
