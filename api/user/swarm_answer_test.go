package user

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"math"
	"reflect"
	"testing"

	"github.com/astralp2p/astral-go/api/auth"
	"github.com/astralp2p/astral-go/api/crypto"
	"github.com/astralp2p/astral-go/astral"
	"github.com/decred/dcrd/dcrec/secp256k1/v4"
)

// answerIssuerKey is G, the secp256k1 generator: private key 1.
const answerIssuerKey = "0279be667ef9dcbbac55a06295ce870b07029bfcdb2dce28d959f2815b16f81798"

func answerIssuer(t *testing.T) *astral.Identity {
	t.Helper()
	id, err := astral.ParseIdentity(answerIssuerKey)
	if err != nil {
		t.Fatalf("identity: %v", err)
	}
	return id
}

// answerRequestID is the request every golden answer names.
func answerRequestID() *astral.ObjectID {
	id := &astral.ObjectID{Size: 77}
	copy(id.Hash[:], bytes.Repeat([]byte{0x5a}, 32))
	return id
}

// answerSig stands in for a signature; the codec does not check it.
func answerSig() *crypto.Signature {
	return &crypto.Signature{Scheme: crypto.SchemeASN1, Data: bytes.Repeat([]byte{0x5a}, 8)}
}

// widestRequestID renders at full length: no leading zero digit to trim.
func widestRequestID() *astral.ObjectID {
	id := &astral.ObjectID{Size: math.MaxUint64}
	copy(id.Hash[:], bytes.Repeat([]byte{0xff}, 32))
	return id
}

// goldenAnswers were written by astral-go main cff1c5d1 for G answering
// answerRequestID: encoded is astral.EncodeBytes, id is
// astral.ResolveObjectID, text is SignableText. Interim and main must agree
// on all three, byte for byte.
var goldenAnswers = []struct {
	name    string
	object  func(*testing.T) astral.Object
	encoded string
	id      string
	text    string
}{
	{
		name:    "approval",
		object:  func(t *testing.T) astral.Object { return NewApproval(answerIssuer(t), answerRequestID()) },
		encoded: "116d6f642e757365722e617070726f76616c010279be667ef9dcbbac55a06295ce870b07029bfcdb2dce28d959f2815b16f8179801000000000000004d5a5a5a5a5a5a5a5a5a5a5a5a5a5a5a5a5a5a5a5a5a5a5a5a5a5a5a5a5a5a5a5a",
		id:      "data1gntep46onydtjiqbqzmpz7t3o6q47ksq6pa88rsdgszbofaps75p1",
		text:    answerIssuerKey + " approves request data1r4s14mjpfws14mjpfws14mjpfws14mjpfws14mjpfws14mjpfws14",
	},
	{
		name: "signed approval",
		object: func(t *testing.T) astral.Object {
			return &SignedApproval{Approval: NewApproval(answerIssuer(t), answerRequestID()), IssuerSig: answerSig()}
		},
		encoded: "186d6f642e757365722e7369676e65645f617070726f76616c01010279be667ef9dcbbac55a06295ce870b07029bfcdb2dce28d959f2815b16f8179801000000000000004d5a5a5a5a5a5a5a5a5a5a5a5a5a5a5a5a5a5a5a5a5a5a5a5a5a5a5a5a5a5a5a5a010461736e3100085a5a5a5a5a5a5a5a",
		id:      "data181pi3r1uqs4ng44awffnan3iwmzhw4gbiepzh7g1pz1s7scp8rx5i",
		text:    answerIssuerKey + " approves request data1r4s14mjpfws14mjpfws14mjpfws14mjpfws14mjpfws14mjpfws14",
	},
	{
		name:    "decline",
		object:  func(t *testing.T) astral.Object { return NewDecline(answerIssuer(t), answerRequestID()) },
		encoded: "106d6f642e757365722e6465636c696e65010279be667ef9dcbbac55a06295ce870b07029bfcdb2dce28d959f2815b16f8179801000000000000004d5a5a5a5a5a5a5a5a5a5a5a5a5a5a5a5a5a5a5a5a5a5a5a5a5a5a5a5a5a5a5a5a",
		id:      "data1gbxbxzhe4thy9ycgzedfx3p53tdubty8c5grkrjzpb1pmutosccpe",
		text:    answerIssuerKey + " declines request data1r4s14mjpfws14mjpfws14mjpfws14mjpfws14mjpfws14mjpfws14",
	},
	{
		name: "signed decline",
		object: func(t *testing.T) astral.Object {
			return &SignedDecline{Decline: NewDecline(answerIssuer(t), answerRequestID()), IssuerSig: answerSig()}
		},
		encoded: "176d6f642e757365722e7369676e65645f6465636c696e6501010279be667ef9dcbbac55a06295ce870b07029bfcdb2dce28d959f2815b16f8179801000000000000004d5a5a5a5a5a5a5a5a5a5a5a5a5a5a5a5a5a5a5a5a5a5a5a5a5a5a5a5a5a5a5a5a010461736e3100085a5a5a5a5a5a5a5a",
		id:      "data18og9xmu9xe9g5geq98jyujs7dzkbzus93tx6ejwpuqg5bt9xujd5h",
		text:    answerIssuerKey + " declines request data1r4s14mjpfws14mjpfws14mjpfws14mjpfws14mjpfws14mjpfws14",
	},
	{
		name:    "approval of no request",
		object:  func(t *testing.T) astral.Object { return NewApproval(answerIssuer(t), nil) },
		encoded: "116d6f642e757365722e617070726f76616c010279be667ef9dcbbac55a06295ce870b07029bfcdb2dce28d959f2815b16f8179800",
		id:      "data1d1nukwh3a74xqa5d7geyiu5fwx1hxu6i4gob8165ogp9w1tukz6jz",
		text:    answerIssuerKey + " approves request none",
	},
}

