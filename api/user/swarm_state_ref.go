package user

import (
	"fmt"
	"strings"

	"github.com/astralp2p/astral-go/astral"
)

// SwarmStateDir is the folder of the node VFS that holds SwarmState.
//
// why not in module.go: its test reads every string constant there as an op
// name.
const SwarmStateDir = "/swarmstate"

// SwarmStateRef names one SwarmState entry: the file SwarmStateDir/<Kind>/<ID>
// of its node's VFS. user.follow_swarm_state sends Name() as an
// astral.String16. It is not a wire type.
type SwarmStateRef struct {
	Kind string           // the entry's object type
	ID   *astral.ObjectID // the entry ID
}

// Name returns "<Kind>/<ID>", the name user.follow_swarm_state sends.
func (r *SwarmStateRef) Name() string {
	return r.Kind + "/" + r.ID.String()
}

// Path returns "/swarmstate/<Kind>/<ID>", the entry's file in its node's VFS.
func (r *SwarmStateRef) Path() string {
	return SwarmStateDir + "/" + r.Name()
}

// ParseSwarmStateRef reads "<kind>/<id>": it cuts at the last '/', the kind
// must be non-empty and the id must parse as a full ObjectID. Any other name
// returns an error.
//
// why full: the node names an entry's file by the full ID, so a partial ID
// names no entry, and its ref would print a Name and a Path the node never
// sent.
func ParseSwarmStateRef(name string) (*SwarmStateRef, error) {
	i := strings.LastIndexByte(name, '/')
	if i <= 0 {
		return nil, fmt.Errorf("invalid swarm state name %q: want <kind>/<id>", name)
	}

	id, err := astral.ParseID(name[i+1:])
	if err != nil {
		return nil, fmt.Errorf("invalid swarm state name %q: %w", name, err)
	}
	if id.IsPartial() {
		return nil, fmt.Errorf("invalid swarm state name %q: %w", name, astral.ErrPartialObjectID)
	}

	return &SwarmStateRef{Kind: name[:i], ID: id}, nil
}
