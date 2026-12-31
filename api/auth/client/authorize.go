package auth

import (
	"errors"

	"github.com/astralp2p/astral-go/api/auth"
	"github.com/astralp2p/astral-go/astral"
	"github.com/astralp2p/astral-go/astral/channel"
)

// Authorize asks the node whether the actor of action may take it. A refusal is false with a nil error; any other
// error is a question the node did not answer.
//
// note: the node answers a caller that may not ask with the same refusal.
func (c *Client) Authorize(ctx *astral.Context, action astral.Object) (bool, error) {
	ch, err := c.queryCh(ctx, auth.MethodAuthorize, nil)
	if err != nil {
		return false, err
	}
	defer ch.Close()

	if err = ch.Send(action); err != nil {
		return false, err
	}

	err = ch.Switch(channel.ExpectAck, channel.PassErrors)
	if errors.Is(err, auth.ErrNotPermitted) {
		return false, nil
	}
	return err == nil, err
}

func Authorize(ctx *astral.Context, action astral.Object) (bool, error) {
	return Default().Authorize(ctx, action)
}
