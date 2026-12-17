package user

import (
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/astralp2p/astral-go/api/auth"
	"github.com/astralp2p/astral-go/astral"
)

// The user gives a swarm member a power beyond membership by one management
// permit. The Membership carries the permits of the powers the member holds
// (see NewMembership). The user may later sign a separate user-to-node
// contract that carries a power permit: the auth walk grants the power from
// any contract the user issued, and SwarmState admits it by the generic
// contract rule. The user issues a power with Delegation 0 by convention;
// nothing enforces that shape.
//
// The two powers are independent: a ManageSwarmAction holder does not hold
// ManageUserDataAction. Under the former tiers a privileged node also held
// what a trusted node did, so a node that is to hold both asks for both.

// ManageSwarmAction is the permit of the manage_swarm power. It names
// itself "manage_swarm" in a contract's signable text.
type ManageSwarmAction struct{ auth.Action }

// ManageUserDataAction is the permit of the manage_user_data power. It names
// itself "manage_user_data" in a contract's signable text.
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
func (a ManageSwarmAction) ApplyConstraints(cs *astral.Bundle) bool { return auth.NoConstraints(cs) }

func (a ManageUserDataAction) WriteTo(w io.Writer) (int64, error) {
	return astral.Objectify(&a).WriteTo(w)
}
func (a *ManageUserDataAction) ReadFrom(r io.Reader) (int64, error) {
	return astral.Objectify(a).ReadFrom(r)
}
func (a ManageUserDataAction) ApplyConstraints(cs *astral.Bundle) bool { return auth.NoConstraints(cs) }

// ManagementActions lists the object types of the management permits,
// ManageSwarmAction first.
var ManagementActions = []string{
	ManageSwarmAction{}.ObjectType(),
	ManageUserDataAction{}.ObjectType(),
}

// A power is named by the permit word of its management action:
// "manage_swarm" or "manage_user_data". A join asks for powers
// (JoinRequest.Powers), and the user.join, user.adopt and user.carry_join
// arguments carry them as one comma list.

// PowerAction returns the management action that the power word names.
func PowerAction(word string) (action string, ok bool) {
	switch word {
	case ManageSwarmAction{}.PermitWord():
		return ManageSwarmAction{}.ObjectType(), true
	case ManageUserDataAction{}.PermitWord():
		return ManageUserDataAction{}.ObjectType(), true
	}
	return "", false
}

// ParsePowers splits list, a comma-separated list of power words, and returns
// the words sorted, the canonical order. It refuses a word that is no power
// and a power named twice. The empty list holds no power, for a join that asks
// for the Membership alone.
func ParsePowers(list string) ([]string, error) {
	if list == "" {
		return nil, nil
	}

	words := strings.Split(list, ",")
	slices.Sort(words)
	for i, w := range words {
		if _, ok := PowerAction(w); !ok {
			return nil, fmt.Errorf("%q is not a power", w)
		}
		if i > 0 && w == words[i-1] {
			return nil, fmt.Errorf("power %q named twice", w)
		}
	}
	return words, nil
}

func init() { astral.MustAdd(&ManageSwarmAction{}, &ManageUserDataAction{}) }
