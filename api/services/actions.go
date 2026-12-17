package services

import (
	"io"

	"github.com/astralp2p/astral-go/api/auth"
	"github.com/astralp2p/astral-go/astral"
)

// AdvertiseServiceAction allows the identity to advertise itself as a provider of a service.
type AdvertiseServiceAction struct {
	auth.Check
	Service astral.String8
}

func (AdvertiseServiceAction) ObjectType() string { return "mod.services.advertise_service_action" }

func (a AdvertiseServiceAction) WriteTo(w io.Writer) (n int64, err error) {
	return astral.Objectify(&a).WriteTo(w)
}

func (a *AdvertiseServiceAction) ReadFrom(r io.Reader) (n int64, err error) {
	return astral.Objectify(a).ReadFrom(r)
}

func (AdvertiseServiceAction) ApplyConstraints(cs *astral.Bundle) bool { return auth.NoConstraints(cs) }

func init() {
	astral.MustAdd(&AdvertiseServiceAction{})
}
