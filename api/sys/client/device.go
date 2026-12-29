package sys

import (
	"github.com/astralp2p/astral-go/api/sys"
	"github.com/astralp2p/astral-go/astral"
	"github.com/astralp2p/astral-go/astral/channel"
)

// Device returns the facts about the device the target node runs on, one object
// per fact: the attachments of the sys offering. A fact of a type this program
// does not know is an *astral.UnparsedObject.
//
// The target answers a caller on its own device alone; see Battery.
func (client *Client) Device(ctx *astral.Context) ([]astral.Object, error) {
	ch, err := client.queryCh(ctx, sys.MethodDevice, nil, channel.AllowUnparsed(true))
	if err != nil {
		return nil, err
	}
	defer ch.Close()

	var facts []astral.Object
	// why Collect last: it takes any object, and the handlers of the eos and of an
	// error must come before it.
	err = ctxErr(ctx, ch.Switch(channel.BreakOnEOS, channel.PassErrors, channel.Collect(&facts), channel.FailOnEOF(), channel.WithContext(ctx)))
	if err != nil {
		return nil, err
	}
	return facts, nil
}

// Device calls the operation on the default client.
func Device(ctx *astral.Context) ([]astral.Object, error) {
	return Default().Device(ctx)
}
