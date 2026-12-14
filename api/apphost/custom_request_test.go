package apphost

import (
	"bytes"
	"crypto/ecdsa"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/astralp2p/astral-go/api/auth"
	"github.com/astralp2p/astral-go/api/crypto"
	"github.com/astralp2p/astral-go/api/user"
	"github.com/astralp2p/astral-go/astral"
)

// sampleCustomRequest is a valid request: the key of seed 1 hosts the app of
// seed 2, which asks at manage_swarm, filed at timeWithNanos and answerable
// for an hour.
func sampleCustomRequest() *CustomRequest {
	_, host := vectorKey(1)
	_, app := vectorKey(2)
	return &CustomRequest{
		FiledBy:     host,
		App:         app,
		Approver:    ApproverManageSwarm,
		DisplayText: "Share the list?",
		Payload:     []byte{1, 2, 3},
		FiledAt:     astral.Time(timeWithNanos()),
		Timeout:     astral.Time(timeWithNanos().Add(time.Hour)),
	}
}

func sampleCustomRequestResult() *CustomRequestResult {
	_, host := vectorKey(1)
	answer := &astral.ObjectID{Size: 82}
	copy(answer.Hash[:], bytes.Repeat([]byte{0xa5}, 32))
	return &CustomRequestResult{Host: host, RequestID: sampleRequestID(), AnswerID: answer, Verdict: CustomDeclined}
}

// NewCustomRequest files now with the default timeout, keeps its own copy of
// the payload, and builds a valid body from valid arguments.
func TestNewCustomRequest(t *testing.T) {
	_, host := vectorKey(1)
	_, app := vectorKey(2)
	payload := []byte("payload")

	before := time.Now()
	r := NewCustomRequest(host, app, ApproverUser, "Allow?", payload, 0)
	after := time.Now()

	if r.FiledAt.Time().Before(before) || r.FiledAt.Time().After(after) {
		t.Errorf("FiledAt %v is not now", r.FiledAt.Time())
	}
	if got := r.Timeout.Time().Sub(r.FiledAt.Time()); got != user.RequestTimeout {
		t.Errorf("default timeout %v; want %v", got, user.RequestTimeout)
	}
	if !r.ValidBody() {
		t.Errorf("request %+v is not a valid body", r)
	}
	payload[0] = 'X'
	if string(r.Payload) != "payload" {
		t.Errorf("the request shares the caller's payload: %q", r.Payload)
	}

	r = NewCustomRequest(host, app, ApproverUser, "", nil, time.Minute)
	if got := r.Timeout.Time().Sub(r.FiledAt.Time()); got != time.Minute {
		t.Errorf("timeout %v; want %v", got, time.Minute)
	}
}

// ValidBody holds each bound at its limit and refuses it one past.
func TestCustomRequestValidBody(t *testing.T) {
	for name, tc := range map[string]struct {
		mutate func(r *CustomRequest)
		valid  bool
	}{
		"sample":                   {func(*CustomRequest) {}, true},
		"user level":               {func(r *CustomRequest) { r.Approver = ApproverUser }, true},
		"no display text":          {func(r *CustomRequest) { r.DisplayText = "" }, true},
		"no payload":               {func(r *CustomRequest) { r.Payload = nil }, true},
		"display text at the cap":  {func(r *CustomRequest) { r.DisplayText = astral.String8(strings.Repeat("a", MaxCustomDisplayText)) }, true},
		"display text over":        {func(r *CustomRequest) { r.DisplayText = astral.String8(strings.Repeat("a", MaxCustomDisplayText+1)) }, false},
		"display text control":     {func(r *CustomRequest) { r.DisplayText = "line\nbreak" }, false},
		"display text DEL":         {func(r *CustomRequest) { r.DisplayText = "del\x7f" }, false},
		"display text not ASCII":   {func(r *CustomRequest) { r.DisplayText = "zażółć" }, false},
		"payload at the cap":       {func(r *CustomRequest) { r.Payload = make([]byte, MaxCustomPayload) }, true},
		"payload over":             {func(r *CustomRequest) { r.Payload = make([]byte, MaxCustomPayload+1) }, false},
		"empty level":              {func(r *CustomRequest) { r.Approver = "" }, false},
		"unknown level":            {func(r *CustomRequest) { r.Approver = "privileged" }, false},
		"zero app":                 {func(r *CustomRequest) { r.App = nil }, false},
		"zero filer":               {func(r *CustomRequest) { r.FiledBy = nil }, false},
		"timeout at the cap":       {func(r *CustomRequest) { r.Timeout = user.RequestDeadline(r.FiledAt) }, true},
		"timeout beyond the cap":   {func(r *CustomRequest) { r.Timeout = astral.Time(r.FiledAt.Time().Add(user.RequestTimeout + 1)) }, false},
		"timeout at FiledAt":       {func(r *CustomRequest) { r.Timeout = r.FiledAt }, false},
		"timeout before FiledAt":   {func(r *CustomRequest) { r.Timeout = astral.Time(r.FiledAt.Time().Add(-time.Second)) }, false},
		"zero FiledAt and Timeout": {func(r *CustomRequest) { r.FiledAt, r.Timeout = astral.Time{}, astral.Time{} }, false},
	} {
		r := sampleCustomRequest()
		tc.mutate(r)
		if got := r.ValidBody(); got != tc.valid {
			t.Errorf("%v: ValidBody = %v; want %v", name, got, tc.valid)
		}
	}
}

