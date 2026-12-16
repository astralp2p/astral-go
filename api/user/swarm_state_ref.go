package user

import (
	"io"

	"github.com/astralp2p/astral-go/astral"
)

// SwarmStateDir is the folder of a node's own VFS that holds its SwarmState.
//
// why not in module.go: its test reads every string constant there as an op
// name.
const SwarmStateDir = "/swarmstate"

// SwarmStateRef names one SwarmState entry. user.follow_swarm_state sends one
// for each entry. The entry's file is SwarmStateDir/<Kind>/<ID> in the VFS of
// the node that sent it (Path).
type SwarmStateRef struct {
	ID   *astral.ObjectID // the entry ID
	Kind astral.String8   // the entry's object type
}

func (SwarmStateRef) ObjectType() string { return "mod.user.swarm_state_ref" }

func (r SwarmStateRef) WriteTo(w io.Writer) (n int64, err error) {
	return astral.Objectify(&r).WriteTo(w)
}

func (r *SwarmStateRef) ReadFrom(rd io.Reader) (n int64, err error) {
	return astral.Objectify(r).ReadFrom(rd)
}

// Path returns "/swarmstate/<Kind>/<ID>", the entry's file in the VFS of the
// node that sent the ref. A ref with a nil ID names no file, and Path returns
// "".
func (r *SwarmStateRef) Path() string {
	if r.ID == nil {
		return ""
	}
	return SwarmStateDir + "/" + string(r.Kind) + "/" + r.ID.String()
}

func init() { astral.MustAdd(&SwarmStateRef{}) }
