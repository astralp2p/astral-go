package apphost

import (
	"encoding/json"
	"io"

	"github.com/astralp2p/astral-go/astral"
)

// RequestOutcome is how an app request ended, as its host tells the app.
type RequestOutcome astral.String8

const (
	OutcomeApproved RequestOutcome = "approved" // the result's verdict is CustomApproved
	OutcomeDeclined RequestOutcome = "declined" // the result's verdict is CustomDeclined
	OutcomeExpired  RequestOutcome = "expired"  // Timeout passed before the host wrote a result
)

// IsValid reports whether o is one of the declared outcomes.
func (o RequestOutcome) IsValid() bool {
	return o == OutcomeApproved || o == OutcomeDeclined || o == OutcomeExpired
}

func (o RequestOutcome) String() string { return string(o) }

// --- codec: the enum encodes as its string8 word, as user.RequestStatus ---

func (*RequestOutcome) ObjectType() string                  { return "mod.apphost.request_outcome" }
func (*RequestOutcome) UnderlyingPrimitive() string         { return "string8" }
func (o RequestOutcome) WriteTo(w io.Writer) (int64, error) { return astral.String8(o).WriteTo(w) }
func (o *RequestOutcome) ReadFrom(r io.Reader) (int64, error) {
	return (*astral.String8)(o).ReadFrom(r)
}
func (o RequestOutcome) MarshalJSON() ([]byte, error)  { return json.Marshal(string(o)) }
func (o *RequestOutcome) UnmarshalJSON(b []byte) error { return json.Unmarshal(b, (*string)(o)) }

// RequestAnsweredMsg tells an app the outcome of its request RequestID. When
// the app's apphost.request_approval stream is gone, the host sends it, as
// caller the host node, to astral://<app>:apphost.request_answered
// (MethodRequestAnswered), and the app answers *astral.Ack. The host counts
// the outcome delivered only on that ack, so delivery is at least once and the
// app dedups on RequestID.
type RequestAnsweredMsg struct {
	RequestID *astral.ObjectID // entry ID of the SignedCustomRequest
	Outcome   RequestOutcome
	Result    *SignedCustomRequestResult // nil when expired
	Answer    astral.Object              // the answer Result names; nil when expired
}

func (RequestAnsweredMsg) ObjectType() string { return "mod.apphost.request_answered_msg" }

func (m RequestAnsweredMsg) WriteTo(w io.Writer) (int64, error) {
	return astral.Objectify(&m).WriteTo(w)
}
func (m *RequestAnsweredMsg) ReadFrom(src io.Reader) (int64, error) {
	return astral.Objectify(m).ReadFrom(src)
}

// MarshalJSON writes Answer as a nested Type/Object container, the form of an
// interface-typed slot.
func (m RequestAnsweredMsg) MarshalJSON() ([]byte, error) {
	return astral.Objectify(&m).MarshalJSON()
}
func (m *RequestAnsweredMsg) UnmarshalJSON(b []byte) error {
	return astral.Objectify(m).UnmarshalJSON(b)
}

// ErrRequestExpired is the end the host sends on an apphost.request_approval
// or apphost.request_outcome stream when the request expired without a
// result.
var ErrRequestExpired = astral.NewError("request expired")

func init() {
	var outcome RequestOutcome
	astral.MustAdd(&outcome, &RequestAnsweredMsg{})
}