// A request is answerable until Timeout.
func TestCustomRequestExpired(t *testing.T) {
	r := sampleCustomRequest()
	timeout := r.Timeout.Time()
	if r.Expired(timeout) {
		t.Error("expired at Timeout")
	}
	if !r.Expired(timeout.Add(time.Nanosecond)) {
		t.Error("not expired past Timeout")
	}
}

// The text shows the level, the app and the payload's hash prefix; a level
// outside the two shows as invalid, and any payload changes the text.
func TestCustomRequestSignableText(t *testing.T) {
	r := sampleCustomRequest()
	want := "App request needs manage_swarm from app " + r.App.String() + " body 039058c6f2c0cb49"
	if got := r.SignableText(); got != want {
		t.Fatalf("text %q; want %q", got, want)
	}

	r.Approver = "user"
	if !strings.HasPrefix(r.SignableText(), "App request needs user from app ") {
		t.Errorf("user level reads %q", r.SignableText())
	}
	r.Approver = "anything else, with spaces"
	if !strings.HasPrefix(r.SignableText(), "App request needs invalid from app ") {
		t.Errorf("an unknown level reads %q", r.SignableText())
	}

	other := sampleCustomRequest()
	other.Payload = []byte{1, 2, 4}
	if other.SignableText() == sampleCustomRequest().SignableText() {
		t.Error("another payload reads the same")
	}
}

// The result's text names the host, the request and the verdict; a verdict
// outside the two shows as invalid.
func TestCustomRequestResultSignableText(t *testing.T) {
	r := sampleCustomRequestResult()
	want := r.Host.String() + " closes request " + r.RequestID.String() + " as declined"
	if got := r.SignableText(); got != want {
		t.Fatalf("text %q; want %q", got, want)
	}
	r.Verdict = "maybe"
	if !strings.HasSuffix(r.SignableText(), " as invalid") {
		t.Errorf("an unknown verdict reads %q", r.SignableText())
	}
	r.RequestID = nil
	if !strings.Contains(r.SignableText(), " closes request none as ") {
		t.Errorf("a nil request ID reads %q", r.SignableText())
	}
}

// The worst case of each signable line fits a Coldcard: the request text is
// at most 128 bytes whatever DisplayText and Payload hold.
func TestCustomRequestSignableTextWorstCase(t *testing.T) {
	req := &CustomRequest{
		FiledBy:     worstIdentity(),
		App:         worstIdentity(),
		Approver:    ApproverManageSwarm,
		DisplayText: astral.String8(strings.Repeat("\xff", 255)),
		Payload:     bytes.Repeat([]byte{0xff}, 1<<16-1),
		FiledAt:     worstTime,
		Timeout:     worstTime,
	}
	res := &CustomRequestResult{
		Host:      worstIdentity(),
		RequestID: worstObjectID(),
		AnswerID:  worstObjectID(),
		Verdict:   CustomApproved,
	}
	if n := len(req.SignableText()); n > 128 {
		t.Errorf("request text: %d bytes, over 128: %q", n, req.SignableText())
	}
	for _, obj := range []crypto.SignableTextObject{req, res} {
		line := signableLine(t, obj, obj.SignableText())
		if len(line) > 240 {
			t.Errorf("%T: %d bytes, over 240: %q", obj, len(line), line)
		}
		for i := 0; i < len(line); i++ {
			if line[i] < 0x20 || line[i] > 0x7e {
				t.Errorf("%T: byte %d is not printable ASCII: %q", obj, i, line)
				break
			}
		}
		t.Logf("%-22T %3d bytes  %s", obj, len(line), line)
	}
}

