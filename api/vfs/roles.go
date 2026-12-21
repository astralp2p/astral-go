package vfs

import (
	"io"

	"github.com/astralp2p/astral-go/api/auth"
	"github.com/astralp2p/astral-go/astral"
)

// OwnerRole is held by an identity that has at least one VFS on the node. An
// identity owns every VFS it holds, whatever its name.
type OwnerRole struct {
	auth.RoleCheck
}

func (OwnerRole) ObjectType() string { return "mod.vfs.owner_role" }

func (OwnerRole) ChainRoot() {}

func (r OwnerRole) WriteTo(w io.Writer) (n int64, err error) {
	return astral.Objectify(&r).WriteTo(w)
}

func (r *OwnerRole) ReadFrom(rd io.Reader) (n int64, err error) {
	return astral.Objectify(r).ReadFrom(rd)
}

func init() {
	astral.MustAdd(&OwnerRole{})
}
