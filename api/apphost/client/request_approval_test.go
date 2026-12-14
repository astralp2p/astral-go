package apphost

import (
	"bytes"
	"errors"
	"io"
	"testing"
	"time"

	"github.com/astralp2p/astral-go/api/apphost"
	"github.com/astralp2p/astral-go/api/auth"
	"github.com/astralp2p/astral-go/astral"
	"github.com/astralp2p/astral-go/lib/astrald"
	"github.com/astralp2p/astral-go/lib/query"
)

func sampleResult() *apphost.SignedCustomRequestResult {
	return &apphost.SignedCustomRequestResult{CustomRequestResult: &apphost.CustomRequestResult{
		Host:    astral.GenerateIdentity(),
		Verdict: apphost.CustomApproved,
	}}
}

func entryID(t *testing.T) *astral.ObjectID {
	t.Helper()
	id, err := astral.ResolveObjectID(astral.NewString8("request"))
	if err != nil {
		t.Fatal(err)
	}
	return id
}

// requireSent requires the client to have sent exactly the objects of the
// types in want, in order.
func requireSent(t *testing.T, router *recordingRouter, want ...string) []astral.Object {
	t.Helper()
	sent := decodeAll(t, router.sent.Bytes())
	var got []string
	for _, o := range sent {
		got = append(got, o.ObjectType())
	}
	if len(got) != len(want) {
		t.Fatalf("sent %q; want %q", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("sent %q; want %q", got, want)
		}
	}
	return sent
}

// The query carries approver, display_text and timeout; the payload travels
// as one blob, then eos. What the host sends before the result reaches
// progress in order, an object of a type this process does not know among
// it, and the call acks the result after its input and returns it.
func TestRequestApproval_SendsArgsAndPayloadAndAcksTheResult(t *testing.T) {
	id := entryID(t)
	answer := astral.NewUnparsedObject("test.answer", []byte{1, 2, 3})
	want := sampleResult()
	client, router := recordingClient(t, id, answer, want)

	var progress []astral.Object
	payload := []byte("the payload")
	got, err := client.RequestApproval(astral.NewContext(nil), apphost.ApproverManageSwarm, "Share the list?",
		astral.Duration(time.Minute), payload, func(o astral.Object) { progress = append(progress, o) })
	if err != nil {
		t.Fatalf("RequestApproval: %v", err)
	}
	if got == nil || !got.Host.IsEqual(want.Host) {
		t.Fatalf("got %+v; want the result", got)
	}

	path, params := query.Parse(router.queryString)
	if path != apphost.MethodRequestApproval {
		t.Fatalf("path: want %v, got %q", apphost.MethodRequestApproval, path)
	}
	if params["approver"] != "manage_swarm" || params["display_text"] != "Share the list?" || params["timeout"] == "" || len(params) != 3 {
		t.Fatalf("arguments %v", params)
	}

	sent := requireSent(t, router, "", (&astral.EOS{}).ObjectType(), (&astral.Ack{}).ObjectType())
	if blob, ok := sent[0].(*astral.Blob); !ok || !bytes.Equal(*blob, payload) {
		t.Fatalf("object 0 is %#v; want the payload blob", sent[0])
	}

	if len(progress) != 2 {
		t.Fatalf("progress saw %d objects; want 2", len(progress))
	}
	if p, ok := progress[0].(*astral.ObjectID); !ok || !p.IsEqual(id) {
		t.Fatalf("progress 0 is %#v; want the entry ID", progress[0])
	}
	if u, ok := progress[1].(*astral.UnparsedObject); !ok || u.Type != answer.Type {
		t.Fatalf("progress 1 is %#v; want the unparsed answer", progress[1])
	}
}

// An empty display text and a zero timeout send no argument, and an empty
// payload still sends its blob.
func TestRequestApproval_OmitsUnsetArguments(t *testing.T) {
	client, router := recordingClient(t, sampleResult())
	if _, err := client.RequestApproval(astral.NewContext(nil), apphost.ApproverUser, "", 0, nil, nil); err != nil {
		t.Fatalf("RequestApproval: %v", err)
	}
	_, params := query.Parse(router.queryString)
	if params["approver"] != "user" || len(params) != 1 {
		t.Fatalf("want the approver argument alone, got %v", params)
	}
	requireSent(t, router, "", (&astral.EOS{}).ObjectType(), (&astral.Ack{}).ObjectType())
}

// Expiry ends the stream with apphost.ErrRequestExpired, which the call acks
// and returns.
func TestRequestApproval_AcksAndReturnsExpiry(t *testing.T) {
	client, router := recordingClient(t, entryID(t), apphost.ErrRequestExpired)
	got, err := client.RequestApproval(astral.NewContext(nil), apphost.ApproverUser, "", 0, []byte{1}, nil)
	if got != nil || !errors.Is(err, apphost.ErrRequestExpired) {
		t.Fatalf("got %v, %v; want nil, %v", got, err, apphost.ErrRequestExpired)
	}
	requireSent(t, router, "", (&astral.EOS{}).ObjectType(), (&astral.Ack{}).ObjectType())
}

// A refusal returns as the error and an answer that ends without an outcome
// is an unexpected end; neither is acked.
func TestRequestApproval_NoOutcomeIsNotAcked(t *testing.T) {
	for name, tc := range map[string]struct {
		answer []astral.Object
		want   error
	}{
		"refused":   {[]astral.Object{auth.ErrNotPermitted}, auth.ErrNotPermitted},
		"cut short": {[]astral.Object{entryID(t)}, io.ErrUnexpectedEOF},
	} {
		t.Run(name, func(t *testing.T) {
			client, router := recordingClient(t, tc.answer...)
			got, err := client.RequestApproval(astral.NewContext(nil), apphost.ApproverUser, "", 0, []byte{1}, nil)
			if got != nil || !errors.Is(err, tc.want) {
				t.Fatalf("got %v, %v; want nil, %v", got, err, tc.want)
			}
			requireSent(t, router, "", (&astral.EOS{}).ObjectType())
		})
	}
}

// A host refuses a caller it does not authorize before it reads the payload.
// The caller gets the refusal whatever it has left to send, over each
// transport, and the call returns without waiting on ctx.
func TestRequestApproval_ReturnsARefusalSentBeforeThePayloadIsRead(t *testing.T) {
	payload := make([]byte, transportBufferBytes)
	for name, router := range refusingHosts(t, apphost.MethodRequestApproval, auth.ErrNotPermitted) {
		t.Run(name, func(t *testing.T) {
			client := New(nil, astrald.New(router))
			done := make(chan error, 1)
			go func() {
				_, err := client.RequestApproval(astral.NewContext(nil), apphost.ApproverUser, "", 0, payload, nil)
				done <- err
			}()

			select {
			case err := <-done:
				if !errors.Is(err, auth.ErrNotPermitted) {
					t.Fatalf("err = %v; want %v", err, auth.ErrNotPermitted)
				}
			case <-time.After(5 * time.Second):
				t.Fatal("still sending the payload 5 s after the host refused")
			}
		})
	}
}
