package services

import (
	"context"
	"errors"
	"io"

	"github.com/astralp2p/astral-go/api/services"
	"github.com/astralp2p/astral-go/astral"
	"github.com/astralp2p/astral-go/astral/channel"
	"github.com/astralp2p/astral-go/lib/astrald"
	"github.com/astralp2p/astral-go/lib/query"
)

// ErrStreamEnded reports a discovery stream that closed without a terminal
// error: before the initial boundary, or at any point while following.
var ErrStreamEnded = errors.New("discovery stream ended")

type Client struct {
	astral   *astrald.Client
	targetID *astral.Identity
}

func New(targetID *astral.Identity, astral *astrald.Client) *Client {
	if astral == nil {
		astral = astrald.Default()
	}
	return &Client{astral: astral, targetID: targetID}
}

var defaultClient *Client

func Default() *Client {
	if defaultClient == nil {
		defaultClient = New(nil, astrald.Default())
	}
	return defaultClient
}

// Event is one item of a discovery stream. Exactly one of Update, Removed,
// NotGranted, Initial and Err is set.
//
// Update.Info holds an object of a type this program has no blueprint for as
// an *astral.UnparsedObject, which cannot be written as JSON.
type Event struct {
	Update       *services.Update        // one complete offering
	Open         *bool                   // with Update on a tagged stream: the provider's visibility
	Removed      []*services.OfferingKey // shown offerings that left the caller's view
	RemovedCause services.RemovalCause   // with Removed: why the node retracted them; zero on a FollowReconnecting difference no node sent
	NotGranted   []string                // requested services the caller holds no permit for, sent first
	Initial      *InitialOutcome         // the end of the initial attempt, sent once
	Err          error                   // terminal; the channel closes after it
}

// InitialOutcome reports whether the initial attempt completed. Incomplete
// names requested services whose initial work did not resolve.
type InitialOutcome struct {
	Complete   bool
	Incomplete []string
}

// ErrFollowWithoutNames reports a follow that names no service.
var ErrFollowWithoutNames = errors.New("follow requires service names")

// Discover evaluates names for the caller on the target node and streams the
// offerings the caller may see. No names discovers every advertised service
// and cannot follow. Without follow the stream ends after the Initial event;
// with follow it continues until ctx ends or the node closes it.
func (client *Client) Discover(ctx *astral.Context, names []string, follow bool) (<-chan Event, error) {
	return client.discover(ctx, names, follow, query.Args{})
}

// DiscoverIn is Discover with an explicit reach. ReachSwarm makes the target
// node carry the discovery to its local swarm in the caller's name.
func (client *Client) DiscoverIn(ctx *astral.Context, reach services.Reach, names []string, follow bool) (<-chan Event, error) {
	return client.discover(ctx, names, follow, query.Args{"reach": string(reach)})
}

// DiscoverFor is Discover sent by a node carrying an app's discovery to a
// swarm member: the member evaluates its providers for app.
func (client *Client) DiscoverFor(ctx *astral.Context, app *astral.Identity, names []string, follow bool) (<-chan Event, error) {
	return client.discover(ctx, names, follow, query.Args{"for": app.String()})
}

// DiscoverForTagged is DiscoverFor asking the member to tag each offering with
// its provider's visibility: every Update event carries Open. A member that
// predates visibility ignores the argument and sends Update events without Open.
func (client *Client) DiscoverForTagged(ctx *astral.Context, app *astral.Identity, names []string, follow bool) (<-chan Event, error) {
	return client.discover(ctx, names, follow, query.Args{"for": app.String(), "tagged": true})
}

func (client *Client) discover(ctx *astral.Context, names []string, follow bool, args query.Args) (<-chan Event, error) {
	if len(names) == 0 && follow {
		return nil, ErrFollowWithoutNames
	}
	if len(names) > 0 {
		list := services.JoinNames(names)
		if _, err := services.ParseNames(list); err != nil {
			return nil, err
		}
		args["services"] = list
	}
	args["follow"] = follow
	ch, err := client.queryCh(ctx, services.MethodDiscover, args, channel.AllowUnparsed(true))
	if err != nil {
		return nil, err
	}

	out := make(chan Event)
	go readDiscovery(ctx, ch, follow, out)
	return out, nil
}

