package vfs

import (
	"errors"
	"io"

	"github.com/astralp2p/astral-go/api/auth"
	"github.com/astralp2p/astral-go/astral"
)

var errListsNoVFS = errors.New("constraints must list at least one non-zero identity or valid mod.vfs.ref, and nothing else")

// ReadAction requests permission for Actor to read the VFS named by VFSID and
// Name.
type ReadAction struct {
	auth.Check
	VFSID *astral.Identity
	// Name is the name of the VFS in VFSID: DefaultName when the op sends
	// none, else the name as sent.
	Name astral.String8
	// Path is the path the op names in the VFS, as sent. It is empty for an
	// action on the whole VFS: vfs.statfs, and a read by ObjectID.
	Path astral.String16
}

func (ReadAction) ObjectType() string { return "mod.vfs.read_action" }

func (a ReadAction) WriteTo(w io.Writer) (n int64, err error) {
	return astral.Objectify(&a).WriteTo(w)
}

func (a *ReadAction) ReadFrom(r io.Reader) (n int64, err error) {
	return astral.Objectify(a).ReadFrom(r)
}

// ApplyConstraints allows the action when the bundle covers the VFS of VFSID
// and Name. It does not read Path.
func (a ReadAction) ApplyConstraints(cs *astral.Bundle) bool { return lists(cs, a.VFSID, a.Name) }

func (ReadAction) ValidateConstraints(cs *astral.Bundle) error { return validateVFSList(cs) }

// WriteAction requests permission for Actor to change the VFS named by VFSID
// and Name. It does not imply ReadAction.
type WriteAction struct {
	auth.Check
	VFSID *astral.Identity
	// Name is the name of the VFS in VFSID: DefaultName when the op sends
	// none, else the name as sent.
	Name astral.String8
	// Path is the path the op names in the VFS, as sent. vfs.move asks one
	// action for each of its two paths.
	Path astral.String16
}

func (WriteAction) ObjectType() string { return "mod.vfs.write_action" }

func (a WriteAction) WriteTo(w io.Writer) (n int64, err error) {
	return astral.Objectify(&a).WriteTo(w)
}

func (a *WriteAction) ReadFrom(r io.Reader) (n int64, err error) {
	return astral.Objectify(a).ReadFrom(r)
}

// ApplyConstraints allows the action when the bundle covers the VFS of VFSID
// and Name. It does not read Path.
func (a WriteAction) ApplyConstraints(cs *astral.Bundle) bool { return lists(cs, a.VFSID, a.Name) }

func (WriteAction) ValidateConstraints(cs *astral.Bundle) error { return validateVFSList(cs) }

// ManageAction requests permission for Actor to administer the VFS named by
// VFSID and Name. VFSID is nil and Name is empty for an op over the whole set
// of VFSes.
type ManageAction struct {
	auth.Check
	VFSID *astral.Identity
	Name  astral.String8
}

func (ManageAction) ObjectType() string { return "mod.vfs.manage_action" }

func (a ManageAction) WriteTo(w io.Writer) (n int64, err error) {
	return astral.Objectify(&a).WriteTo(w)
}

func (a *ManageAction) ReadFrom(r io.Reader) (n int64, err error) {
	return astral.Objectify(a).ReadFrom(r)
}

// lists reports whether the bundle covers the VFS of vfs and name.
//
// A member that is a non-zero identity covers every VFS of that identity. A
// mod.vfs.ref that passes Ref.IsValid covers the one VFS it names. A nil or
// empty bundle covers nothing, and any other member makes the whole bundle
// cover nothing.
func lists(cs *astral.Bundle, vfs *astral.Identity, name astral.String8) bool {
	if cs == nil {
		return false
	}

	listed := false
	for _, o := range cs.Objects() {
		switch m := o.(type) {
		case *astral.Identity:
			if m.IsZero() {
				return false
			}
			listed = listed || m.IsEqual(vfs)
		case *Ref:
			if !m.IsValid() {
				return false
			}
			listed = listed || (m.VFS.IsEqual(vfs) && m.Name == name)
		default:
			return false
		}
	}

	return listed
}

// validateVFSList refuses a bundle that can never cover a VFS: nil, empty, or
// holding a member lists does not take.
func validateVFSList(cs *astral.Bundle) error {
	if cs == nil || len(cs.Objects()) == 0 {
		return errListsNoVFS
	}
	for _, o := range cs.Objects() {
		switch m := o.(type) {
		case *astral.Identity:
			if m.IsZero() {
				return errListsNoVFS
			}
		case *Ref:
			if !m.IsValid() {
				return errListsNoVFS
			}
		default:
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
