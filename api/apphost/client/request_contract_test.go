package apphost

import (
	"errors"
	"io"
	"testing"
	"time"

	"github.com/astralp2p/astral-go/api/apphost"
	"github.com/astralp2p/astral-go/api/auth"
	"github.com/astralp2p/astral-go/astral"
	"github.com/astralp2p/astral-go/lib/astrald"
)

func appContract() *auth.SignedContract {
	return &auth.SignedContract{Contract: &auth.Contract{
		Issuer:  astral.GenerateIdentity(),
		Subject: astral.GenerateIdentity(),
		Permits: []*auth.Permit{{Action: "mod.auth.see_objects_action"}},
	}}
}

// The query carries no arguments; the permits travel on the channel with
// their constraints, ended by eos. What the host sends before the contract
// reaches progress in order, an answer of a type this process does not know
// among it, and the call returns the contract.
func TestRequestContract_SendsPermitsThenEOSAndReturnsTheContract(t *testing.T) {
	requestID, err := astral.ResolveObjectID(astral.NewString8("request"))
	if err != nil {
		t.Fatal(err)
	}
	answer := astral.NewUnparsedObject("test.answer", []byte{1, 2, 3})
	want := appContract()
	client, router := recordingClient(t, requestID, answer, want)

	var progress []astral.Object
	permits := []*auth.Permit{discoveryPermit(t, "inference"), {Action: "mod.auth.see_objects_action"}}
	got, err := client.RequestContract(astral.NewContext(nil), permits, func(o astral.Object) { progress = append(progress, o) })
	if err != nil {
		t.Fatalf("RequestContract: %v", err)
	}

	noArguments(t, router, apphost.MethodRequestContract)
	sent := decodeAll(t, router.sent.Bytes())
	if len(sent) != 3 {
		t.Fatalf("sent %d objects; want two permits and eos", len(sent))
	}
	if p, ok := sent[0].(*auth.Permit); !ok || scopeServices(t, p)[0] != "inference" {
		t.Fatalf("object 0 is %#v; want the discovery permit with its scope", sent[0])
	}
	if p, ok := sent[1].(*auth.Permit); !ok || p.Action != permits[1].Action {
		t.Fatalf("object 1 is %#v; want %v", sent[1], permits[1].Action)
	}
	if _, ok := sent[2].(*astral.EOS); !ok {
		t.Fatalf("object 2 is %s; want eos", sent[2].ObjectType())
	}

	if len(progress) != 2 {
		t.Fatalf("progress saw %d objects; want 2", len(progress))
	}
	if id, ok := progress[0].(*astral.ObjectID); !ok || !id.IsEqual(requestID) {
		t.Fatalf("progress 0 is %#v; want the request ID", progress[0])
	}
	if u, ok := progress[1].(*astral.UnparsedObject); !ok || u.Type != answer.Type {
		t.Fatalf("progress 1 is %#v; want the unparsed answer", progress[1])
	}
	if got == nil || !got.Subject.IsEqual(want.Subject) {
		t.Fatalf("got %+v; want the contract to the app", got)
	}
}

// An end the host sends returns as the error, and an answer that ends without
// a contract is an unexpected end, not a nil contract with a nil error. A nil
// progress skips what comes before.
func TestRequestContract_NoContractIsAnError(t *testing.T) {
	requestID, err := astral.ResolveObjectID(astral.NewString8("request"))
	if err != nil {
		t.Fatal(err)
	}
	expired := astral.NewError("contract request expired")
	permits := []*auth.Permit{{Action: "mod.auth.see_objects_action"}}

	client, _ := recordingClient(t, requestID, expired)
	got, err := client.RequestContract(astral.NewContext(nil), permits, nil)
	if got != nil || err == nil || err.Error() != expired.Error() {
		t.Fatalf("got %v, %v; want nil, %q", got, err, expired)
	}

	client, _ = recordingClient(t, requestID)
	got, err = client.RequestContract(astral.NewContext(nil), permits, nil)
	if got != nil || !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatalf("got %v, %v; want nil, %v", got, err, io.ErrUnexpectedEOF)
	}
}

// A nil permit is refused before the query is routed, so nothing reaches the
// host and no send fails on it.
func TestRequestContract_RefusesANilPermit(t *testing.T) {
	client, router := recordingClient(t, appContract())
	permits := []*auth.Permit{{Action: "mod.auth.see_objects_action"}, nil}
	got, err := client.RequestContract(astral.NewContext(nil), permits, nil)
	if got != nil || !errors.Is(err, apphost.ErrProtocolError) {
		t.Fatalf("got %v, %v; want nil, %v", got, err, apphost.ErrProtocolError)
	}
	if router.queryString != "" {
		t.Fatalf("routed %q; want no query", router.queryString)
	}
}

// A host refuses a caller it does not authorize before it reads the permits.
// The caller gets the refusal whatever it has left to send, over each
// transport, and the call returns without waiting on ctx.
func TestRequestContract_ReturnsARefusalSentBeforeThePermitsAreRead(t *testing.T) {
	permits := bulkPermits(transportBufferBytes)
	for name, router := range refusingHosts(t, apphost.MethodRequestContract, auth.ErrNotPermitted) {
		t.Run(name, func(t *testing.T) {
			client := New(nil, astrald.New(router))
			done := make(chan error, 1)
			go func() {
				_, err := client.RequestContract(astral.NewContext(nil), permits, nil)
				done <- err
			}()

			select {
			case err := <-done:
				if !errors.Is(err, auth.ErrNotPermitted) {
					t.Fatalf("err = %v; want %v", err, auth.ErrNotPermitted)
				}
			case <-time.After(5 * time.Second):
				t.Fatal("still sending permits 5 s after the host refused")
			}
		})
	}
}
