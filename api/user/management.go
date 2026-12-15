package user

import (
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/astralp2p/astral-go/api/auth"
	"github.com/astralp2p/astral-go/astral"
)

// A management contract gives a swarm member one power beyond membership: it
// carries exactly one management permit (see ManagementOf). Like a Membership,
// it has no wire type of its own: SwarmState stores it as an auth.SignedContract.
// Only the user key issues one, and the permit is not delegable.
//
// The two powers are independent: a ManageSwarmAction holder does not hold
// ManageUserDataAction. Under the former tiers a privileged node also held
// what a trusted node did, so a node that is to hold both asks for both.

// ManageSwarmAction is the permit of the ManageSwarm contract. It names
// itself "manage_swarm" in a contract's signable text.
type ManageSwarmAction struct{ auth.Action }

// ManageUserDataAction is the permit of the ManageUserData contract. It names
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

// NewManagementContract builds the contract by which issuer, the user, gives
// subject, a swarm member, the one management permit action: Delegation 0, no
// constraints, nil RequestID, expiring at expiresAt. It refuses a zero issuer
// or subject, a zero expiry and an action not in ManagementActions. It reads
// no clock, so the same arguments always build the same body. That expiresAt
// lies in the future and no later than the subject's Membership is the
// caller's and SwarmState admission's to check.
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

// A power is a management action named by its permit word: "manage_swarm" or
// "manage_user_data". A join asks for powers (JoinRequest.Powers), and the
// user.join, user.adopt and user.carry_join arguments carry them as a comma
// list.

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

// ParsePowers splits list, a comma-separated list of power words, and
// validates it: only power words, none twice. The empty list holds no power,
// for a join that asks for the Membership alone.
func ParsePowers(list string) ([]string, error) {
	if list == "" {
		return nil, nil
	}

	words := strings.Split(list, ",")
	if err := checkPowers(words); err != nil {
		return nil, err
	}
	return words, nil
}

func checkPowers[W ~string](words []W) error {
	seen := make(map[W]bool, len(words))
	for _, w := range words {
		if _, ok := PowerAction(string(w)); !ok {
			return fmt.Errorf("%q is not a power", string(w))
		}
		if seen[w] {
			return fmt.Errorf("power %q named twice", string(w))
		}
		seen[w] = true
	}
	return nil
}

func init() { astral.MustAdd(&ManageSwarmAction{}, &ManageUserDataAction{}) }
