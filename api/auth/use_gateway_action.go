package auth

import (
	"io"

	"github.com/astralp2p/astral-go/astral"
)

// UseGatewayAction allows the identity to register with this node's gateway, reserve a connection through it and
// route a connection through it.
type UseGatewayAction struct {
	Check
}

func (UseGatewayAction) ObjectType() string { return "mod.auth.use_gateway_action" }

func (a UseGatewayAction) WriteTo(w io.Writer) (n int64, err error) {
	return astral.Objectify(&a).WriteTo(w)
}

func (a *UseGatewayAction) ReadFrom(r io.Reader) (n int64, err error) {
	return astral.Objectify(a).ReadFrom(r)
}

func (UseGatewayAction) ApplyConstraints(cs *astral.Bundle) bool { return NoConstraints(cs) }

func init() { astral.MustAdd(&UseGatewayAction{}) }
