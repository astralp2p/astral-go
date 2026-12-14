package apphost

import (
	"errors"

	"github.com/astralp2p/astral-go/api/apphost"
	"github.com/astralp2p/astral-go/astral"
	"github.com/astralp2p/astral-go/astral/channel"
	"github.com/astralp2p/astral-go/lib/query"
)

// RequestApproval files an app request (apphost.CustomRequest) with the
// target node, the host of the calling app, and waits for its outcome while
// the caller stays connected. approver says who may answer it. displayText,
// when not empty, is the one line the approver reads; payload is opaque to
// everyone but the app. timeout, when not 0, is how long the request stays
// answerable, at most user.RequestTimeout; 0 leaves the host's default. The
// host checks every bound and refuses a request outside one.
//
// The query carries the approver, display_text and timeout arguments, the
// last two only when set; the payload travels on the channel as one blob,
// ended by eos. progress, when not nil, runs for each object the host sends
// before the outcome, in order, such as the request's entry ID and each answer
// as it arrives. An object of a type this process has no blueprint for arrives
// as an *astral.UnparsedObject.
//
// It returns the SignedCustomRequestResult that closes the request, approved
// or declined, after it acks it. When the request expires, the host ends with
// apphost.ErrRequestExpired; RequestApproval acks that end too and returns it
// as the error. The host counts an outcome delivered only on the app's ack,
// and calls the app back with apphost.request_answered (HandleRequestAnswered)
// when it has none, such as after an ack that failed to send. A refusal
// returns as the error, even when the host sends it before it reads the
// payload; an answer that ends without an outcome returns
// io.ErrUnexpectedEOF. A caller that drops the wait re-attaches with
// RequestOutcome.
func (client *Client) RequestApproval(ctx *astral.Context, approver apphost.ApproverLevel, displayText string, timeout astral.Duration, payload []byte, progress func(astral.Object)) (*apphost.SignedCustomRequestResult, error) {
	args := query.Args{"approver": string(approver)}
	if displayText != "" {
		args["display_text"] = displayText
	}
	if timeout != 0 {
		args["timeout"] = timeout
	}

	ch, err := client.queryCh(ctx, apphost.MethodRequestApproval, args, channel.AllowUnparsed(true))
	if err != nil {
		return nil, err
	}

	// why: the host may refuse before it reads the payload, as it may a
	// contract request's permits (see RequestContract).
	sent := make(chan struct{})
	go sendPayload(ch, payload, sent)
	defer func() {
		// note: closing the channel fails a send in progress, so the sender
		// ends.
		_ = ch.Close()
		<-sent
	}()

	return awaitOutcome(ctx, ch, progress, sent)
}

// RequestApproval calls the operation on the default client.
func RequestApproval(ctx *astral.Context, approver apphost.ApproverLevel, displayText string, timeout astral.Duration, payload []byte, progress func(astral.Object)) (*apphost.SignedCustomRequestResult, error) {
	return Default().RequestApproval(ctx, approver, displayText, timeout, payload, progress)
}

// sendPayload sends payload as one blob, then the eos that ends the input, and
// closes done. It stops at a failed send: the channel is closed.
func sendPayload(ch *channel.Channel, payload []byte, done chan<- struct{}) {
	defer close(done)
	blob := astral.Blob(payload)
	if ch.Send(&blob) != nil {
		return
	}
	_ = ch.Send(&astral.EOS{})
}

// awaitOutcome reads what the host streams on an app request: progress, then
// the result or an end. It acks the result and the apphost.ErrRequestExpired
// end once sent is closed, so the ack never races the caller's input.
func awaitOutcome(ctx *astral.Context, ch *channel.Channel, progress func(astral.Object), sent <-chan struct{}) (result *apphost.SignedCustomRequestResult, err error) {
	var expired bool
	err = ch.Switch(
		channel.Expect(&result),
		func(end error) error {
			expired = errors.Is(end, apphost.ErrRequestExpired)
			return end
		},
		func(obj astral.Object) {
			if progress != nil {
				progress(obj)
			}
		},
		channel.FailOnEOF(),
		channel.WithContext(ctx),
	)

	// why: WithContext ends the read by closing the channel, which reads as an
	// answer cut short, not as the end of ctx.
	if result == nil && ctx.Err() != nil {
		return nil, ctx.Err()
	}
	if result == nil && !expired {
		return nil, err
	}

	// why: the host records the outcome as delivered only on this ack;
	// without one it delivers the outcome again by callback.
	select {
	case <-sent:
		_ = ch.Send(&astral.Ack{})
	case <-ctx.Done():
	}
	return result, err
}
