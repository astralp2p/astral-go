package ip

import (
	"io"

	"github.com/astralp2p/astral-go/api/auth"
	"github.com/astralp2p/astral-go/astral"
)

// SeeAddressesAction allows the identity to see local addresses, the default gateway and public IP candidates.
type SeeAddressesAction struct {
	auth.Check
}

func (SeeAddressesAction) ObjectType() string { return "mod.ip.see_addresses_action" }

func (a SeeAddressesAction) WriteTo(w io.Writer) (n int64, err error) {
	return astral.Objectify(&a).WriteTo(w)
}

func (a *SeeAddressesAction) ReadFrom(r io.Reader) (n int64, err error) {
	return astral.Objectify(a).ReadFrom(r)
}

func (SeeAddressesAction) ApplyConstraints(cs *astral.Bundle) bool { return auth.NoConstraints(cs) }

func init() {
	astral.MustAdd(&SeeAddressesAction{})
}
