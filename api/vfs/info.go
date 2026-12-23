package vfs

import (
	"io"

	"github.com/astralp2p/astral-go/astral"
)

// Info is the facts about one VFS.
//
// VFS and Name name the VFS. Root is the ObjectID of its root folder.
// Evaluator is the evaluator of the identity VFS, which answers for all its
// VFSes: the endpoint the node asks about a caller its own rules refuse, of
// the form astral://<identity-or-alias>:vfs.authorize; empty means no
// evaluator.
//
// Limits belong to the identity and cover all its VFSes together; no VFS has
// limits of its own. Usage and Inodes are the identity's totals: the sums of
// VFSUsage and of VFSInodes over every VFS of VFS, so content held by two
// VFSes counts in each. Quota and InodeLimit are the identity's byte and
// inode limits in effect. VFSUsage counts the bytes of file content of this
// VFS, each distinct ObjectID once, and VFSInodes counts its entries, files
// and folders, without the root. VFSCount is the number of the identity's
// VFSes, DefaultName included, and VFSLimit is its VFS limit in effect. A
// limit the node never set for the identity is reported with the node's
// configured value. A limit of 0 means no limit.
type Info struct {
	VFS        *astral.Identity
	Name       astral.String8
	Root       astral.ObjectID
	Usage      astral.Uint64
	Quota      astral.Uint64
	Inodes     astral.Uint64
	InodeLimit astral.Uint64
	Evaluator  astral.String8
	VFSUsage   astral.Uint64
	VFSInodes  astral.Uint64
	VFSCount   astral.Uint64
	VFSLimit   astral.Uint64
}

func (Info) ObjectType() string { return "mod.vfs.info" }

func (i Info) WriteTo(w io.Writer) (n int64, err error) { return astral.Objectify(&i).WriteTo(w) }

func (i *Info) ReadFrom(r io.Reader) (n int64, err error) {
	return astral.Objectify(i).ReadFrom(r)
}

func (i Info) MarshalJSON() ([]byte, error) { return astral.Objectify(&i).MarshalJSON() }

func (i *Info) UnmarshalJSON(b []byte) error { return astral.Objectify(i).UnmarshalJSON(b) }

func init() { astral.MustAdd(&Info{}) }
