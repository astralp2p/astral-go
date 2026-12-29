package sys

import (
	"github.com/astralp2p/astral-go/api/sys"
	"github.com/astralp2p/astral-go/astral"
	"github.com/astralp2p/astral-go/astral/channel"
)

// Battery returns the battery of the device the target node runs on. A device
// without a battery answers sys.ErrNoBattery.
//
// The target answers a caller on its own device alone. The battery of another
// node of the swarm is in the offering of the service sys.Service.
func (client *Client) Battery(ctx *astral.Context) (battery *sys.Battery, err error) {
	ch, err := client.queryCh(ctx, sys.MethodBattery, nil)
	if err != nil {
		return nil, err
	}
	defer ch.Close()

	err = ctxErr(ctx, ch.Switch(channel.Expect(&battery), channel.PassErrors, channel.FailOnEOF(), channel.WithContext(ctx)))
	if err != nil {
		return nil, err
	}
	return battery, nil
}

// Battery calls the operation on the default client.
func Battery(ctx *astral.Context) (*sys.Battery, error) {
	return Default().Battery(ctx)
}
