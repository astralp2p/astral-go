package apphost

import (
	"errors"
	"testing"

	"github.com/astralp2p/astral-go/api/apphost"
	"github.com/astralp2p/astral-go/api/auth"
	"github.com/astralp2p/astral-go/astral"
	"github.com/astralp2p/astral-go/lib/query"
)

// The query names the request in its one argument and sends no input; the
// answers reach progress, and the call acks the result and returns it.
func TestRequestOutcome_NamesTheRequestAndAcksTheResult(t *testing.T) {
	id := entryID(t)
	answer := astral.NewUnparsedObject("test.answer", []byte{1})
	want := sampleResult()
	client, router := recordingClient(t, answer, want)

	var progress []astral.Object
	got, err := client.RequestOutcome(astral.NewContext(nil), id, func(o astral.Object) { progress = append(progress, o) })
	if err != nil {
		t.Fatalf("RequestOutcome: %v", err)
	}
	if got == nil || !got.Host.IsEqual(want.Host) {
		t.Fatalf("got %+v; want the result", got)
	}

	path, params := query.Parse(router.queryString)
	if path != apphost.MethodRequestOutcome {
		t.Fatalf("path: want %v, got %q", apphost.MethodRequestOutcome, path)
	}
	if params["id"] != id.String() || len(params) != 1 {
		t.Fatalf("want the id argument alone, got %v", params)
	}
	requireSent(t, router, (&astral.Ack{}).ObjectType())
	if len(progress) != 1 {
		t.Fatalf("progress saw %d objects; want 1", len(progress))
	}
}

// Expiry is acked and returned; a refusal is returned and not acked.
func TestRequestOutcome_Ends(t *testing.T) {
	client, router := recordingClient(t, apphost.ErrRequestExpired)
	if got, err := client.RequestOutcome(astral.NewContext(nil), entryID(t), nil); got != nil || !errors.Is(err, apphost.ErrRequestExpired) {
		t.Fatalf("got %v, %v; want nil, %v", got, err, apphost.ErrRequestExpired)
	}
	requireSent(t, router, (&astral.Ack{}).ObjectType())

	client, router = recordingClient(t, auth.ErrNotPermitted)
	if got, err := client.RequestOutcome(astral.NewContext(nil), entryID(t), nil); got != nil || !errors.Is(err, auth.ErrNotPermitted) {
		t.Fatalf("got %v, %v; want nil, %v", got, err, auth.ErrNotPermitted)
	}
	requireSent(t, router)
}

// A nil id is refused before the query is routed.
func TestRequestOutcome_RefusesANilID(t *testing.T) {
	client, router := recordingClient(t, sampleResult())
	if got, err := client.RequestOutcome(astral.NewContext(nil), nil, nil); got != nil || !errors.Is(err, apphost.ErrProtocolError) {
		t.Fatalf("got %v, %v; want nil, %v", got, err, apphost.ErrProtocolError)
	}
	if router.queryString != "" {
		t.Fatalf("routed %q; want no query", router.queryString)
	}
}
