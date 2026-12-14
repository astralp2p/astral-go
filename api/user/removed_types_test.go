package user

import (
	"testing"

	"github.com/astralp2p/astral-go/astral"
)

// The tiers and ExpelAction are gone: no blueprint decodes them, so an object
// that names one arrives unparsed. The one Membership permit and the
// management contracts replace them.
func TestRemovedTypesAreNotRegistered(t *testing.T) {
	for _, typ := range []string{
		"mod.user.tier",
		"mod.user.trusted_action",
		"mod.user.privileged_action",
		"mod.user.expel_action",
	} {
		if obj := astral.New(typ); obj != nil {
			t.Errorf("%s is registered as %T", typ, obj)
		}
	}
}
