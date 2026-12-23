package vfs

import (
	"io"

	"github.com/astralp2p/astral-go/astral"
)

// Ref names one VFS: the identity it belongs to and its name.
//
// As a member of the constraints of a read or a write clause, a Ref covers that
// one VFS and no other VFS of the same identity. It covers nothing unless VFS
// is a non-zero identity and Name passes ValidateVFSName.
type Ref struct {
	VFS  *astral.Identity
	Name astral.String8
}

func (Ref) ObjectType() string { return "mod.vfs.ref" }

func (r Ref) WriteTo(w io.Writer) (n int64, err error) { return astral.Objectify(&r).WriteTo(w) }

func (r *Ref) ReadFrom(rd io.Reader) (n int64, err error) {
	return astral.Objectify(r).ReadFrom(rd)
}

func (r Ref) MarshalJSON() ([]byte, error) { return astral.Objectify(&r).MarshalJSON() }

func (r *Ref) UnmarshalJSON(b []byte) error { return astral.Objectify(r).UnmarshalJSON(b) }

// IsValid reports whether the ref names a VFS: a non-zero identity and a valid
// name.
func (r *Ref) IsValid() bool {
	return r != nil && !r.VFS.IsZero() && ValidateVFSName(string(r.Name)) == nil
}

func init() { astral.MustAdd(&Ref{}) }
