package user

import (
	"errors"
	"fmt"
	"io"
	"slices"

	"github.com/astralp2p/astral-go/api/auth"
	"github.com/astralp2p/astral-go/astral"
)

// A management contract gives a member node one power beyond membership: it
// carries exactly one management permit (see ManagementOf). Like a
// Membership, it has no wire type of its own: SwarmState stores it as an
// auth.SignedContract. Auth never asks for a management permit itself; the
// handler of a concrete action allows the action when the actor holds the
// management contract that covers it.

// ManageSwarmAction is the permit of the ManageSwarm contract. The handlers of
// the actions that manage the swarm and its nodes, such as approving requests,
// adding nodes, VFS reads and writes and network administration, allow them
// to its holder. It names itself "manage_swarm" in a contract's signable text.
type ManageSwarmAction struct{ auth.Action }

// ManageUserDataAction is the permit of the ManageUserData contract. The
// handler of object reads allows them to its holder. It names itself
// "manage_user_data" in a contract's signable text.
type ManageUserDataAction struct{ auth.Action }

func (ManageSwarmAction) ObjectType() string    { return "mod.user.manage_swarm_action" }
func (ManageUserDataAction) ObjectType() string { return "mod.user.manage_user_data_action" }

func (ManageSwarmAction) PermitWord() string    { return "manage_swarm" }
func (ManageUserDataAction) PermitWord() string { return "manage_user_data" } // 16 <= auth.MaxPermitWordLen

// The management actions carry no field beyond auth.Action and evaluate no
// constraints, so a management permit with constraints is refused (see
// SeeSwarmAction).

func (a ManageSwarmAction) WriteTo(w io.Writer) (int64, error) {
	return astral.Objectify(&a).WriteTo(w)
}
func (a *ManageSwarmAction) ReadFrom(r io.Reader) (int64, error) {
	return astral.Objectify(a).ReadFrom(r)
}
func (a ManageSwarmAction) ApplyConstraints(cs *astral.Bundle) bool { return noConstraints(cs) }

func (a ManageUserDataAction) WriteTo(w io.Writer) (int64, error) {
	return astral.Objectify(&a).WriteTo(w)
}
func (a *ManageUserDataAction) ReadFrom(r io.Reader) (int64, error) {
	return astral.Objectify(a).ReadFrom(r)
}
func (a ManageUserDataAction) ApplyConstraints(cs *astral.Bundle) bool { return noConstraints(cs) }

// ManagementActions lists the object types of the management permits,
// ManageSwarmAction first.
var ManagementActions = []string{
	ManageSwarmAction{}.ObjectType(),
	ManageUserDataAction{}.ObjectType(),
}

// NewManagementContract builds the contract by which issuer, the user or a
// node holding ManageSwarmAction, gives subject, a member node, the one
// management permit action: Delegation 0, no constraints, nil RequestID,
// expiring at expiresAt. It refuses a zero issuer or subject, a zero expiry
// and an action not in ManagementActions. It reads no clock, so the same
// arguments always build the same body. Whether expiresAt lies in the future
// and within the subject's Membership and the issuer's ManageSwarmAction
// contract is the caller's and admission's to check.
func NewManagementContract(issuer, subject *astral.Identity, action string, expiresAt astral.Time) (*auth.Contract, error) {
	switch {
	case issuer.IsZero() || subject.IsZero():
		return nil, errors.New("management contract: issuer and subject are required")
	case !slices.Contains(ManagementActions, action):
		return nil, fmt.Errorf("management contract: %q is not a management action", action)
	case expiresAt.Time().IsZero():
		return nil, errors.New("management contract: expiry is required")
	}

	return &auth.Contract{
		Issuer:    issuer,
		Subject:   subject,
		Permits:   []*auth.Permit{{Action: astral.String8(action)}},
		ExpiresAt: expiresAt,
	}, nil
}

// ManagementOf returns the management action c carries when c is a management
// contract: exactly one permit, for an action in ManagementActions, with
// Delegation 0 and no constraints. Any other permit makes c no management
// contract. Like IsMembership, it checks no signature, expiry or expulsion.
func ManagementOf(c *auth.Contract) (action string, ok bool) {
	if c == nil || len(c.Permits) != 1 || c.Permits[0] == nil {
		return "", false
	}
	p := c.Permits[0]
	action = string(p.Action)
	if !slices.Contains(ManagementActions, action) || p.Delegation != 0 || !noConstraints(p.Constraints) {
		return "", false
	}
	return action, true
}

func init() { astral.MustAdd(&ManageSwarmAction{}, &ManageUserDataAction{}) }