// The signatures verify against each Signer after a round trip, and stop
// verifying once a signed field changes.
func TestSignedCustomRequestAndResultVerify(t *testing.T) {
	priv, host := vectorKey(1)
	req := sampleCustomRequest()
	res := sampleCustomRequestResult()
	signedReq := &SignedCustomRequest{CustomRequest: req, FiledBySig: signHash(t, priv, req)}
	signedRes := &SignedCustomRequestResult{CustomRequestResult: res, HostSig: signHash(t, priv, res)}

	verifies := func(obj crypto.SignableObject, sig *crypto.Signature) bool {
		return ecdsa.VerifyASN1(host.PublicKey().ToECDSA(), obj.SignableHash(), sig.Data)
	}

	gotReq, err := astral.DecodeAs[*SignedCustomRequest](mustEncode(t, signedReq))
	if err != nil {
		t.Fatalf("decode request: %v", err)
	}
	gotRes, err := astral.DecodeAs[*SignedCustomRequestResult](mustEncode(t, signedRes))
	if err != nil {
		t.Fatalf("decode result: %v", err)
	}
	if !gotReq.Signer().IsEqual(host) || !gotRes.Signer().IsEqual(host) {
		t.Fatal("Signer is not the host")
	}
	if !verifies(gotReq, gotReq.Signature()) || !verifies(gotRes, gotRes.Signature()) {
		t.Fatal("a decoded signature does not verify against the host")
	}

	for field, mutate := range map[string]func(){
		"App":         func() { _, gotReq.App = vectorKey(3) },
		"Approver":    func() { gotReq.Approver = ApproverUser },
		"DisplayText": func() { gotReq.DisplayText = "other" },
		"Payload":     func() { gotReq.Payload = []byte{9} },
	} {
		before := gotReq.CustomRequest
		copied := *before
		gotReq.CustomRequest = &copied
		mutate()
		if verifies(gotReq, gotReq.Signature()) {
			t.Errorf("request with another %v still verifies", field)
		}
		gotReq.CustomRequest = before
	}
	gotRes.Verdict = CustomApproved
	if verifies(gotRes, gotRes.Signature()) {
		t.Error("result with another verdict still verifies")
	}
}

func mustEncode(t *testing.T, obj astral.Object) []byte {
	t.Helper()
	b, err := astral.EncodeBytes(obj)
	if err != nil {
		t.Fatalf("encode %v: %v", obj.ObjectType(), err)
	}
	return b
}

func TestSignedCustomRequestIsNil(t *testing.T) {
	var req *SignedCustomRequest
	var res *SignedCustomRequestResult
	if !req.IsNil() || !(&SignedCustomRequest{}).IsNil() {
		t.Error("a nil request or body does not report IsNil")
	}
	if !res.IsNil() || !(&SignedCustomRequestResult{}).IsNil() {
		t.Error("a nil result or body does not report IsNil")
	}
	if (&SignedCustomRequest{CustomRequest: sampleCustomRequest()}).IsNil() ||
		(&SignedCustomRequestResult{CustomRequestResult: sampleCustomRequestResult()}).IsNil() {
		t.Error("a signed entry reports IsNil")
	}
}

// Every app request type survives both codecs, and decodes by its type name.
func TestCustomRequestTypesRoundTrip(t *testing.T) {
	priv, _ := vectorKey(1)
	_, actor := vectorKey(1)
	req := sampleCustomRequest()
	res := sampleCustomRequestResult()
	signedRes := &SignedCustomRequestResult{CustomRequestResult: res, HostSig: signHash(t, priv, res)}
	approval := &user.SignedApproval{
		Approval:  user.NewApproval(actor, sampleRequestID()),
		IssuerSig: &crypto.Signature{Scheme: crypto.SchemeASN1, Data: []byte{1}},
	}
	level, verdict, outcome := ApproverUser, CustomApproved, OutcomeExpired

	for name, tc := range map[string]struct{ obj, fresh, json astral.Object }{
		"custom request":        {req, &CustomRequest{}, &CustomRequest{}},
		"signed custom request": {&SignedCustomRequest{CustomRequest: req, FiledBySig: signHash(t, priv, req)}, &SignedCustomRequest{}, &SignedCustomRequest{}},
		"result":                {res, &CustomRequestResult{}, &CustomRequestResult{}},
		"signed result":         {signedRes, &SignedCustomRequestResult{}, &SignedCustomRequestResult{}},
		"approve action":        {&ApproveCustomRequestAction{Action: auth.NewAction(actor), RequestID: sampleRequestID()}, &ApproveCustomRequestAction{}, &ApproveCustomRequestAction{}},
		"answered":              {&RequestAnsweredMsg{RequestID: sampleRequestID(), Outcome: OutcomeApproved, Result: signedRes, Answer: approval}, &RequestAnsweredMsg{}, &RequestAnsweredMsg{}},
		"answered expired":      {&RequestAnsweredMsg{RequestID: sampleRequestID(), Outcome: OutcomeExpired}, &RequestAnsweredMsg{}, &RequestAnsweredMsg{}},
		"approver level":        {&level, new(ApproverLevel), new(ApproverLevel)},
		"verdict":               {&verdict, new(CustomVerdict), new(CustomVerdict)},
		"outcome":               {&outcome, new(RequestOutcome), new(RequestOutcome)},
	} {
		t.Run(name, func(t *testing.T) {
			roundTrip(t, tc.obj, tc.fresh, tc.json)

			data := mustEncode(t, tc.obj)
			got, _, err := astral.Decode(bytes.NewReader(data))
			if err != nil {
				t.Fatalf("decode: %v", err)
			}
			if reflect.TypeOf(got) != reflect.TypeOf(tc.obj) {
				t.Fatalf("decoded %T; want %T", got, tc.obj)
			}
			if again := mustEncode(t, got); !bytes.Equal(again, data) {
				t.Fatal("the decoded object encodes to other bytes")
			}
		})
	}
}

