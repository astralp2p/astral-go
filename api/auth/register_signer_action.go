package auth

import (
	"errors"
	"io"

	"github.com/astralp2p/astral-go/api/crypto"
	"github.com/astralp2p/astral-go/astral"
)

// RegisterSignerAction grants no signature and no right to act as Key's identity.
type RegisterSignerAction struct {
	Action
	Key *crypto.PublicKey
}

func (RegisterSignerAction) ObjectType() string { return "mod.crypto.register_signer_action" }

func (a RegisterSignerAction) WriteTo(w io.Writer) (n int64, err error) {
	return astral.Objectify(&a).WriteTo(w)
}

func (a *RegisterSignerAction) ReadFrom(r io.Reader) (n int64, err error) {
	return astral.Objectify(a).ReadFrom(r)
}

func (RegisterSignerAction) Grantable() {}

func (a RegisterSignerAction) ApplyConstraints(cs *astral.Bundle) bool {
	return NoConstraints(cs)
}

func (RegisterSignerAction) ValidateConstraints(cs *astral.Bundle) error {
	if !NoConstraints(cs) {
		return errors.New("register_signer_action takes no constraints")
	}
	return nil
}

func init() { astral.MustAdd(&RegisterSignerAction{}) }
