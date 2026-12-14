package user

import (
	"testing"

	"github.com/astralp2p/astral-go/astral"

	// why: package nodes registered mod.nodes.relay_for_action; linking it
	// here makes the check below mean that it no longer does.
	_ "github.com/astralp2p/astral-go/api/nodes"
)

// The tiers, ExpelAction and RelayForAction are gone: no blueprint decodes
// them, so an object that names one arrives unparsed. The one Membership
// permit and the management contracts replace the tiers; the host's
// hosted_app contract (mod.apphost.hosted_app_action) replaces the app's
// relay contract.
func TestRemovedTypesAreNotRegistered(t *testing.T) {
	for _, typ := range []string{
		"mod.user.tier",
		"mod.user.trusted_action",
		"mod.user.privileged_action",
		"mod.user.expel_action",
		"mod.nodes.relay_for_action",
	} {
		if obj := astral.New(typ); obj != nil {
			t.Errorf("%s is registered as %T", typ, obj)
		}
	}
}