// The message carries the answer as the object it is, and nothing when the
// request expired.
func TestRequestAnsweredMsgCarriesTheAnswer(t *testing.T) {
	_, actor := vectorKey(1)
	approval := &user.SignedApproval{
		Approval:  user.NewApproval(actor, sampleRequestID()),
		IssuerSig: &crypto.Signature{Scheme: crypto.SchemeASN1, Data: []byte{1}},
	}
	msg := &RequestAnsweredMsg{RequestID: sampleRequestID(), Outcome: OutcomeApproved, Answer: approval}
	got, err := astral.DecodeAs[*RequestAnsweredMsg](mustEncode(t, msg))
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	if a, ok := got.Answer.(*user.SignedApproval); !ok || !a.Issuer.IsEqual(actor) {
		t.Fatalf("Answer = %#v; want the approval", got.Answer)
	}

	expired, err := astral.DecodeAs[*RequestAnsweredMsg](mustEncode(t, &RequestAnsweredMsg{RequestID: sampleRequestID(), Outcome: OutcomeExpired}))
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	if expired.Result != nil || expired.Answer != nil {
		t.Fatalf("an expired message carries %v, %v", expired.Result, expired.Answer)
	}
}

// Each enum accepts its declared words alone.
func TestCustomRequestEnumsAreValid(t *testing.T) {
	for _, tc := range []struct {
		valid bool
		got   bool
	}{
		{true, ApproverUser.IsValid()},
		{true, ApproverManageSwarm.IsValid()},
		{false, ApproverLevel("").IsValid()},
		{false, ApproverLevel("privileged").IsValid()},
		{true, CustomApproved.IsValid()},
		{true, CustomDeclined.IsValid()},
		{false, CustomVerdict("expired").IsValid()},
		{true, OutcomeApproved.IsValid()},
		{true, OutcomeDeclined.IsValid()},
		{true, OutcomeExpired.IsValid()},
		{false, RequestOutcome("open").IsValid()},
	} {
		if tc.got != tc.valid {
			t.Errorf("IsValid = %v; want %v", tc.got, tc.valid)
		}
	}
	if ErrRequestExpired.Error() != "request expired" {
		t.Errorf("ErrRequestExpired reads %q", ErrRequestExpired.Error())
	}
}

// A permit for the app request kind approves no other kind, a permit for
// another kind does not approve it, and a constrained permit is refused.
func TestApproveCustomRequestActionIsItsOwnKind(t *testing.T) {
	_, actor := vectorKey(1)
	req := sampleRequestID()
	action := &ApproveCustomRequestAction{Action: auth.NewAction(actor), RequestID: req}
	actions := []auth.ActionObject{
		action,
		sampleApproveAppRegistration(actor),
		&user.ApproveContractRequestAction{Action: auth.NewAction(actor), RequestID: req},
		&user.ApproveJoinAction{Action: auth.NewAction(actor), RequestID: req},
		&user.ApproveExpelAction{Action: auth.NewAction(actor), RequestID: req},
	}
	for _, kind := range actions {
		permit := &auth.Permit{Action: astral.String8(kind.ObjectType())}
		for _, other := range actions {
			if got := permit.Allows(other); got != (other == kind) {
				t.Errorf("a %v permit allows %v: %v", kind.ObjectType(), other.ObjectType(), got)
			}
		}
	}

	constraints := astral.NewBundle()
	if err := constraints.Append(astral.NewString8("some later narrowing")); err != nil {
		t.Fatal(err)
	}
	narrowed := &auth.Permit{Action: astral.String8(action.ObjectType()), Constraints: constraints}
	if narrowed.Allows(action) {
		t.Fatal("a permit carrying a constraint must be refused")
	}
}
