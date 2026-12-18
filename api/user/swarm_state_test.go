package user

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/astralp2p/astral-go/api/auth"
	"github.com/astralp2p/astral-go/api/crypto"
	"github.com/astralp2p/astral-go/astral"
)

func dummySig() *crypto.Signature {
	return &crypto.Signature{Scheme: crypto.SchemeASN1, Data: astral.Bytes16("dummy-signature-bytes")}
}

func sampleRequestID() *astral.ObjectID {
	id := &astral.ObjectID{Size: 77}
	copy(id.Hash[:], bytes.Repeat([]byte{0x5a}, 32))
	return id
}

// signedEntries returns one populated value of every new signed entry type.
func signedEntries() []astral.Object {
	filer, subject := astral.GenerateIdentity(), astral.GenerateIdentity()
	cr := NewContractRequest(filer, subject, []*auth.Clause{{Type: "test.action", Delegation: 2}})
	return []astral.Object{
		&SignedContractRequest{ContractRequest: cr, FiledBySig: dummySig()},
		&SignedJoinRequest{JoinRequest: NewJoinRequest(subject, filer, "manage_swarm,manage_user_data"), CarrierSig: dummySig()},
		&SignedExpelRequest{ExpelRequest: NewExpelRequest(filer, subject), FiledBySig: dummySig()},
		&SignedApproval{Approval: NewApproval(filer, sampleRequestID()), IssuerSig: dummySig()},
		&SignedDecline{Decline: NewDecline(filer, sampleRequestID()), IssuerSig: dummySig()},
	}
}

// sameObject compares two objects by ObjectID, which covers every field the
// codec writes, and by their JSON form, which shows a readable diff.
func sameObject(t *testing.T, want, got astral.Object) {
	t.Helper()
	wantID, err := astral.ResolveObjectID(want)
	if err != nil {
		t.Fatalf("resolve want: %v", err)
	}
	gotID, err := astral.ResolveObjectID(got)
	if err != nil {
		t.Fatalf("resolve got: %v", err)
	}
	if *wantID != *gotID {
		wj, _ := json.Marshal(want)
		gj, _ := json.Marshal(got)
		t.Fatalf("%s changed across round trip:\nwant %s\ngot  %s", want.ObjectType(), wj, gj)
	}
}

func TestSwarmEntries_BinaryRoundTrip(t *testing.T) {
	for _, orig := range signedEntries() {
		data, err := astral.EncodeBytes(orig)
		if err != nil {
			t.Fatalf("%s encode: %v", orig.ObjectType(), err)
		}
		got, err := astral.DecodeAs[astral.Object](data)
		if err != nil {
			t.Fatalf("%s decode: %v", orig.ObjectType(), err)
		}
		sameObject(t, orig, got)
	}
}

func TestSwarmEntries_JSONRoundTrip(t *testing.T) {
	for _, orig := range signedEntries() {
		data, err := json.Marshal(orig)
		if err != nil {
			t.Fatalf("%s marshal: %v", orig.ObjectType(), err)
		}
		got := astral.New(orig.ObjectType())
		if got == nil {
			t.Fatalf("%s not registered", orig.ObjectType())
		}
		if err := json.Unmarshal(data, got); err != nil {
			t.Fatalf("%s unmarshal: %v", orig.ObjectType(), err)
		}
		sameObject(t, orig, got)
	}
}

