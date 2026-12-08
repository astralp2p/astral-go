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

// NewMembershipUntil reads no clock: the same arguments build the same bytes.
func TestNewMembershipUntilIsDeterministic(t *testing.T) {
	issuer, subject := astral.GenerateIdentity(), astral.GenerateIdentity()
	at := astral.Time(timeWithNanos())

	var bodies [2][]byte
	for i := range bodies {
		c, err := NewMembershipUntil(issuer, subject, TierTrusted, sampleRequestID(), at)
		if err != nil {
			t.Fatalf("new membership: %v", err)
		}
		if !TierOnly(c, TierTrusted) || !c.ExpiresAt.Time().Equal(at.Time()) {
			t.Fatalf("got %+v", c)
		}
		if bodies[i], err = astral.EncodeBytes(c); err != nil {
			t.Fatalf("encode: %v", err)
		}
	}
	if !bytes.Equal(bodies[0], bodies[1]) {
		t.Fatal("the same arguments built two bodies")
	}

	if c, err := NewMembershipUntil(issuer, subject, TierTrusted, nil, astral.Time{}); err == nil {
		t.Fatalf("zero expiry: got %+v, want an error", c)
	}
}

// The user key issues every membership that answers a join and holds no
// membership of its own, so the expiry is FiledAt plus the validity astrald
// passes, a year. An issuer's earlier expiry bounds it.
func TestJoinMembershipExpiryIsFiledAtPlus365d(t *testing.T) {
	const year = 365 * 24 * time.Hour
	req := &JoinRequest{FiledAt: astral.Time(timeWithNanos())}
	full := timeWithNanos().Add(year)

	for _, c := range []struct {
		name   string
		issuer astral.Time
		want   time.Time
	}{
		{"user key, no bound", astral.Time{}, full},
		{"issuer outlives it", astral.Time(full.Add(time.Hour)), full},
		{"issuer expires first", astral.Time(full.Add(-time.Hour)), full.Add(-time.Hour)},
	} {
		got := JoinMembershipExpiry(req, year, c.issuer)
		if !got.Time().Equal(c.want) {
			t.Errorf("%v: got %v, want %v", c.name, got.Time(), c.want)
		}
	}

	if got := JoinMembershipExpiry(nil, year, astral.Time{}); !got.Time().IsZero() {
		t.Errorf("nil request: got %v, want the zero time", got.Time())
	}
}

func TestTierOnlyRejectsExtraPermits(t *testing.T) {
	c := mustMembership(t, astral.GenerateIdentity(), astral.GenerateIdentity(), TierTrusted, nil)
	if !TierOnly(c, TierTrusted) {
		t.Fatal("TierOnly refused a membership NewMembership built")
	}
	if TierOnly(c, TierMember) {
		t.Fatal("TierOnly accepted another tier")
	}

	tier := astral.String8(TierTrusted.Action())
	for name, c := range map[string]*auth.Contract{
		"nil":         nil,
		"no permit":   {},
		"nil permit":  {Permits: []*auth.Permit{nil}},
		"delegable":   {Permits: []*auth.Permit{{Action: tier, Delegation: 1}}},
		"constrained": {Permits: []*auth.Permit{{Action: tier, Constraints: constrained(astral.NewString8("x"))}}},
		"extra":       {Permits: []*auth.Permit{{Action: tier}, {Action: astral.String8(SeeSwarmAction{}.ObjectType())}}},
	} {
		if TierOnly(c, TierTrusted) {
			t.Errorf("TierOnly accepted %v", name)
		}
	}
}

// MembershipOf adds the tier and nothing else: the view shares the contract and
// encodes as the signed contract alone.
func TestMembershipOfView(t *testing.T) {
	for _, tier := range Tiers {
		sc := &auth.SignedContract{Contract: mustMembership(t, astral.GenerateIdentity(), astral.GenerateIdentity(), tier, sampleRequestID())}
		m, ok := MembershipOf(sc)
		if !ok || m.Tier != tier || m.SignedContract != sc {
			t.Fatalf("%v: got %+v, %v", tier, m, ok)
		}

		var view, contract bytes.Buffer
		if _, err := m.WriteTo(&view); err != nil {
			t.Fatalf("%v: write view: %v", tier, err)
		}
		if _, err := sc.WriteTo(&contract); err != nil {
			t.Fatalf("%v: write contract: %v", tier, err)
		}
		if !bytes.Equal(view.Bytes(), contract.Bytes()) || m.ObjectType() != sc.ObjectType() {
			t.Fatalf("%v: the view does not encode as its contract", tier)
		}
	}

	two := &auth.Contract{Permits: []*auth.Permit{
		{Action: astral.String8(TierMember.Action())},
		{Action: astral.String8(TierTrusted.Action())},
	}}
	for name, sc := range map[string]*auth.SignedContract{
		"nil":              nil,
		"no body":          {},
		"node contract":    {Contract: mustNodeContract(t)},
		"two tier permits": {Contract: two},
	} {
		if m, ok := MembershipOf(sc); ok {
			t.Errorf("%v: got %+v, want no membership", name, m)
		}
	}
}
