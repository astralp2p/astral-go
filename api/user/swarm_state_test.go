package user

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"math"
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
	cr := NewContractRequest(filer, subject, []*auth.Permit{{Action: "test.action", Delegation: 2}})
	return []astral.Object{
		&SignedContractRequest{ContractRequest: cr, FiledBySig: dummySig()},
		&SignedJoinRequest{JoinRequest: NewJoinRequest(subject, filer), CarrierSig: dummySig()},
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

	r := NewJoinRequest(astral.GenerateIdentity(), astral.GenerateIdentity())
	if !r.ValidTimeout() || r.Expired(r.FiledAt.Time()) || !r.Expired(r.Timeout.Time().Add(time.Nanosecond)) {
		t.Error("a new request has the default timeout")
	}
}

func TestNewMembership(t *testing.T) {
	issuer, subject := astral.GenerateIdentity(), astral.GenerateIdentity()
	for _, request := range []*astral.ObjectID{nil, sampleRequestID()} {
		c, err := NewMembership(issuer, subject, request, time.Hour)
		if err != nil {
			t.Fatal(err)
		}
		if !IsMembership(c) {
			t.Fatalf("IsMembership refused %+v", c)
		}
		if c.RequestID != request {
			t.Fatalf("requestID not carried")
		}
		if err := auth.ValidatePermit(c.Permits[0]); err != nil {
			t.Fatalf("permit invalid: %v", err)
		}
		if !strings.Contains(c.SignableText(), " member depth 0 until ") {
			t.Fatalf("signable text lacks the member word or depth: %q", c.SignableText())
		}
		membershipRoundTrip(t, c)
	}

	for _, bad := range []struct {
		issuer, subject *astral.Identity
		d               time.Duration
	}{
		{nil, subject, time.Hour},
		{issuer, nil, time.Hour},
		{issuer, subject, 0},
	} {
		if _, err := NewMembership(bad.issuer, bad.subject, nil, bad.d); err == nil {
			t.Errorf("NewMembership(%v, %v, %v) succeeded", bad.issuer, bad.subject, bad.d)
		}
	}
}