// TestSwarmEntries_BodyRoundTrip covers the unsigned bodies, which carry the
// signable hash.
func TestSwarmEntries_BodyRoundTrip(t *testing.T) {
	for _, e := range signedEntries() {
		body := e.(interface{ SignableHash() []byte })
		var obj astral.Object
		switch v := e.(type) {
		case *SignedContractRequest:
			obj = v.ContractRequest
		case *SignedJoinRequest:
			obj = v.JoinRequest
		case *SignedExpelRequest:
			obj = v.ExpelRequest
		case *SignedApproval:
			obj = v.Approval
		case *SignedDecline:
			obj = v.Decline
		}
		data, err := astral.EncodeBytes(obj)
		if err != nil {
			t.Fatalf("%s encode: %v", obj.ObjectType(), err)
		}
		bin, err := astral.DecodeAs[astral.Object](data)
		if err != nil {
			t.Fatalf("%s decode: %v", obj.ObjectType(), err)
		}
		sameObject(t, obj, bin)

		j, err := json.Marshal(obj)
		if err != nil {
			t.Fatalf("%s marshal: %v", obj.ObjectType(), err)
		}
		js := astral.New(obj.ObjectType())
		if err := json.Unmarshal(j, js); err != nil {
			t.Fatalf("%s unmarshal: %v", obj.ObjectType(), err)
		}
		sameObject(t, obj, js)

		if !bytes.Equal(body.SignableHash(), bin.(interface{ SignableHash() []byte }).SignableHash()) {
			t.Fatalf("%s signable hash changed", obj.ObjectType())
		}
	}
}

func TestSwarmEnums_RoundTrip(t *testing.T) {
	values := []astral.Object{}
	for _, v := range []RequestStatus{RequestOpen, RequestFulfilled, RequestExpired} {
		v := v
		values = append(values, &v)
	}

	for _, orig := range values {
		data, err := astral.EncodeBytes(orig)
		if err != nil {
			t.Fatalf("%s encode: %v", orig.ObjectType(), err)
		}
		bin, err := astral.DecodeAs[astral.Object](data)
		if err != nil {
			t.Fatalf("%s decode: %v", orig.ObjectType(), err)
		}
		sameObject(t, orig, bin)

		j, err := json.Marshal(orig)
		if err != nil {
			t.Fatalf("%s marshal: %v", orig.ObjectType(), err)
		}
		js := astral.New(orig.ObjectType())
		if err := json.Unmarshal(j, js); err != nil {
			t.Fatalf("%s unmarshal: %v", orig.ObjectType(), err)
		}
		sameObject(t, orig, js)
	}
}

func TestSwarmEnums_IsValid(t *testing.T) {
	if RequestStatus("").IsValid() || RequestStatus("admin").IsValid() {
		t.Fatal("an undeclared value reports valid")
	}
	if !RequestOpen.IsValid() {
		t.Fatal("a declared value reports invalid")
	}
}

func TestRequestTimeout(t *testing.T) {
	filed := astral.Time(time.Unix(1700000000, 0))
	at := func(d time.Duration) astral.Time { return astral.Time(filed.Time().Add(d)) }

	for d, want := range map[time.Duration]bool{
		0:                      false,
		-time.Second:           false,
		time.Second:            true,
		RequestTimeout:         true,
		RequestTimeout + 1:     false,
		2 * RequestTimeout:     false,
		RequestTimeout / 2:     true,
		-RequestTimeout - 1:    false,
		RequestTimeout - 1:     true,
		time.Nanosecond:        true,
		time.Duration(1 << 62): false,
	} {
		if got := ValidRequestTimeout(filed, at(d)); got != want {
			t.Errorf("ValidRequestTimeout(+%v) = %v, want %v", d, got, want)
		}
	}
	if !RequestDeadline(filed).Time().Equal(at(RequestTimeout).Time()) {
		t.Error("RequestDeadline is not FiledAt + RequestTimeout")
	}

	r := NewJoinRequest(astral.GenerateIdentity(), astral.GenerateIdentity(), "")
	if !r.ValidTimeout() || r.Expired(r.FiledAt.Time()) || !r.Expired(r.Timeout.Time().Add(time.Nanosecond)) {
		t.Error("a new request has the default timeout")
	}
}

