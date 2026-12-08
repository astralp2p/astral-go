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
			c := mustMembership(t, issuer, subject, tier, nil)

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

func TestNewMembershipCarriesRequestID(t *testing.T) {
	issuer, subject := astral.GenerateIdentity(), astral.GenerateIdentity()

	for _, requestID := range []*astral.ObjectID{nil, sampleRequestID()} {
		c := mustMembership(t, issuer, subject, TierMember, requestID)
		if c.RequestID != requestID {
			t.Fatalf("request id: got %v, want %v", c.RequestID, requestID)
		}
	}
}

func TestNewMembershipRejectsInvalidTier(t *testing.T) {
	issuer, subject := astral.GenerateIdentity(), astral.GenerateIdentity()

	for _, tier := range []Tier{"", "owner", "Member", "privileged"} {
		if c, err := NewMembership(issuer, subject, tier, nil, time.Hour); err == nil {
			t.Fatalf("tier %q: got %+v, want an error", tier, c)
		}
	}
}

func TestNewMembershipRejectsMissingPartiesAndDuration(t *testing.T) {
	issuer, subject := astral.GenerateIdentity(), astral.GenerateIdentity()

	for _, tc := range []struct {
		name            string
		issuer, subject *astral.Identity
		duration        time.Duration
	}{
		{"nil issuer", nil, subject, time.Hour},
		{"nil subject", issuer, nil, time.Hour},
		{"zero issuer", &astral.Identity{}, subject, time.Hour},
		{"zero subject", issuer, &astral.Identity{}, time.Hour},
		{"zero duration", issuer, subject, 0},
		{"negative duration", issuer, subject, -time.Hour},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if c, err := NewMembership(tc.issuer, tc.subject, TierMember, nil, tc.duration); err == nil {
				t.Fatalf("got %+v, want an error", c)
			}
		})
	}
}

func TestContractTierRoundTrip(t *testing.T) {
	issuer, subject := astral.GenerateIdentity(), astral.GenerateIdentity()

	for _, tier := range Tiers {
		got, ok := ContractTier(mustMembership(t, issuer, subject, tier, nil))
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
		{"invalid tier", &auth.Contract{Permits: []*auth.Permit{
			{Action: astral.String8(Tier("owner").Action())},
		}}},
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
	c := mustMembership(t, astral.GenerateIdentity(), astral.GenerateIdentity(), TierTrusted, nil)
	c.Permits = append(c.Permits, &auth.Permit{Action: astral.String8(SeeSwarmAction{}.ObjectType())})

	if tier, ok := ContractTier(c); !ok || tier != TierTrusted {
		t.Fatalf("got %v, %v; want trusted", tier, ok)
	}
}

func TestMembershipContractEncodingRoundTrip(t *testing.T) {
	for _, tier := range Tiers {
		t.Run(tier.String(), func(t *testing.T) {
			sent := mustMembership(t, astral.GenerateIdentity(), astral.GenerateIdentity(), tier, sampleRequestID())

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
			if got.RequestID == nil || *got.RequestID != *sent.RequestID {
				t.Fatalf("decoded request id: got %v, want %v", got.RequestID, sent.RequestID)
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
			if js.RequestID == nil || *js.RequestID != *sent.RequestID {
				t.Fatalf("json request id: got %v, want %v", js.RequestID, sent.RequestID)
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

func mustMembership(t *testing.T, issuer, subject *astral.Identity, tier Tier, requestID *astral.ObjectID) *auth.Contract {
	t.Helper()
	c, err := NewMembership(issuer, subject, tier, requestID, time.Hour)
	if err != nil {
		t.Fatalf("new membership: %v", err)
	}
	return c
}

func sampleRequestID() *astral.ObjectID {
	id := &astral.ObjectID{Size: 1234}
	copy(id.Hash[:], bytes.Repeat([]byte{0xab}, 32))
	return id
}
