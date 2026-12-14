package apphost

import (
	"bytes"
	"math"
	"reflect"
	"strings"
	"testing"

	"github.com/astralp2p/astral-go/api/auth"
	"github.com/astralp2p/astral-go/astral"
)

// The action survives its codecs, Host and nonce included, and decodes by its
// type name.
func TestHostedAppActionRoundTrip(t *testing.T) {
	_, app := vectorKey(2)
	_, node := vectorKey(1)
	sent := &HostedAppAction{Action: auth.NewAction(app), Host: node}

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

	roundTrip(t, sent, &HostedAppAction{}, &HostedAppAction{})
	roundTrip(t, &HostedAppAction{}, &HostedAppAction{}, &HostedAppAction{})
}

// A hosted_app permit allows its own action alone, and a constrained one is
// refused: the action evaluates no constraint.
func TestHostedAppActionRefusesConstrainedPermits(t *testing.T) {
	_, app := vectorKey(2)
	_, node := vectorKey(1)
	action := &HostedAppAction{Action: auth.NewAction(app), Host: node}

	plain := &auth.Permit{Action: astral.String8(action.ObjectType())}
	if !plain.Allows(action) {
		t.Fatal("an unconstrained permit must allow its own action")
	}
	if plain.Allows(&ApproveAppRegistrationAction{Action: auth.NewAction(app), RequestID: sampleRequestID()}) {
		t.Fatal("a hosted_app permit allows approve_app_registration")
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

// The permit word is what a Coldcard shows in the contract; a rename changes
// every hosted_app contract's signable text, so it must be deliberate.
func TestHostedAppPermitWord(t *testing.T) {
	const want = "hosted_app"
	if got := (HostedAppAction{}).PermitWord(); got != want {
		t.Fatalf("PermitWord = %q; want %q", got, want)
	}
	if len(want) > auth.MaxPermitWordLen {
		t.Fatalf("%q is longer than auth.MaxPermitWordLen", want)
	}
}

// worstObjectID renders at full length: no leading zero digit to trim.
func worstObjectID() *astral.ObjectID {
	id := &astral.ObjectID{Size: math.MaxUint64}
	copy(id.Hash[:], bytes.Repeat([]byte{0xff}, 32))
	return id
}

// The hosted_app contract reads "<node> grants <app> hosted_app depth 0 until
// <t>", and its worst case, with a RequestID, fits a text signer.
func TestHostedAppContractSignableText(t *testing.T) {
	node, app := worstIdentity(), worstIdentity()
	c := &auth.Contract{
		Issuer:    node,
		Subject:   app,
		Permits:   []*auth.Permit{{Action: astral.String8(HostedAppAction{}.ObjectType())}},
		ExpiresAt: worstTime,
		RequestID: worstObjectID(),
	}

	text := c.SignableText()
	want := node.String() + " grants " + app.String() + " hosted_app depth 0 until "
	if !strings.HasPrefix(text, want) {
		t.Fatalf("text %q; want it to start with %q", text, want)
	}
	if len(text) > auth.MaxContractTextLen {
		t.Fatalf("%d bytes, over auth.MaxContractTextLen: %q", len(text), text)
	}
	line := signableLine(t, c, text)
	if len(line) > 240 {
		t.Fatalf("%d bytes, over 240: %q", len(line), line)
	}
	t.Logf("%3d bytes  %s", len(line), line)
}