func TestNewMembership(t *testing.T) {
	issuer, subject := astral.GenerateIdentity(), astral.GenerateIdentity()
	at := astral.Time(time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC))
	member := SwarmMemberRole{}.ObjectType()
	manager, trusted := SwarmManagerRole{}.ObjectType(), SwarmTrustedMemberRole{}.ObjectType()

	for _, tc := range []struct {
		name    string
		request *astral.ObjectID
		roles   []string
		clauses []string
		text    string // the clauses the signable text names
	}{
		{"no request", nil, nil, []string{member}, " member depth 0 until "},
		{"a request", sampleRequestID(), nil, []string{member}, " member depth 0 until "},
		{"manager", nil, []string{manager}, []string{member, manager}, " member,manage_swarm depth 0 until "},
		{"trusted member", sampleRequestID(), []string{trusted}, []string{member, trusted}, " member,manage_user_data depth 0 until "},
		{"both: the highest only", sampleRequestID(), []string{trusted, manager}, []string{member, manager}, " member,manage_swarm depth 0 until "},
		{"a management action", nil, []string{ManageSwarmAction{}.ObjectType()}, []string{member, manager}, " member,manage_swarm depth 0 until "},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, err := NewMembership(issuer, subject, tc.request, at, tc.roles...)
			if err != nil {
				t.Fatal(err)
			}
			if !IsMembership(c) {
				t.Fatalf("IsMembership refused %+v", c)
			}
			if c.RequestID != tc.request {
				t.Fatalf("requestID not carried")
			}
			if !c.Issuer.IsEqual(issuer) || !c.Subject.IsEqual(subject) || !c.ExpiresAt.Time().Equal(at.Time()) {
				t.Fatalf("issuer, subject or expiry not carried: %+v", c)
			}
			var got []string
			for i, p := range c.Clauses {
				if err := auth.ValidateClause(p, false); err != nil {
					t.Fatalf("clause %d invalid: %v", i, err)
				}
				if p.Delegation != 0 || p.Constraints != nil {
					t.Fatalf("clause %d: want Delegation 0 and no constraints: %+v", i, p)
				}
				got = append(got, string(p.Type))
			}
			if !slices.Equal(got, tc.clauses) {
				t.Fatalf("clauses %q; want %q", got, tc.clauses)
			}
			if !strings.Contains(c.SignableText(), tc.text) {
				t.Fatalf("signable text %q lacks %q", c.SignableText(), tc.text)
			}
			membershipRoundTrip(t, c)

			again, err := NewMembership(issuer, subject, tc.request, at, tc.roles...)
			if err != nil {
				t.Fatal(err)
			}
			var b1, b2 bytes.Buffer
			if _, err := c.WriteTo(&b1); err != nil {
				t.Fatal(err)
			}
			if _, err := again.WriteTo(&b2); err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(b1.Bytes(), b2.Bytes()) {
				t.Fatal("the same arguments built two different bodies")
			}
		})
	}

	for name, bad := range map[string]struct {
		issuer, subject *astral.Identity
		at              astral.Time
		roles           []string
	}{
		"no issuer":        {nil, subject, at, nil},
		"no subject":       {issuer, nil, at, nil},
		"no expiry":        {issuer, subject, astral.Time{}, nil},
		"the member role":  {issuer, subject, at, []string{member}},
		"the member":       {issuer, subject, at, []string{MemberAction{}.ObjectType()}},
		"another action":   {issuer, subject, at, []string{"mod.test.other_action"}},
		"no role":          {issuer, subject, at, []string{""}},
		"a role twice":     {issuer, subject, at, []string{manager, manager}},
		"after a role":     {issuer, subject, at, []string{manager, "mod.test.other_action"}},
		"both then a copy": {issuer, subject, at, []string{manager, trusted, manager}},
	} {
		if _, err := NewMembership(bad.issuer, bad.subject, nil, bad.at, bad.roles...); err == nil {
			t.Errorf("%s: NewMembership succeeded", name)
		}
	}
}

