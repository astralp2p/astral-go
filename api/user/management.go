package user

import (
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/astralp2p/astral-go/api/auth"
	"github.com/astralp2p/astral-go/astral"
)

// ManageSwarmAction is the former permit of the manage_swarm power; swarm_manager_role replaces it.
type ManageSwarmAction struct{ auth.Action }

// ManageUserDataAction is the former permit of the manage_user_data power; swarm_trusted_member_role replaces it.
type ManageUserDataAction struct{ auth.Action }

func (ManageSwarmAction) ObjectType() string    { return "mod.user.manage_swarm_action" }
func (ManageUserDataAction) ObjectType() string { return "mod.user.manage_user_data_action" }

func (ManageSwarmAction) PermitWord() string    { return "manage_swarm" }
func (ManageUserDataAction) PermitWord() string { return "manage_user_data" } // 16 <= auth.MaxPermitWordLen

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

// todo: delete ManagementActions and PowerAction once no astrald branch calls them; PowerRole replaces both.
var ManagementActions = []string{
	ManageSwarmAction{}.ObjectType(),
	ManageUserDataAction{}.ObjectType(),
}

func PowerAction(word string) (action string, ok bool) {
	switch word {
	case ManageSwarmAction{}.PermitWord():
		return ManageSwarmAction{}.ObjectType(), true
	case ManageUserDataAction{}.PermitWord():
		return ManageUserDataAction{}.ObjectType(), true
	}
	return "", false
}

// ParsePowers splits list, a comma-separated list of power words (PowerRole), and returns the words sorted, the
// canonical order. It refuses a word that is no power and a power named twice. The empty list holds no power.
func ParsePowers(list string) ([]string, error) {
	if list == "" {
		return nil, nil
	}

	words := strings.Split(list, ",")
	slices.Sort(words)
	for i, w := range words {
		if _, ok := PowerRole(w); !ok {
			return nil, fmt.Errorf("%q is not a power", w)
		}
		if i > 0 && w == words[i-1] {
			return nil, fmt.Errorf("power %q named twice", w)
		}
	}
	return words, nil
}

func init() { astral.MustAdd(&ManageSwarmAction{}, &ManageUserDataAction{}) }
