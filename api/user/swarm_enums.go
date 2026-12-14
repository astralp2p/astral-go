package user

import (
	"encoding/json"
	"io"

	"github.com/astralp2p/astral-go/astral"
)

// The SwarmState enum below is a string8 alias: the wire carries the word
// itself, so JSON and a signer's display show it as written here. The zero
// value "" is never valid; IsValid reports whether a value is one of the
// declared constants.

// RequestStatus is a request's status, derived from SwarmState and never
// stored. It is information only, shown beside the request's Approvals and
// Declines, which do not change it. Precedence: fulfilled, expired, open.
//
// why fulfilled first: a result counts on its own, so a contract both parties
// signed before the timeout shows even when it arrives after it.
type RequestStatus astral.String8

const (
	RequestOpen      RequestStatus = "open"      // no result yet and the timeout has not passed
	RequestFulfilled RequestStatus = "fulfilled" // a result names the request: a contract both parties signed, an Expulsion, or a result entry of the request's kind
	RequestExpired   RequestStatus = "expired"   // the timeout has passed with no result
)

func (s RequestStatus) IsValid() bool {
	return s == RequestOpen || s == RequestFulfilled || s == RequestExpired
}

func (s RequestStatus) String() string { return string(s) }

// --- codec: the enum encodes as its string8 word ---

func (*RequestStatus) ObjectType() string                  { return "mod.user.request_status" }
func (*RequestStatus) UnderlyingPrimitive() string         { return "string8" }
func (s RequestStatus) WriteTo(w io.Writer) (int64, error) { return astral.String8(s).WriteTo(w) }
func (s *RequestStatus) ReadFrom(r io.Reader) (int64, error) {
	return (*astral.String8)(s).ReadFrom(r)
}
func (s RequestStatus) MarshalJSON() ([]byte, error)  { return json.Marshal(string(s)) }
func (s *RequestStatus) UnmarshalJSON(b []byte) error { return json.Unmarshal(b, (*string)(s)) }

func init() {
	var status RequestStatus
	astral.MustAdd(&status)
}