// TestApprovalDeclineMatchMainGolden also decodes each vector by its type name
// and writes it back, so a reader that knows only the wire gets the same bytes.
func TestApprovalDeclineMatchMainGolden(t *testing.T) {
	for _, g := range goldenAnswers {
		t.Run(g.name, func(t *testing.T) {
			obj := g.object(t)
			b, err := astral.EncodeBytes(obj)
			if err != nil {
				t.Fatalf("encode: %v", err)
			}
			if got := hex.EncodeToString(b); got != g.encoded {
				t.Fatalf("encoding:\n got %v\nwant %v", got, g.encoded)
			}
			id, err := astral.ResolveObjectID(obj)
			if err != nil {
				t.Fatalf("object id: %v", err)
			}
			if id.String() != g.id {
				t.Fatalf("object id: got %v, want %v", id, g.id)
			}
			if got := obj.(crypto.SignableTextObject).SignableText(); got != g.text {
				t.Fatalf("text:\n got %q\nwant %q", got, g.text)
			}

			decoded, _, err := astral.Decode(bytes.NewReader(b))
			if err != nil {
				t.Fatalf("decode: %v", err)
			}
			if decoded.ObjectType() != obj.ObjectType() {
				t.Fatalf("decoded %v, want %v", decoded.ObjectType(), obj.ObjectType())
			}
			again, err := astral.EncodeBytes(decoded)
			if err != nil {
				t.Fatalf("encode decoded: %v", err)
			}
			if !bytes.Equal(again, b) {
				t.Fatal("the decoded answer encodes to other bytes")
			}
		})
	}
}

// signedAnswer is what a reader checks on a decoded SignedApproval or
// SignedDecline: the body's hash and signer, and the issuer's signature.
type signedAnswer interface {
	crypto.SignableObject
	Signer() *astral.Identity
	Signature() *crypto.Signature
}

// signedAnswerKinds makes each answer that issuer gives to req, and its signed
// form.
var signedAnswerKinds = []struct {
	name   string
	answer func(issuer *astral.Identity, req *astral.ObjectID) crypto.SignableObject
	sign   func(body crypto.SignableObject, sig *crypto.Signature) signedAnswer
}{
	{
		name: "approval",
		answer: func(issuer *astral.Identity, req *astral.ObjectID) crypto.SignableObject {
			return NewApproval(issuer, req)
		},
		sign: func(body crypto.SignableObject, sig *crypto.Signature) signedAnswer {
			return &SignedApproval{Approval: body.(*Approval), IssuerSig: sig}
		},
	},
	{
		name: "decline",
		answer: func(issuer *astral.Identity, req *astral.ObjectID) crypto.SignableObject {
			return NewDecline(issuer, req)
		},
		sign: func(body crypto.SignableObject, sig *crypto.Signature) signedAnswer {
			return &SignedDecline{Decline: body.(*Decline), IssuerSig: sig}
		},
	},
}