func TestJoinMembershipExpiry(t *testing.T) {
	filed := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	req := &JoinRequest{
		Joiner:  astral.GenerateIdentity(),
		Carrier: astral.GenerateIdentity(),
		FiledAt: astral.Time(filed),
		Timeout: RequestDeadline(astral.Time(filed)),
	}
	const validity = 30 * 24 * time.Hour
	full := filed.Add(validity)

	for _, tc := range []struct {
		name   string
		issuer astral.Time
		want   time.Time
	}{
		{"user key, no bound", astral.Time{}, full},
		{"issuer outlives the validity", astral.Time(full.Add(time.Hour)), full},
		{"issuer expires first", astral.Time(filed.Add(time.Hour)), filed.Add(time.Hour)},
		{"issuer expires at the same time", astral.Time(full), full},
	} {
		got := JoinMembershipExpiry(req, validity, tc.issuer)
		if !got.Time().Equal(tc.want) {
			t.Errorf("%s: got %v, want %v", tc.name, got, tc.want)
		}
		if again := JoinMembershipExpiry(req, validity, tc.issuer); !again.Time().Equal(got.Time()) {
			t.Errorf("%s: a second call gave %v, then %v", tc.name, got, again)
		}
	}

	if !JoinMembershipExpiry(nil, validity, astral.Time{}).Time().IsZero() {
		t.Error("a nil request has no expiry")
	}
	if _, err := NewMembership(req.Carrier, req.Joiner, sampleRequestID(), JoinMembershipExpiry(nil, validity, astral.Time{})); err == nil {
		t.Error("NewMembership accepted the zero expiry of a nil request")
	}
}

func TestMemberAction_RefusesConstraints(t *testing.T) {
	cs := astral.NewBundle()
	if err := cs.Append(astral.NewString8("x")); err != nil {
		t.Fatal(err)
	}
	a := MemberAction{}
	if !a.ApplyConstraints(nil) || a.ApplyConstraints(cs) {
		t.Errorf("%T: constraints are refused, none are allowed", a)
	}
	if a.PermitWord() != "member" {
		t.Errorf("PermitWord = %q; want member", a.PermitWord())
	}
}

// --- signable text: the worst case of every signable type fits a Coldcard ---

// signableLine is the text a text signer such as a Coldcard signs: the 15-byte
// commitment in base64, then SignableText (astrald mod/crypto formatSignableText).
func signableLine(t *testing.T, obj crypto.SignableTextObject, text string) string {
	t.Helper()
	hash := obj.SignableHash()
	if len(hash) < 15 {
		t.Fatalf("%T: no signable hash", obj)
	}
	return "[" + base64.StdEncoding.EncodeToString(hash[0:15]) + "] " + text
}

// worstIdentity renders like every identity, as 66 hex characters.
func worstIdentity() *astral.Identity { return astral.GenerateIdentity() }

// worstObjectID renders at full length: no leading zero digit to trim.
func worstObjectID() *astral.ObjectID {
	id := &astral.ObjectID{Size: math.MaxUint64}
	copy(id.Hash[:], bytes.Repeat([]byte{0xff}, 32))
	return id
}

// worstTime is the latest astral.Time (UnixNano in 64 bits).
var worstTime = astral.Time(time.Unix(0, math.MaxInt64))

func TestSignableText_WorstCase(t *testing.T) {
	cr := &ContractRequest{FiledBy: worstIdentity(), Identity: worstIdentity(), Timeout: worstTime}
	jr := &JoinRequest{Joiner: worstIdentity(), Carrier: worstIdentity(), Powers: "manage_swarm,manage_user_data", Timeout: worstTime}
	jx := &JoinRequest{Joiner: worstIdentity(), Carrier: worstIdentity(), Powers: astral.String8(strings.Repeat("x", 255)), Timeout: worstTime}
	er := &ExpelRequest{FiledBy: worstIdentity(), Subject: worstIdentity(), Timeout: worstTime}
	ap := &Approval{Issuer: worstIdentity(), RequestID: worstObjectID()}
	de := &Decline{Issuer: worstIdentity(), RequestID: worstObjectID()}
	ex := &Expulsion{Issuer: worstIdentity(), Subject: worstIdentity(), ExpelledAt: worstTime}
	ms, err := NewMembership(worstIdentity(), worstIdentity(), worstObjectID(), worstTime, SwarmManagerRole{}.ObjectType())
	if err != nil {
		t.Fatal(err)
	}
	// a membership is a contract: auth tests the permit-list worst case

	pr := &ContractProposal{Contract: ms, ProposedBy: worstIdentity()}
	// the text names the contract by its ID: print the widest ID in its place
	prText := strings.Replace(pr.SignableText(), mustID(t, ms).String(), worstObjectID().String(), 1)

	for _, tc := range []struct {
		obj  crypto.SignableTextObject
		text string
	}{
		{cr, contractRequestText(cr, math.MaxUint32)},
		{jr, jr.SignableText()},
		{jx, jx.SignableText()}, // Powers that are not valid show as "invalid powers"
		{er, er.SignableText()},
		{ap, ap.SignableText()},
		{de, de.SignableText()},
		{ex, ex.SignableText()},
		{ms, ms.SignableText()}, // the member and manager roles
		{pr, prText},
	} {
		line := signableLine(t, tc.obj, tc.text)
		if len(line) > 240 {
			t.Errorf("%T: %d bytes, over 240: %q", tc.obj, len(line), line)
		}
		for i := 0; i < len(line); i++ {
			if line[i] < 0x20 || line[i] > 0x7e {
				t.Errorf("%T: byte %d is not printable ASCII: %q", tc.obj, i, line)
				break
			}
		}
		t.Logf("%-22T %3d bytes  %s", tc.obj, len(line), line)
	}
	if n := len(jr.SignableText()); n > 210 {
		t.Errorf("JoinRequest text: %d bytes, over the documented 210", n)
	}
}

