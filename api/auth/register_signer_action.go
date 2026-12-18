package auth

import (
	"io"

	"github.com/astralp2p/astral-go/api/crypto"
	"github.com/astralp2p/astral-go/astral"
)

// RegisterSignerAction grants no signature and no right to act as Key's identity.
type RegisterSignerAction struct {
	Check
	Key *crypto.PublicKey
}

func (RegisterSignerAction) ObjectType() string { return "mod.crypto.register_signer_action" }

func (a RegisterSignerAction) WriteTo(w io.Writer) (n int64, err error) {
	return astral.Objectify(&a).WriteTo(w)
}

func (a *RegisterSignerAction) ReadFrom(r io.Reader) (n int64, err error) {
	return astral.Objectify(a).ReadFrom(r)
}

func init() { astral.MustAdd(&RegisterSignerAction{}) }
