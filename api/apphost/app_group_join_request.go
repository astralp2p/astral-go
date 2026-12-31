package apphost

import (
	"fmt"
	"io"

	"github.com/astralp2p/astral-go/api/crypto"
	"github.com/astralp2p/astral-go/api/user"
	"github.com/astralp2p/astral-go/astral"
)

// AppGroupJoinRequest asks the swarm to let FiledBy, an app, into the group GroupID. The app's host files it and signs
// it with the app's key. The user, or a swarm manager, answers it. Its result is the contract that gives the app
// AppGroupMemberRole for the group.
type AppGroupJoinRequest struct {
	FiledBy *astral.Identity // the app that joins; signer
	FiledAt astral.Time
	Timeout astral.Time      // at most FiledAt + user.RequestTimeout
	GroupID *astral.ObjectID // the entry ID of the group's SignedAppGroup
}

var _ crypto.SignableTextObject = &AppGroupJoinRequest{}

// NewAppGroupJoinRequest returns a request filed now, with the default Timeout.
func NewAppGroupJoinRequest(app *astral.Identity, groupID *astral.ObjectID) *AppGroupJoinRequest {
	now := astral.Now()
	return &AppGroupJoinRequest{FiledBy: app, FiledAt: now, Timeout: user.RequestDeadline(now), GroupID: groupID}
}

func (AppGroupJoinRequest) ObjectType() string { return "mod.apphost.app_group_join_request" }

func (r AppGroupJoinRequest) WriteTo(w io.Writer) (int64, error) {
	return astral.Objectify(&r).WriteTo(w)
}
func (r *AppGroupJoinRequest) ReadFrom(src io.Reader) (int64, error) {
	return astral.Objectify(r).ReadFrom(src)
}

func (r AppGroupJoinRequest) MarshalJSON() ([]byte, error) { return astral.Objectify(&r).MarshalJSON() }
func (r *AppGroupJoinRequest) UnmarshalJSON(b []byte) error {
	return astral.Objectify(r).UnmarshalJSON(b)
}

func (r *AppGroupJoinRequest) SignableHash() []byte { return signableHash(r) }

// SignableText: <filed by> asks to join app group <group id>
func (r *AppGroupJoinRequest) SignableText() string {
	group := "none"
	if r.GroupID != nil {
		group = r.GroupID.String()
	}
	return fmt.Sprintf("%s asks to join app group %s", r.FiledBy.String(), group)
}

// ValidBody reports whether the request's own fields are well formed. It checks no signature, no contract and no group.
func (r *AppGroupJoinRequest) ValidBody() bool {
	return !r.FiledBy.IsZero() && r.GroupID != nil && !r.GroupID.IsZero() && user.ValidRequestTimeout(r.FiledAt, r.Timeout)
}

// SignedAppGroupJoinRequest is the SwarmState form of an AppGroupJoinRequest.
type SignedAppGroupJoinRequest struct {
	*AppGroupJoinRequest
	FiledBySig *crypto.Signature
}

func (SignedAppGroupJoinRequest) ObjectType() string {
	return "mod.apphost.signed_app_group_join_request"
}

func (r SignedAppGroupJoinRequest) WriteTo(w io.Writer) (int64, error) {
	return astral.Objectify(&r).WriteTo(w)
}
func (r *SignedAppGroupJoinRequest) ReadFrom(src io.Reader) (int64, error) {
	return astral.Objectify(r).ReadFrom(src)
}

func (r SignedAppGroupJoinRequest) MarshalJSON() ([]byte, error) {
	return astral.Objectify(&r).MarshalJSON()
}
func (r *SignedAppGroupJoinRequest) UnmarshalJSON(b []byte) error {
	return astral.Objectify(r).UnmarshalJSON(b)
}

// IsNil guards against both a nil receiver and an embedded nil body.
func (r *SignedAppGroupJoinRequest) IsNil() bool { return r == nil || r.AppGroupJoinRequest == nil }

func init() { astral.MustAdd(&AppGroupJoinRequest{}, &SignedAppGroupJoinRequest{}) }
