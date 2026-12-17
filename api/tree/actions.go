package tree

import (
	"io"

	"github.com/astralp2p/astral-go/api/auth"
	"github.com/astralp2p/astral-go/astral"
)

// ReadAction allows the identity to get and list config tree nodes.
type ReadAction struct {
	auth.Check
	Path astral.String16
}

func (ReadAction) ObjectType() string { return "mod.tree.read_action" }

func (a ReadAction) WriteTo(w io.Writer) (n int64, err error) {
	return astral.Objectify(&a).WriteTo(w)
}

func (a *ReadAction) ReadFrom(r io.Reader) (n int64, err error) {
	return astral.Objectify(a).ReadFrom(r)
}

func (ReadAction) ApplyConstraints(cs *astral.Bundle) bool { return auth.NoConstraints(cs) }

// WriteAction allows the identity to set and delete config tree nodes.
type WriteAction struct {
	auth.Check
	Path astral.String16
}

func (WriteAction) ObjectType() string { return "mod.tree.write_action" }

func (a WriteAction) WriteTo(w io.Writer) (n int64, err error) {
	return astral.Objectify(&a).WriteTo(w)
}

func (a *WriteAction) ReadFrom(r io.Reader) (n int64, err error) {
	return astral.Objectify(a).ReadFrom(r)
}

func (WriteAction) ApplyConstraints(cs *astral.Bundle) bool { return auth.NoConstraints(cs) }

func init() {
	astral.MustAdd(&ReadAction{})
	astral.MustAdd(&WriteAction{})
}
