package fs

import (
	"io"

	"github.com/astralp2p/astral-go/api/auth"
	"github.com/astralp2p/astral-go/astral"
)

// AttachPathAction allows the identity to expose a host path as a repository or a watch.
type AttachPathAction struct {
	auth.Check
	Repo astral.String8
	Path astral.String16
}

func (AttachPathAction) ObjectType() string { return "mod.fs.attach_path_action" }

func (a AttachPathAction) WriteTo(w io.Writer) (n int64, err error) {
	return astral.Objectify(&a).WriteTo(w)
}

func (a *AttachPathAction) ReadFrom(r io.Reader) (n int64, err error) {
	return astral.Objectify(a).ReadFrom(r)
}

func (AttachPathAction) ApplyConstraints(cs *astral.Bundle) bool { return auth.NoConstraints(cs) }

func init() {
	astral.MustAdd(&AttachPathAction{})
}