// Discover runs Discover on the default client.
func Discover(ctx *astral.Context, names []string, follow bool) (<-chan Event, error) {
	return Default().Discover(ctx, names, follow)
}

// DiscoverIn runs DiscoverIn on the default client.
func DiscoverIn(ctx *astral.Context, reach services.Reach, names []string, follow bool) (<-chan Event, error) {
	return Default().DiscoverIn(ctx, reach, names, follow)
}

func readDiscovery(ctx *astral.Context, ch *channel.Channel, follow bool, out chan<- Event) {
	defer close(out)
	defer ch.Close()

	// why: Receive does not watch ctx, and a follow can stay idle for as long
	// as nothing changes, so the end of ctx closes the channel to end the read.
	defer context.AfterFunc(ctx, func() { _ = ch.Close() })()

	r := discoveryReader{follow: follow}
	err := ch.Collect(func(o astral.Object) error {
		ev, stop, err := r.read(o)
		if err != nil {
			return err
		}
		if ev != nil {
			select {
			case out <- *ev:
			case <-ctx.Done():
				return ctx.Err()
			}
		}
		if stop {
			return io.EOF
		}
		return nil
	})

	switch {
	case errors.Is(err, io.EOF) && r.boundary && !follow:
		return
	case ctx.Err() != nil:
		// why: a read ended by closing the channel reads as EOF or as the
		// transport's close error, which would hide that the caller ended it.
		err = ctx.Err()
	case err == nil:
		err = ErrStreamEnded
	}
	select {
	case out <- Event{Err: err}:
	case <-ctx.Done():
	}
}

type discoveryReader struct {
	follow     bool
	boundary   bool
	incomplete *services.Incomplete
}

// read turns one stream object into an event, and reports whether the stream
// is done.
func (r *discoveryReader) read(o astral.Object) (*Event, bool, error) {
	switch obj := o.(type) {
	case *astral.UnparsedObject:
		offering, err := decodeOffering(obj)
		if err != nil {
			return nil, false, err
		}
		return r.read(offering)
	case *services.Update:
		return &Event{Update: obj}, false, nil
	case *services.TaggedUpdate:
		if obj.Update == nil {
			return nil, false, astral.NewErrUnexpectedObject(o)
		}
		open := bool(obj.Open)
		return &Event{Update: obj.Update, Open: &open}, false, nil
	case *services.NotGranted:
		names := make([]string, 0, len(obj.Services))
		for _, s := range obj.Services {
			names = append(names, string(s))
		}
		return &Event{NotGranted: names}, false, nil
	case *services.Removed:
		return &Event{Removed: obj.Offerings, RemovedCause: services.RemovalCause(obj.Cause)}, false, nil
	case *services.Incomplete:
		r.incomplete = obj
		return nil, false, nil
	case *astral.EOS:
		r.boundary = true
		return &Event{Initial: outcome(r.incomplete)}, !r.follow, nil
	case *astral.ErrorMessage:
		return nil, false, obj
	default:
		return nil, false, astral.NewErrUnexpectedObject(o)
	}
}

func outcome(inc *services.Incomplete) *InitialOutcome {
	if inc == nil {
		return &InitialOutcome{Complete: true}
	}
	o := &InitialOutcome{}
	for _, s := range inc.Services {
		o.Incomplete = append(o.Incomplete, string(s))
	}
	return o
}

func (client *Client) queryCh(ctx *astral.Context, method string, args any, cfg ...channel.ConfigFunc) (*channel.Channel, error) {
	return client.astral.WithTarget(client.targetID).QueryChannel(ctx, method, args, cfg...)
}
