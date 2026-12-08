package user

import (
	"bytes"
	"testing"
	"time"

	"github.com/astralp2p/astral-go/api/auth"
	"github.com/astralp2p/astral-go/astral"
)

func TestNewMembershipCarriesOneTierPermit(t *testing.T) {
	issuer, subject := astral.GenerateIdentity(), astral.GenerateIdentity()

	for _, tier := range Tiers {
		t.Run(tier.String(), func(t *testing.T) {
			c := NewMembership(issuer, subject, tier, time.Hour)

			if len(c.Permits) != 1 {
				t.Fatalf("permits: got %d, want 1", len(c.Permits))
			}
			p := c.Permits[0]
			if string(p.Action) != tier.Action() {
				t.Fatalf("action: got %v, want %v", p.Action, tier.Action())
			}
			if p.Delegation != 0 {
				t.Fatalf("delegation: got %v, want 0", p.Delegation)
			}
			if !c.Issuer.IsEqual(issuer) || !c.Subject.IsEqual(subject) {
				t.Fatal("issuer or subject not carried")
			}
			if !c.ExpiresAt.Time().After(time.Now()) {
				t.Fatalf("expiry %v is not in the future", c.ExpiresAt.Time())
			}
		})
	}
}

func TestContractTierRoundTrip(t *testing.T) {
	for _, tier := range Tiers {
		got, ok := ContractTier(NewMembership(&astral.Identity{}, &astral.Identity{}, tier, time.Hour))
		if !ok || got != tier {
			t.Fatalf("tier %v: got %v, %v", tier, got, ok)
		}
	}
}

func TestContractTierRejects(t *testing.T) {
	for _, tc := range []struct {
		name string
		c    *auth.Contract
	}{
		{"nil contract", nil},
		{"no permits", &auth.Contract{}},
		{"node contract", mustNodeContract(t)},
		{"two tier permits", &auth.Contract{Permits: []*auth.Permit{
			{Action: astral.String8(TierMember.Action())},
			{Action: astral.String8(TierTrusted.Action())},
		}}},
		{"same tier twice", &auth.Contract{Permits: []*auth.Permit{
			{Action: astral.String8(TierMember.Action())},
			{Action: astral.String8(TierMember.Action())},
		}}},
		{"invalid tier", NewMembership(&astral.Identity{}, &astral.Identity{}, "owner", time.Hour)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tier, ok := ContractTier(tc.c); ok {
				t.Fatalf("got tier %v, want none", tier)
			}
		})
	}
}

// TestContractTierIgnoresOtherPermits pins that only tier permits count: a
// membership that also carries a non-tier permit still has its tier.
func TestContractTierIgnoresOtherPermits(t *testing.T) {
	c := NewMembership(&astral.Identity{}, &astral.Identity{}, TierTrusted, time.Hour)
	c.Permits = append(c.Permits, &auth.Permit{Action: astral.String8(SeeSwarmAction{}.ObjectType())})

	if tier, ok := ContractTier(c); !ok || tier != TierTrusted {
		t.Fatalf("got %v, %v; want trusted", tier, ok)
	}
}

func TestMembershipContractEncodingRoundTrip(t *testing.T) {
	for _, tier := range Tiers {
		t.Run(tier.String(), func(t *testing.T) {
			sent := NewMembership(astral.GenerateIdentity(), astral.GenerateIdentity(), tier, time.Hour)

			var buf bytes.Buffer
			if _, err := sent.WriteTo(&buf); err != nil {
				t.Fatalf("write: %v", err)
			}
			var got auth.Contract
			if _, err := got.ReadFrom(&buf); err != nil {
				t.Fatalf("read: %v", err)
			}
			if gotTier, ok := ContractTier(&got); !ok || gotTier != tier {
				t.Fatalf("decoded tier: got %v, %v", gotTier, ok)
			}

			j, err := sent.MarshalJSON()
			if err != nil {
				t.Fatalf("marshal: %v", err)
			}
			var js auth.Contract
			if err := js.UnmarshalJSON(j); err != nil {
				t.Fatalf("unmarshal: %v", err)
			}
			if gotTier, ok := ContractTier(&js); !ok || gotTier != tier {
				t.Fatalf("json tier: got %v, %v", gotTier, ok)
			}
		})
	}
}

func TestTierEncodingRoundTrip(t *testing.T) {
	for _, tier := range Tiers {
		var buf bytes.Buffer
		if _, err := tier.WriteTo(&buf); err != nil {
			t.Fatalf("write: %v", err)
		}
		var got Tier
		if _, err := got.ReadFrom(&buf); err != nil {
			t.Fatalf("read: %v", err)
		}
		if got != tier {
			t.Fatalf("got %v, want %v", got, tier)
		}
	}
}

// TestTierActionsRefuseConstrainedPermits is the deferral bar shared with the
// swarm actions: a tier permit its issuer narrowed is refused outright.
func TestTierActionsRefuseConstrainedPermits(t *testing.T) {
	for _, action := range []auth.ActionObject{&MemberAction{}, &TrustedAction{}, &PrivilegedMemberAction{}} {
		t.Run(action.ObjectType(), func(t *testing.T) {
			unconstrained := &auth.Permit{Action: astral.String8(action.ObjectType())}
			if !unconstrained.Allows(action) {
				t.Fatal("an unconstrained permit must allow its own action")
			}

			narrowed := &auth.Permit{
				Action:      astral.String8(action.ObjectType()),
				Constraints: constrained(astral.NewString8("some later narrowing")),
			}
			if narrowed.Allows(action) {
				t.Fatal("a permit carrying a constraint must be refused")
			}
		})
	}
}

func TestTierActionsAreRegistered(t *testing.T) {
	for _, tier := range Tiers {
		if _, ok := astral.New(tier.Action()).(auth.ActionObject); !ok {
			t.Fatalf("%v is not registered as an action", tier.Action())
		}
	}
}

func mustNodeContract(t *testing.T) *auth.Contract {
	t.Helper()
	c, err := NewNodeContract(&astral.Identity{}, &astral.Identity{}, true, time.Hour)
	if err != nil {
		t.Fatalf("new node contract: %v", err)
	}
	return c
}
