package user

import (
	"io"

	"github.com/astralp2p/astral-go/astral"
)

// SwarmStateVFS is the name of the VFS of a node that holds its SwarmState: one
// folder per entry kind at the root, and in it one file per entry.
//
// why not in module.go: its test reads every string constant there as an op
// name.
const SwarmStateVFS = "swarmstate"

// SwarmStateRef names one SwarmState entry. user.follow_swarm_state sends one
// for each entry, and user.read_swarm_state_entry answers the entry ID names.
// The entry's file is /<Kind>/<ID> (Path) in the VFS named SwarmStateVFS of the
// node that sent it.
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

// Path returns "/<Kind>/<ID>", the entry's file in the VFS named SwarmStateVFS
// of the node that sent the ref. A ref with a nil ID names no file, and Path
// returns "".
func (r *SwarmStateRef) Path() string {
	if r.ID == nil {
		return ""
	}
	return "/" + string(r.Kind) + "/" + r.ID.String()
}

func init() { astral.MustAdd(&SwarmStateRef{}) }
