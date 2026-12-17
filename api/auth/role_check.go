package auth

import (
	"errors"
	"io"

	"github.com/astralp2p/astral-go/astral"
)

type RoleCheck struct {
	Check
	AuthorizesFor Authorizable
}

// roleCheckJSON keeps Nonce and ActorID at the top level, as every other action does.
type roleCheckJSON struct {
	Nonce         astral.Nonce
	ActorID       *astral.Identity
	AuthorizesFor Authorizable
}

func (RoleCheck) ObjectType() string { return "mod.auth.role_check" }

func (r RoleCheck) WriteTo(w io.Writer) (n int64, err error) {
	return astral.Objectify(&r).WriteTo(w)
}

func (r *RoleCheck) ReadFrom(rd io.Reader) (n int64, err error) {
	return astral.Objectify(r).ReadFrom(rd)
}

func (r RoleCheck) MarshalJSON() ([]byte, error) {
	return astral.Objectify(&roleCheckJSON{r.Nonce, r.ActorID, r.AuthorizesFor}).MarshalJSON()
}

func (r *RoleCheck) UnmarshalJSON(b []byte) error {
	var j roleCheckJSON
	if err := astral.Objectify(&j).UnmarshalJSON(b); err != nil {
		return err
	}
	*r = RoleCheck{Check{j.Nonce, j.ActorID}, j.AuthorizesFor}
	return nil
}

func (RoleCheck) ApplyConstraints(cs *astral.Bundle) bool { return NoConstraints(cs) }

func (RoleCheck) ValidateConstraints(cs *astral.Bundle) error {
	if !NoConstraints(cs) {
		return errors.New("a role clause cannot carry constraints")
	}
	return nil
}

func (r *RoleCheck) SetFor(a Authorizable) { r.AuthorizesFor = a }

type Role interface {
	Authorizable
	SetFor(Authorizable)
}

func init() { astral.MustAdd(&RoleCheck{}) }
