package user

import (
	"encoding/json"
	"io"

	"github.com/astralp2p/astral-go/astral"
)

// The SwarmState enums below are string8 aliases: the wire carries the word
// itself, so JSON and a signer's display show it as written here. The zero
// value "" is never valid; IsValid reports whether a value is one of the
// declared constants.

// Tier is a swarm member's tier, fixed at join (D8). A membership contract
// carries it as one permit (see NewMembership). Only the user adds nodes, at
// every tier.
type Tier astral.String8

const (
	TierMember           Tier = "member"            // connectivity and SwarmState sync; adds nobody
	TierTrusted          Tier = "trusted"           // sees files; adds nobody
	TierPrivilegedMember Tier = "privileged_member" // acts for the user except adding and expelling nodes
)

// Tiers lists every valid Tier, lowest first.
var Tiers = []Tier{TierMember, TierTrusted, TierPrivilegedMember}

func (t Tier) IsValid() bool {
	return t == TierMember || t == TierTrusted || t == TierPrivilegedMember
}

func (t Tier) String() string { return string(t) }

// RequestStatus is a request's status, derived from SwarmState and never
// stored. It is information only, shown beside the request's Approvals and
// Declines, which do not change it. Precedence: fulfilled, expired, open.
//
// why fulfilled first: a result counts on its own, so a contract both parties
// signed before the timeout shows even when it arrives after it.
type RequestStatus astral.String8

const (
	RequestOpen      RequestStatus = "open"      // no result yet and the timeout has not passed
	RequestFulfilled RequestStatus = "fulfilled" // a result names the request: a contract with both signatures, or an Expulsion
	RequestExpired   RequestStatus = "expired"   // the timeout has passed with no result
)

func (s RequestStatus) IsValid() bool {
	return s == RequestOpen || s == RequestFulfilled || s == RequestExpired
}

func (s RequestStatus) String() string { return string(s) }

// EntryVerdict is what the merge check decides about an entry offered to
// SwarmState.
type EntryVerdict astral.String8

const (
	EntryAccept EntryVerdict = "accept" // store it and pass it on
	EntryDrop   EntryVerdict = "drop"   // never store it and never pass it on
	EntryWait   EntryVerdict = "wait"   // hold it; check it again after the next merge
)

func (v EntryVerdict) IsValid() bool {
	return v == EntryAccept || v == EntryDrop || v == EntryWait
}

func (v EntryVerdict) String() string { return string(v) }

// --- codecs: each enum encodes as its string8 word ---

func (*Tier) ObjectType() string                    { return "mod.user.tier" }
func (*Tier) UnderlyingPrimitive() string           { return "string8" }
func (t Tier) WriteTo(w io.Writer) (int64, error)   { return astral.String8(t).WriteTo(w) }
func (t *Tier) ReadFrom(r io.Reader) (int64, error) { return (*astral.String8)(t).ReadFrom(r) }
func (t Tier) MarshalJSON() ([]byte, error)         { return json.Marshal(string(t)) }
func (t *Tier) UnmarshalJSON(b []byte) error        { return json.Unmarshal(b, (*string)(t)) }

func (*RequestStatus) ObjectType() string                  { return "mod.user.request_status" }
func (*RequestStatus) UnderlyingPrimitive() string         { return "string8" }
func (s RequestStatus) WriteTo(w io.Writer) (int64, error) { return astral.String8(s).WriteTo(w) }
func (s *RequestStatus) ReadFrom(r io.Reader) (int64, error) {
	return (*astral.String8)(s).ReadFrom(r)
}
func (s RequestStatus) MarshalJSON() ([]byte, error)  { return json.Marshal(string(s)) }
func (s *RequestStatus) UnmarshalJSON(b []byte) error { return json.Unmarshal(b, (*string)(s)) }

func (*EntryVerdict) ObjectType() string                  { return "mod.user.entry_verdict" }
func (*EntryVerdict) UnderlyingPrimitive() string         { return "string8" }
func (v EntryVerdict) WriteTo(w io.Writer) (int64, error) { return astral.String8(v).WriteTo(w) }
func (v *EntryVerdict) ReadFrom(r io.Reader) (int64, error) {
	return (*astral.String8)(v).ReadFrom(r)
}
func (v EntryVerdict) MarshalJSON() ([]byte, error)  { return json.Marshal(string(v)) }
func (v *EntryVerdict) UnmarshalJSON(b []byte) error { return json.Unmarshal(b, (*string)(v)) }

func init() {
	var (
		tier    Tier
		status  RequestStatus
		verdict EntryVerdict
	)
	astral.MustAdd(&tier, &status, &verdict)
}
