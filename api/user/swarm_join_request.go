package user

import (
	"fmt"
	"io"

	"github.com/astralp2p/astral-go/api/crypto"
	"github.com/astralp2p/astral-go/astral"
)

// JoinRequest asks the user to admit Joiner to the swarm at Tier. Carrier, the
// member the joiner reached, files it and signs it as its only signer; the
// joiner consents by signing its membership as subject. The membership that
// answers it names the entry ID of the SignedJoinRequest as RequestID and
// expires at JoinMembershipExpiry.
//
// why: the carrier files the request before the joiner has signed anything,
// and the joiner's signature on its membership is its consent, so a joiner's
// signature here would add nothing.
// note: the layout is astral-go main's, so the bytes encode as there; main's
// JoinRequest is signed by the joiner and has another SignableText.
type JoinRequest struct {
	Joiner  *astral.Identity
	Carrier *astral.Identity // any member
	Tier    Tier
	FiledAt astral.Time
	Timeout astral.Time // answerable until then, at most an hour after FiledAt
}

var _ crypto.SignableTextObject = &JoinRequest{}

func (JoinRequest) ObjectType() string { return "mod.user.join_request" }

func (r JoinRequest) WriteTo(w io.Writer) (int64, error) { return astral.Objectify(&r).WriteTo(w) }
func (r *JoinRequest) ReadFrom(src io.Reader) (int64, error) {
	return astral.Objectify(r).ReadFrom(src)
}

func (r JoinRequest) MarshalJSON() ([]byte, error)  { return astral.Objectify(&r).MarshalJSON() }
func (r *JoinRequest) UnmarshalJSON(b []byte) error { return astral.Objectify(r).UnmarshalJSON(b) }

func (r *JoinRequest) SignableHash() []byte {
	id, err := astral.ResolveObjectID(r)
	if err != nil {
		return nil
	}
	return id.Hash[:]
}

// SignableText: <carrier> carries <joiner> to join as <tier> until <timeout>,
// at most 196 bytes. A Tier outside Tiers shows as "invalid", so a long
// String8 cannot push the text past what a Coldcard signs.
func (r *JoinRequest) SignableText() string {
	tier := "invalid"
	if r.Tier.IsValid() {
		tier = string(r.Tier)
	}
	return fmt.Sprintf("%s carries %s to join as %s until %s",
		r.Carrier.String(), r.Joiner.String(), tier, r.Timeout.Time().Format("2006-01-02 15:04:05"))
}

// Signer returns the identity whose signature the request carries: the carrier.
func (r *JoinRequest) Signer() *astral.Identity { return r.Carrier }

// SignedJoinRequest is the SwarmState form of a JoinRequest.
type SignedJoinRequest struct {
	*JoinRequest
	CarrierSig *crypto.Signature
}

func (SignedJoinRequest) ObjectType() string { return "mod.user.signed_join_request" }

func (r SignedJoinRequest) WriteTo(w io.Writer) (int64, error) {
	return astral.Objectify(&r).WriteTo(w)
}
func (r *SignedJoinRequest) ReadFrom(src io.Reader) (int64, error) {
	return astral.Objectify(r).ReadFrom(src)
}

func (r SignedJoinRequest) MarshalJSON() ([]byte, error) { return astral.Objectify(&r).MarshalJSON() }
func (r *SignedJoinRequest) UnmarshalJSON(b []byte) error {
	return astral.Objectify(r).UnmarshalJSON(b)
}

func (r *SignedJoinRequest) Signature() *crypto.Signature { return r.CarrierSig }

// IsNil guards against both a nil receiver and an embedded nil body.
func (r *SignedJoinRequest) IsNil() bool { return r == nil || r.JoinRequest == nil }

func init() {
	astral.MustAdd(&JoinRequest{}, &SignedJoinRequest{})
}
