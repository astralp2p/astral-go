package vfs

import (
	"errors"
	"io"

	"github.com/astralp2p/astral-go/api/auth"
	"github.com/astralp2p/astral-go/astral"
)

var errListsNoVFS = errors.New("constraints must list at least one non-zero identity, and nothing else")

// ReadAction requests permission for Actor to read the VFS named by VFSID.
type ReadAction struct {
	auth.Check
	VFSID *astral.Identity
	// Path is the path the op names in VFSID, as sent. It is empty for an
	// action on the whole VFS: vfs.statfs, and a read by ObjectID.
	Path astral.String16
}

func (ReadAction) ObjectType() string { return "mod.vfs.read_action" }

func (ReadAction) Grantable() {}

func (a ReadAction) WriteTo(w io.Writer) (n int64, err error) {
	return astral.Objectify(&a).WriteTo(w)
}

func (a *ReadAction) ReadFrom(r io.Reader) (n int64, err error) {
	return astral.Objectify(a).ReadFrom(r)
}

// ApplyConstraints allows the action when the bundle lists VFSID. It does not
// read Path.
func (a ReadAction) ApplyConstraints(cs *astral.Bundle) bool { return lists(cs, a.VFSID) }

func (ReadAction) ValidateConstraints(cs *astral.Bundle) error { return validateVFSList(cs) }

// WriteAction requests permission for Actor to change the VFS named by VFSID.
// It does not imply ReadAction.
type WriteAction struct {
	auth.Check
	VFSID *astral.Identity
	// Path is the path the op names in VFSID, as sent. vfs.move asks one
	// action for each of its two paths.
	Path astral.String16
}

func (WriteAction) ObjectType() string { return "mod.vfs.write_action" }

func (WriteAction) Grantable() {}

func (a WriteAction) WriteTo(w io.Writer) (n int64, err error) {
	return astral.Objectify(&a).WriteTo(w)
}

func (a *WriteAction) ReadFrom(r io.Reader) (n int64, err error) {
	return astral.Objectify(a).ReadFrom(r)
}

// ApplyConstraints allows the action when the bundle lists VFSID. It does not
// read Path.
func (a WriteAction) ApplyConstraints(cs *astral.Bundle) bool { return lists(cs, a.VFSID) }

func (WriteAction) ValidateConstraints(cs *astral.Bundle) error { return validateVFSList(cs) }

// VFSID is nil for an op over the whole set of VFSes.
type ManageAction struct {
	auth.Check
	VFSID *astral.Identity
}

func (ManageAction) ObjectType() string { return "mod.vfs.manage_action" }

func (a ManageAction) WriteTo(w io.Writer) (n int64, err error) {
	return astral.Objectify(&a).WriteTo(w)
}

func (a *ManageAction) ReadFrom(r io.Reader) (n int64, err error) {
	return astral.Objectify(a).ReadFrom(r)
}

// lists reports whether the bundle covers the VFS. The bundle covers exactly
// the identities it holds. A nil or empty bundle covers nothing, and a member
// that is not a non-zero identity makes the whole bundle cover nothing.
func lists(cs *astral.Bundle, vfs *astral.Identity) bool {
	if cs == nil {
		return false
	}

	members := cs.Objects()
	listed := false
	for _, o := range members {
		id, ok := o.(*astral.Identity)
		if !ok || id.IsZero() {
			return false
		}
		listed = listed || id.IsEqual(vfs)
	}

	return listed
}

func validateVFSList(cs *astral.Bundle) error {
	if cs == nil || len(cs.Objects()) == 0 {
		return errListsNoVFS
	}
	for _, o := range cs.Objects() {
		if id, ok := o.(*astral.Identity); !ok || id.IsZero() {
			return errListsNoVFS
		}
	}
	return nil
}

func init() {
	astral.MustAdd(&ReadAction{})
	astral.MustAdd(&WriteAction{})
	astral.MustAdd(&ManageAction{})
}
