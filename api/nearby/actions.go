package nearby

import (
	"io"

	"github.com/astralp2p/astral-go/api/auth"
	"github.com/astralp2p/astral-go/astral"
)

// SeeNearbyAction allows the identity to list nodes seen nearby.
type SeeNearbyAction struct {
	auth.Check
}

func (SeeNearbyAction) ObjectType() string { return "mod.nearby.see_nearby_action" }

func (a SeeNearbyAction) WriteTo(w io.Writer) (n int64, err error) {
	return astral.Objectify(&a).WriteTo(w)
}

func (a *SeeNearbyAction) ReadFrom(r io.Reader) (n int64, err error) {
	return astral.Objectify(a).ReadFrom(r)
}

func (SeeNearbyAction) ApplyConstraints(cs *astral.Bundle) bool { return auth.NoConstraints(cs) }

// BroadcastAction allows the identity to make this node scan and broadcast its presence.
type BroadcastAction struct {
	auth.Check
}

func (BroadcastAction) ObjectType() string { return "mod.nearby.broadcast_action" }

func (a BroadcastAction) WriteTo(w io.Writer) (n int64, err error) {
	return astral.Objectify(&a).WriteTo(w)
}

func (a *BroadcastAction) ReadFrom(r io.Reader) (n int64, err error) {
	return astral.Objectify(a).ReadFrom(r)
}

func (BroadcastAction) ApplyConstraints(cs *astral.Bundle) bool { return auth.NoConstraints(cs) }

func init() {
	astral.MustAdd(&SeeNearbyAction{})
	astral.MustAdd(&BroadcastAction{})
}
