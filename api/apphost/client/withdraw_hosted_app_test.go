package apphost

import (
	"errors"
	"io"
	"testing"

	"github.com/astralp2p/astral-go/api/apphost"
	"github.com/astralp2p/astral-go/api/auth"
	"github.com/astralp2p/astral-go/astral"
	"github.com/astralp2p/astral-go/lib/astrald"
	"github.com/astralp2p/astral-go/lib/query"
)

// The query names the identity in its one argument and sends nothing on the
// channel; an ack is a withdrawal.
func TestWithdrawHostedApp_SendsTheIdentityAndReadsTheAck(t *testing.T) {
	client, router := recordingClient(t, &astral.Ack{})
	if err := client.WithdrawHostedApp(astral.NewContext(nil), "notes"); err != nil {
		t.Fatalf("WithdrawHostedApp: %v", err)
	}

	path, params := query.Parse(router.queryString)
	if path != apphost.MethodWithdrawHostedApp {
		t.Fatalf("path: want %v, got %q", apphost.MethodWithdrawHostedApp, path)
	}
	if params["identity"] != "notes" || len(params) != 1 {
		t.Fatalf("want the identity argument alone, got %v", params)
	}
	if sent := decodeAll(t, router.sent.Bytes()); len(sent) != 0 {
		t.Fatalf("sent %d objects; want none", len(sent))
	}
}

// A refusal and a missing contract return as the error, and an answer that
// ends without an ack withdrew nothing.
func TestWithdrawHostedApp_NoAckIsAnError(t *testing.T) {
	notFound := astral.NewError("hosted_app contract not found")
	for name, tc := range map[string]struct {
		answer []astral.Object
		check  func(error) bool
	}{
		"refused":   {[]astral.Object{auth.ErrNotPermitted}, func(err error) bool { return errors.Is(err, auth.ErrNotPermitted) }},
		"not found": {[]astral.Object{notFound}, func(err error) bool { return err != nil && err.Error() == notFound.Error() }},
		"no answer": {nil, func(err error) bool { return errors.Is(err, io.ErrUnexpectedEOF) }},
	} {
		t.Run(name, func(t *testing.T) {
			client, _ := recordingClient(t, tc.answer...)
			if err := client.WithdrawHostedApp(astral.NewContext(nil), "notes"); !tc.check(err) {
				t.Fatalf("err = %v", err)
			}
		})
	}
}

// A caller tells the end of its own ctx from a node that answered wrong.
func TestWithdrawHostedApp_EndsWithCtx(t *testing.T) {
	for name, router := range stalledRouters(t, apphost.MethodWithdrawHostedApp) {
		t.Run(name, func(t *testing.T) {
			client := New(nil, astrald.New(router))
			endsWithCtx(t, func(ctx *astral.Context) error {
				return client.WithdrawHostedApp(ctx, "notes")
			})
		})
	}
}