func TestNewMembershipUntil(t *testing.T) {
	issuer, subject := astral.GenerateIdentity(), astral.GenerateIdentity()
	request := sampleRequestID()
	at := astral.Time(time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC))

	c1, err := NewMembershipUntil(issuer, subject, request, at)
	if err != nil {
		t.Fatal(err)
	}
	c2, err := NewMembershipUntil(issuer, subject, request, at)
	if err != nil {
		t.Fatal(err)
	}
	if !c1.ExpiresAt.Time().Equal(at.Time()) || c1.RequestID != request || !IsMembership(c1) {
		t.Fatalf("NewMembershipUntil: %+v", c1)
	}
	var b1, b2 bytes.Buffer
	if _, err := c1.WriteTo(&b1); err != nil {
		t.Fatal(err)
	}
	if _, err := c2.WriteTo(&b2); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(b1.Bytes(), b2.Bytes()) {
		t.Fatal("the same arguments built two different bodies")
	}

	for _, bad := range []struct {
		issuer, subject *astral.Identity
		at              astral.Time
	}{
		{nil, subject, at},
		{issuer, nil, at},
		{issuer, subject, astral.Time{}},
	} {
		if _, err := NewMembershipUntil(bad.issuer, bad.subject, nil, bad.at); err == nil {
			t.Errorf("NewMembershipUntil(%v, %v, %v) succeeded", bad.issuer, bad.subject, bad.at)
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
	if _, err := NewMembershipUntil(req.Carrier, req.Joiner, sampleRequestID(), JoinMembershipExpiry(nil, validity, astral.Time{})); err == nil {
		t.Error("NewMembershipUntil accepted the zero expiry of a nil request")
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
	jr := &JoinRequest{Joiner: worstIdentity(), Carrier: worstIdentity(), Timeout: worstTime}
	er := &ExpelRequest{FiledBy: worstIdentity(), Subject: worstIdentity(), Timeout: worstTime}
	ap := &Approval{Issuer: worstIdentity(), RequestID: worstObjectID()}
	de := &Decline{Issuer: worstIdentity(), RequestID: worstObjectID()}
	ex := &Expulsion{Issuer: worstIdentity(), Subject: worstIdentity(), ExpelledAt: worstTime}
	ms, err := NewMembership(worstIdentity(), worstIdentity(), worstObjectID(), time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	ms.ExpiresAt = worstTime
	// a membership is a contract: auth tests the permit-list worst case
	var mgmt []*auth.Contract
	for _, action := range ManagementActions {
		c, err := NewManagementContract(worstIdentity(), worstIdentity(), action, worstTime)
		if err != nil {
			t.Fatal(err)
		}
		c.RequestID = worstObjectID()
		mgmt = append(mgmt, c)
	}

	pr := &ContractProposal{Contract: ms, ProposedBy: worstIdentity()}
	// the text names the contract by its ID: print the widest ID in its place
	prText := strings.Replace(pr.SignableText(), mustID(t, ms).String(), worstObjectID().String(), 1)

	for _, tc := range []struct {
		obj  crypto.SignableTextObject
		text string
	}{
		{cr, contractRequestText(cr, math.MaxUint32)},
		{jr, jr.SignableText()},
		{er, er.SignableText()},
		{ap, ap.SignableText()},
		{de, de.SignableText()},
		{ex, ex.SignableText()},
		{ms, ms.SignableText()}, // one member permit
		{mgmt[0], mgmt[0].SignableText()},
		{mgmt[1], mgmt[1].SignableText()}, // the longest permit word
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
	if n := len(jr.SignableText()); n > 175 {
		t.Errorf("JoinRequest text: %d bytes, over the documented 175", n)
	}
	for _, c := range append([]*auth.Contract{ms}, mgmt...) {
		if n := len(c.SignableText()); n > auth.MaxContractTextLen {
			t.Errorf("contract text: %d bytes, over auth.MaxContractTextLen: %q", n, c.SignableText())
		}
	}
}

func TestIsMembership(t *testing.T) {
	issuer, subject := astral.GenerateIdentity(), astral.GenerateIdentity()
	m, err := NewMembership(issuer, subject, nil, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	if !IsMembership(m) {
		t.Fatal("IsMembership refused a membership NewMembership built")
	}
	cs := astral.NewBundle()
	if err := cs.Append(astral.NewString8("x")); err != nil {
		t.Fatal(err)
	}
	member := astral.String8(MemberAction{}.ObjectType())
	for name, c := range map[string]*auth.Contract{
		"nil":          nil,
		"no permit":    {},
		"delegable":    {Permits: []*auth.Permit{{Action: member, Delegation: 1}}},
		"constrained":  {Permits: []*auth.Permit{{Action: member, Constraints: cs}}},
		"extra":        {Permits: []*auth.Permit{{Action: member}, {Action: "mod.test.other_action"}}},
		"two members":  {Permits: []*auth.Permit{{Action: member}, {Action: member}}},
		"other permit": {Permits: []*auth.Permit{{Action: "mod.test.other_action"}}},
		"management":   {Permits: []*auth.Permit{{Action: astral.String8(ManageSwarmAction{}.ObjectType())}}},
		"nil permit":   {Permits: []*auth.Permit{nil}},
	} {
		if IsMembership(c) {
			t.Errorf("IsMembership accepted %v", name)
		}
	}
}

func TestNewManagementContract(t *testing.T) {
	issuer, subject := astral.GenerateIdentity(), astral.GenerateIdentity()
	at := astral.Time(time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC))

	for _, tc := range []struct {
		action, word string
	}{
		{ManageSwarmAction{}.ObjectType(), "manage_swarm"},
		{ManageUserDataAction{}.ObjectType(), "manage_user_data"},
	} {
		c, err := NewManagementContract(issuer, subject, tc.action, at)
		if err != nil {
			t.Fatalf("%s: %v", tc.action, err)
		}
		if len(c.Permits) != 1 || string(c.Permits[0].Action) != tc.action || c.Permits[0].Delegation != 0 ||
			!noConstraints(c.Permits[0].Constraints) {
			t.Fatalf("%s: want one undelegable, unconstrained permit: %+v", tc.action, c.Permits)
		}
		if !c.Issuer.IsEqual(issuer) || !c.Subject.IsEqual(subject) || !c.ExpiresAt.Time().Equal(at.Time()) || c.RequestID != nil {
			t.Fatalf("%s: %+v", tc.action, c)
		}
		if err := auth.ValidatePermit(c.Permits[0]); err != nil {
			t.Fatalf("%s permit invalid: %v", tc.action, err)
		}
		if !strings.Contains(c.SignableText(), " "+tc.word+" depth 0 until ") {
			t.Fatalf("signable text lacks %q or depth: %q", tc.word, c.SignableText())
		}
		if got, ok := ManagementOf(c); !ok || got != tc.action {
			t.Fatalf("ManagementOf = %q %v; want %q", got, ok, tc.action)
		}
		if IsMembership(c) {
			t.Fatalf("%s: a management contract is no membership", tc.action)
		}
	}

	swarm := ManageSwarmAction{}.ObjectType()
	for _, bad := range []struct {
		name            string
		issuer, subject *astral.Identity
		action          string
		at              astral.Time
	}{
		{"no issuer", nil, subject, swarm, at},
		{"no subject", issuer, nil, swarm, at},
		{"no expiry", issuer, subject, swarm, astral.Time{}},
		{"member", issuer, subject, MemberAction{}.ObjectType(), at},
		{"other", issuer, subject, "mod.test.other_action", at},
		{"empty", issuer, subject, "", at},
	} {
		if _, err := NewManagementContract(bad.issuer, bad.subject, bad.action, bad.at); err == nil {
			t.Errorf("%s: NewManagementContract succeeded", bad.name)
		}
	}
}

func TestManagementOf(t *testing.T) {
	cs := astral.NewBundle()
	if err := cs.Append(astral.NewString8("x")); err != nil {
		t.Fatal(err)
	}
	swarm := astral.String8(ManageSwarmAction{}.ObjectType())
	data := astral.String8(ManageUserDataAction{}.ObjectType())

	for name, tc := range map[string]struct {
		c    *auth.Contract
		want string
	}{
		"manage_swarm":     {&auth.Contract{Permits: []*auth.Permit{{Action: swarm}}}, string(swarm)},
		"manage_user_data": {&auth.Contract{Permits: []*auth.Permit{{Action: data}}}, string(data)},
		"nil":              {nil, ""},
		"no permit":        {&auth.Contract{}, ""},
		"nil permit":       {&auth.Contract{Permits: []*auth.Permit{nil}}, ""},
		"delegable":        {&auth.Contract{Permits: []*auth.Permit{{Action: swarm, Delegation: 1}}}, ""},
		"constrained":      {&auth.Contract{Permits: []*auth.Permit{{Action: swarm, Constraints: cs}}}, ""},
		"both":             {&auth.Contract{Permits: []*auth.Permit{{Action: swarm}, {Action: data}}}, ""},
		"extra":            {&auth.Contract{Permits: []*auth.Permit{{Action: swarm}, {Action: "mod.test.other_action"}}}, ""},
		"membership":       {&auth.Contract{Permits: []*auth.Permit{{Action: astral.String8(MemberAction{}.ObjectType())}}}, ""},
		"other":            {&auth.Contract{Permits: []*auth.Permit{{Action: "mod.test.other_action"}}}, ""},
	} {
		got, ok := ManagementOf(tc.c)
		if got != tc.want || ok != (tc.want != "") {
			t.Errorf("%s: ManagementOf = %q %v; want %q", name, got, ok, tc.want)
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
