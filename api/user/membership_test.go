package user

import (
	"bytes"
	"encoding/hex"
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

func TestNewMembershipRejectsInvalidInput(t *testing.T) {
	issuer, subject := astral.GenerateIdentity(), astral.GenerateIdentity()

	for _, tc := range []struct {
		name            string
		issuer, subject *astral.Identity
		tier            Tier
		duration        time.Duration
	}{
		{"nil issuer", nil, subject, TierMember, time.Hour},
		{"nil subject", issuer, nil, TierMember, time.Hour},
		{"zero issuer", &astral.Identity{}, subject, TierMember, time.Hour},
		{"zero subject", issuer, &astral.Identity{}, TierMember, time.Hour},
		{"empty tier", issuer, subject, "", time.Hour},
		{"unknown tier", issuer, subject, "owner", time.Hour},
		{"tier in another case", issuer, subject, "Member", time.Hour},
		{"tier prefix", issuer, subject, "privileged", time.Hour},
		{"zero duration", issuer, subject, TierMember, 0},
		{"negative duration", issuer, subject, TierMember, -time.Hour},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, err := NewMembership(tc.issuer, tc.subject, tc.tier, nil, tc.duration)
			if err == nil {
				t.Fatalf("got %+v, want an error", c)
			}
			if c != nil {
				t.Fatalf("got %+v with error %v, want no contract", c, err)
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

// TestContractTierIgnoresDelegableOrConstrainedPermit pins that ContractTier
// reads only the permit action: a delegable or constrained tier permit still
// names its tier. Permit.Allows refuses the constrained one
// (TestTierActionsRefuseConstrainedPermits).
func TestContractTierIgnoresDelegableOrConstrainedPermit(t *testing.T) {
	for name, change := range map[string]func(p *auth.Permit){
		"delegable":   func(p *auth.Permit) { p.Delegation = 1 },
		"constrained": func(p *auth.Permit) { p.Constraints = constrained(astral.NewString8("some later narrowing")) },
	} {
		t.Run(name, func(t *testing.T) {
			c := mustMembership(t, astral.GenerateIdentity(), astral.GenerateIdentity(), TierTrusted, nil)
			change(c.Permits[0])

			if tier, ok := ContractTier(c); !ok || tier != TierTrusted {
				t.Fatalf("got %v, %v; want trusted", tier, ok)
			}
		})
	}
}

// TestMembershipSignableTextNamesTier pins the line a text signer such as a
// Coldcard shows for each tier: the tier word, never a bare permit count, so
// the user sees which tier a signature grants.
func TestMembershipSignableTextNamesTier(t *testing.T) {
	const issuer, subject = goldenIssuer, goldenSubject
	for _, tc := range []struct {
		tier Tier
		want string
	}{
		{TierMember, issuer + " grants " + subject + " member depth 0 until 2027-12-08 00:00:00"},
		{TierTrusted, issuer + " grants " + subject + " trusted depth 0 until 2027-12-08 00:00:00"},
		{TierPrivilegedMember, issuer + " grants " + subject + " privileged_member depth 0 until 2027-12-08 00:00:00"},
	} {
		t.Run(tc.tier.String(), func(t *testing.T) {
			c := mustMembership(t, mustIdentity(t, issuer), mustIdentity(t, subject), tc.tier, sampleRequestID())
			c.ExpiresAt = astral.Time(time.Date(2027, 12, 8, 0, 0, 0, 0, time.UTC))

			if got := c.SignableText(); got != tc.want {
				t.Fatalf("signable text:\n got %q\nwant %q", got, tc.want)
			}
		})
	}
}

// TestTierWireNamesMatchMain pins what the interim and main lines must agree
// on: the four tier type names, their encodings and the tier words. The
// vectors were written by astral-go main cff1c5d1; a rename in either line
// fails here.
func TestTierWireNamesMatchMain(t *testing.T) {
	action := auth.Action{Nonce: 0x0102030405060708, ActorID: mustIdentity(t, goldenIssuer)}
	tier := TierPrivilegedMember

	for _, tc := range []struct {
		obj     astral.Object
		name    string
		encoded string
	}{
		{&MemberAction{action}, "mod.user.member_action",
			"166d6f642e757365722e6d656d6265725f616374696f6e0102030405060708010279be667ef9dcbbac55a06295ce870b07029bfcdb2dce28d959f2815b16f81798"},
		{&TrustedAction{action}, "mod.user.trusted_action",
			"176d6f642e757365722e747275737465645f616374696f6e0102030405060708010279be667ef9dcbbac55a06295ce870b07029bfcdb2dce28d959f2815b16f81798"},
		{&PrivilegedMemberAction{action}, "mod.user.privileged_member_action",
			"216d6f642e757365722e70726976696c656765645f6d656d6265725f616374696f6e0102030405060708010279be667ef9dcbbac55a06295ce870b07029bfcdb2dce28d959f2815b16f81798"},
		{&tier, "mod.user.tier",
			"0d6d6f642e757365722e746965721170726976696c656765645f6d656d626572"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.obj.ObjectType(); got != tc.name {
				t.Fatalf("object type: got %v, want %v", got, tc.name)
			}
			b, err := astral.EncodeBytes(tc.obj)
			if err != nil {
				t.Fatalf("encode: %v", err)
			}
			if got := hex.EncodeToString(b); got != tc.encoded {
				t.Fatalf("encoding:\n got %v\nwant %v", got, tc.encoded)
			}
			decoded, _, err := astral.Decode(bytes.NewReader(b))
			if err != nil {
				t.Fatalf("decode by type name: %v", err)
			}
			if again, err := astral.EncodeBytes(decoded); err != nil || !bytes.Equal(again, b) {
				t.Fatalf("decoded %T encodes to %x, %v", decoded, again, err)
			}
		})
	}

	for word, tr := range map[string]Tier{"member": TierMember, "trusted": TierTrusted, "privileged_member": TierPrivilegedMember} {
		if string(tr) != word {
			t.Fatalf("tier word: got %q, want %q", tr, word)
		}
		if w, ok := astral.New(tr.Action()).(auth.PermitWorder); !ok || w.PermitWord() != word {
			t.Fatalf("%v does not name itself %q in a signable text", tr.Action(), word)
		}
	}

	j, err := TierTrusted.MarshalJSON()
	if err != nil || string(j) != `"trusted"` {
		t.Fatalf("json: got %s, %v; want \"trusted\"", j, err)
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

// goldenIssuer and goldenSubject are the secp256k1 generator G and 2G.
const (
	goldenIssuer  = "0279be667ef9dcbbac55a06295ce870b07029bfcdb2dce28d959f2815b16f81798"
	goldenSubject = "02c6047f9441ed7d6d3045406e95c07cd85c778e4b8cef3ca7abac09b95c709ee5"
)

func mustIdentity(t *testing.T, s string) *astral.Identity {
	t.Helper()
	id, err := astral.ParseIdentity(s)
	if err != nil {
		t.Fatalf("parse identity: %v", err)
	}
	return id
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