// The issuer signs SignableHash, which is the hash of the answer's object ID.
// A reader that knows only the type name gets an answer whose Signer is the
// issuer and whose signature verifies. The signature fails for the same
// answer to another request.
func TestSignedAnswersDecodeByTypeName(t *testing.T) {
	priv := secp256k1.PrivKeyFromBytes(append(make([]byte, 31), 1)) // G
	issuer := answerIssuer(t)
	for _, kind := range signedAnswerKinds {
		t.Run(kind.name, func(t *testing.T) {
			body := kind.answer(issuer, sampleRequestID())
			id, err := astral.ResolveObjectID(body)
			if err != nil {
				t.Fatalf("object id: %v", err)
			}
			if !bytes.Equal(body.SignableHash(), id.Hash[:]) {
				t.Fatalf("SignableHash is %x, want the object ID hash %x", body.SignableHash(), id.Hash)
			}
			sig, err := ecdsa.SignASN1(rand.Reader, priv.ToECDSA(), body.SignableHash())
			if err != nil {
				t.Fatalf("sign: %v", err)
			}

			got := decodeSignedAnswer(t, kind.sign(body, &crypto.Signature{Scheme: crypto.SchemeASN1, Data: sig}))
			if !got.Signer().IsEqual(issuer) {
				t.Fatalf("Signer is %v, want the issuer %v", got.Signer(), issuer)
			}
			if got.Signature() == nil || !bytes.Equal(got.Signature().Data, sig) {
				t.Fatalf("Signature is %v, want the issuer's signature", got.Signature())
			}
			if !bytes.Equal(got.SignableHash(), id.Hash[:]) {
				t.Fatalf("decoded SignableHash is %x, want %x", got.SignableHash(), id.Hash)
			}
			pub := issuer.PublicKey().ToECDSA()
			if !ecdsa.VerifyASN1(pub, got.SignableHash(), got.Signature().Data) {
				t.Fatal("the decoded answer does not verify")
			}
			other := kind.answer(issuer, widestRequestID())
			if ecdsa.VerifyASN1(pub, other.SignableHash(), got.Signature().Data) {
				t.Error("the signature also verifies the answer to another request")
			}
		})
	}
}

// decodeSignedAnswer sends a signed answer through the wire and decodes it by
// its type name alone.
func decodeSignedAnswer(t *testing.T, sent signedAnswer) signedAnswer {
	t.Helper()
	data, err := astral.EncodeBytes(sent)
	if err != nil {
		t.Fatalf("encode: %v", err)
	}
	obj, _, err := astral.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	if reflect.TypeOf(obj) != reflect.TypeOf(sent) {
		t.Fatalf("decoded %T, want %T", obj, sent)
	}
	return obj.(signedAnswer)
}

func TestSignedAnswersIsNil(t *testing.T) {
	var nilApproval *SignedApproval
	var nilDecline *SignedDecline
	for name, isNil := range map[string]bool{
		"nil signed approval":   nilApproval.IsNil(),
		"approval with no body": (&SignedApproval{}).IsNil(),
		"nil signed decline":    nilDecline.IsNil(),
		"decline with no body":  (&SignedDecline{}).IsNil(),
	} {
		if !isNil {
			t.Errorf("%v: IsNil is false", name)
		}
	}
	if (&SignedApproval{Approval: &Approval{}}).IsNil() || (&SignedDecline{Decline: &Decline{}}).IsNil() {
		t.Error("a signed answer with a body is nil")
	}
}

