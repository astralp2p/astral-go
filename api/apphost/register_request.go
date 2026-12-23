package apphost

import (
	"io"

	"github.com/astralp2p/astral-go/astral"
)

// RegisterRequest is the registration an app sends to apphost.register. The
// host files it as a RegisterIdentityRequest, which adds the caller's web
// origin and the hash of the call's nonce argument.
//
// Name is the name the app gives itself; the node does not verify it. The
// request asks for no permits: registration gives the app the hosted_app
// contract from its host alone, and the app asks for other permits with
// apphost.request_contract (decided 2026-12-08).
//
// Vfs asks the node to create a VFS for the app. Evaluator asks the node to
// name the app the evaluator of that VFS, at the endpoint
// astral://<app identity>:vfs.authorize. A nil field means true, so a request
// that omits both gets a VFS that the app evaluates. Evaluator has no effect
// when Vfs is false.
//
// Attachments is an astral.Bundle of objects the app presents itself with, such
// as its icon, in its canonical encoding, and empty for none. The node stores
// the bytes as one object and does not interpret them.
//
// why bytes and not a Bundle: a Bundle that holds a type the node does not know
// fails to decode, and the registration with it.
type RegisterRequest struct {
	Name        astral.String8
	Vfs         *astral.Bool
	Evaluator   *astral.Bool
	Attachments astral.Bytes16
}

// RequestsVFS reports whether the request asks for a VFS. A nil Vfs asks.
func (r *RegisterRequest) RequestsVFS() bool { return r.Vfs == nil || bool(*r.Vfs) }

// RequestsEvaluator reports whether the request asks for the app to be the
// evaluator of its VFS. A nil Evaluator asks. A request without a VFS asks
// for no evaluator.
func (r *RegisterRequest) RequestsEvaluator() bool {
	return r.RequestsVFS() && (r.Evaluator == nil || bool(*r.Evaluator))
}

func (RegisterRequest) ObjectType() string { return "mod.apphost.register_request" }

func (r RegisterRequest) WriteTo(w io.Writer) (n int64, err error) {
	return astral.Objectify(&r).WriteTo(w)
}

func (r *RegisterRequest) ReadFrom(rd io.Reader) (n int64, err error) {
	return astral.Objectify(r).ReadFrom(rd)
}

func (r RegisterRequest) MarshalJSON() ([]byte, error) {
	return astral.Objectify(&r).MarshalJSON()
}

func (r *RegisterRequest) UnmarshalJSON(b []byte) error {
	return astral.Objectify(r).UnmarshalJSON(b)
}

func init() {
	astral.MustAdd(&RegisterRequest{})
}