func TestIsMembership(t *testing.T) {
	issuer, subject := astral.GenerateIdentity(), astral.GenerateIdentity()
	at := astral.Time(time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC))
	for _, roles := range [][]string{nil, {SwarmManagerRole{}.ObjectType()}, {SwarmTrustedMemberRole{}.ObjectType()}} {
		m, err := NewMembership(issuer, subject, nil, at, roles...)
		if err != nil {
			t.Fatal(err)
		}
		if !IsMembership(m) {
			t.Fatalf("IsMembership refused a membership NewMembership built with %v", roles)
		}
	}

	member := astral.String8(SwarmMemberRole{}.ObjectType())
	manager := astral.String8(SwarmManagerRole{}.ObjectType())
	other := astral.String8("mod.test.other_action")
	for name, c := range map[string]*auth.Contract{
		"role after":  {Clauses: []*auth.Clause{{Type: member}, {Type: manager}}},
		"role before": {Clauses: []*auth.Clause{{Type: manager}, {Type: member}}},
		"extra":       {Clauses: []*auth.Clause{{Type: other}, {Type: member}}},
		"nil clause":  {Clauses: []*auth.Clause{nil, {Type: member}}},
	} {
		if !IsMembership(c) {
			t.Errorf("IsMembership refused %v", name)
		}
	}
	for name, c := range map[string]*auth.Contract{
		"nil":               nil,
		"no clause":         {},
		"other clause":      {Clauses: []*auth.Clause{{Type: other}}},
		"manager only":      {Clauses: []*auth.Clause{{Type: manager}}},
		"the former permit": {Clauses: []*auth.Clause{{Type: astral.String8(MemberAction{}.ObjectType())}}},
		"nil clause":        {Clauses: []*auth.Clause{nil}},
	} {
		if IsMembership(c) {
			t.Errorf("IsMembership accepted %v", name)
		}
	}
}

// membershipRoundTrip shows a membership with a request link survives the
// SwarmState form, both signatures included, in binary and JSON.
func membershipRoundTrip(t *testing.T, m *auth.Contract) {
	t.Helper()
	sc := &auth.SignedContract{Contract: m, IssuerSig: dummySig(), SubjectSig: dummySig()}
	data, err := astral.EncodeBytes(sc)
	if err != nil {
		t.Fatalf("encode: %v", err)
	}
	bin, err := astral.DecodeAs[*auth.SignedContract](data)
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	sameObject(t, sc, bin)

	j, err := json.Marshal(sc)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	var js auth.SignedContract
	if err := json.Unmarshal(j, &js); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	sameObject(t, sc, &js)

	got := bin.Contract
	if !IsMembership(got) {
		t.Fatalf("IsMembership refused the membership after a round trip: %+v", got)
	}
	if (got.RequestID == nil) != (m.RequestID == nil) || (m.RequestID != nil && *got.RequestID != *m.RequestID) {
		t.Fatalf("requestID changed: got %v, want %v", got.RequestID, m.RequestID)
	}
}