// RequestStatus encodes as its string8 word, on the wire and in JSON, so a
// control plane reads the word as written here.
func TestRequestStatusValues(t *testing.T) {
	for status, word := range map[RequestStatus]string{
		RequestOpen:      "open",
		RequestFulfilled: "fulfilled",
		RequestExpired:   "expired",
	} {
		t.Run(word, func(t *testing.T) {
			if string(status) != word || status.String() != word {
				t.Fatalf("status is %q, want %q", status, word)
			}
			if !status.IsValid() {
				t.Fatal("a declared status is not valid")
			}

			b, err := astral.EncodeBytes(&status)
			if err != nil {
				t.Fatalf("encode: %v", err)
			}
			want := append([]byte{byte(len("mod.user.request_status"))}, "mod.user.request_status"...)
			want = append(append(want, byte(len(word))), word...)
			if !bytes.Equal(b, want) {
				t.Fatalf("encoding: got %x, want %x", b, want)
			}
			decoded, _, err := astral.Decode(bytes.NewReader(b))
			if err != nil {
				t.Fatalf("decode: %v", err)
			}
			if got, ok := decoded.(*RequestStatus); !ok || *got != status {
				t.Fatalf("decoded %#v, want %v", decoded, status)
			}

			j, err := json.Marshal(status)
			if err != nil || string(j) != `"`+word+`"` {
				t.Fatalf("json: %s, %v", j, err)
			}
			var back RequestStatus
			if err := json.Unmarshal(j, &back); err != nil || back != status {
				t.Fatalf("json round trip: %v, %v", back, err)
			}
		})
	}

	for _, s := range []RequestStatus{"", "pending", "declined", "approved", "offered", "Open"} {
		if s.IsValid() {
			t.Errorf("%q is valid", s)
		}
	}
}

// answerActions returns one of each answer action, for G and sampleRequestID.
func answerActions(t *testing.T) []auth.ActionObject {
	actor, req := answerIssuer(t), sampleRequestID()
	return []auth.ActionObject{
		&ApproveAppRegistrationAction{Action: auth.NewAction(actor), RequestID: req},
		&ApproveContractRequestAction{Action: auth.NewAction(actor), RequestID: req},
		&ApproveJoinAction{Action: auth.NewAction(actor), RequestID: req},
		&ApproveExpelAction{Action: auth.NewAction(actor), RequestID: req},
	}
}

// TestAnswerActionObjectTypes pins the type names, which permits name, and
// shows that a permit for one kind approves no other kind and that a
// constrained permit is refused.
func TestAnswerActionObjectTypes(t *testing.T) {
	want := []string{
		"mod.user.approve_app_registration_action",
		"mod.user.approve_contract_request_action",
		"mod.user.approve_join_action",
		"mod.user.approve_expel_action",
	}
	actions := answerActions(t)
	for i, action := range actions {
		t.Run(want[i], func(t *testing.T) {
			if action.ObjectType() != want[i] {
				t.Fatalf("type is %v", action.ObjectType())
			}
			made := astral.New(want[i])
			if reflect.TypeOf(made) != reflect.TypeOf(action) {
				t.Fatalf("%v makes a %T, want %T", want[i], made, action)
			}

			permit := &auth.Permit{Action: astral.String8(want[i])}
			for _, other := range actions {
				if got := permit.Allows(other); got != (other == action) {
					t.Errorf("a %v permit allows %v: %v", want[i], other.ObjectType(), got)
				}
			}

			narrowed := &auth.Permit{
				Action:      astral.String8(want[i]),
				Constraints: constrained(astral.NewString8("some later narrowing")),
			}
			if narrowed.Allows(action) {
				t.Fatal("a permit carrying a constraint must be refused")
			}
		})
	}
}

func TestAnswerActionsDecodeByTypeName(t *testing.T) {
	for _, sent := range answerActions(t) {
		t.Run(sent.ObjectType(), func(t *testing.T) {
			data, err := astral.EncodeBytes(sent)
			if err != nil {
				t.Fatalf("encode: %v", err)
			}
			obj, _, err := astral.Decode(bytes.NewReader(data))
			if err != nil {
				t.Fatalf("decode: %v", err)
			}
			if !reflect.DeepEqual(obj, sent) {
				t.Fatalf("decoded %#v, want %#v", obj, sent)
			}
			got := obj.(auth.ActionObject)
			if got.Id() != sent.Id() || !got.Actor().IsEqual(sent.Actor()) {
				t.Fatalf("nonce or actor changed: %v %v", got.Id(), got.Actor())
			}
		})
	}
}
