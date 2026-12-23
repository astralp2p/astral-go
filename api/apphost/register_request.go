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
// Icon is the bytes of the app's icon, an image file, and empty for none. The
// node stores them as one object and neither reads nor verifies them.
//
// The app creates its VFSes by using them, and names their evaluator with
// vfs.set_evaluator, so the request asks for neither.
type RegisterRequest struct {
	Name astral.String8
	Icon astral.Bytes16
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
