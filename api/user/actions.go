package user

import (
	"io"

	"github.com/astralp2p/astral-go/api/auth"
	"github.com/astralp2p/astral-go/astral"
)

// ClaimNodeAction allows the identity to give an unclaimed node its user: bootstrap, local join.
type ClaimNodeAction struct {
	auth.Check
}

func (ClaimNodeAction) ObjectType() string { return "mod.user.claim_node_action" }

func (a ClaimNodeAction) WriteTo(w io.Writer) (n int64, err error) {
	return astral.Objectify(&a).WriteTo(w)
}

func (a *ClaimNodeAction) ReadFrom(r io.Reader) (n int64, err error) {
	return astral.Objectify(a).ReadFrom(r)
}

func (ClaimNodeAction) ApplyConstraints(cs *astral.Bundle) bool { return auth.NoConstraints(cs) }

// AdoptNodeAction allows the identity to sign a swarm membership contract with a node.
type AdoptNodeAction struct {
	auth.Check
	NodeID *astral.Identity
	Powers []astral.String8
}

func (AdoptNodeAction) ObjectType() string { return "mod.user.adopt_node_action" }

func (a AdoptNodeAction) WriteTo(w io.Writer) (n int64, err error) {
	return astral.Objectify(&a).WriteTo(w)
}

func (a *AdoptNodeAction) ReadFrom(r io.Reader) (n int64, err error) {
	return astral.Objectify(a).ReadFrom(r)
}

type adoptNodeJSON struct {
	Nonce   astral.Nonce
	ActorID *astral.Identity
	NodeID  *astral.Identity
	Powers  []astral.String8
}

func (a AdoptNodeAction) MarshalJSON() ([]byte, error) {
	return astral.Objectify(&adoptNodeJSON{a.Nonce, a.ActorID, a.NodeID, a.Powers}).MarshalJSON()
}

func (a *AdoptNodeAction) UnmarshalJSON(b []byte) error {
	var j adoptNodeJSON
	if err := astral.Objectify(&j).UnmarshalJSON(b); err != nil {
		return err
	}
	*a = AdoptNodeAction{auth.Check{Nonce: j.Nonce, ActorID: j.ActorID}, j.NodeID, j.Powers}
	return nil
}

func (AdoptNodeAction) ApplyConstraints(cs *astral.Bundle) bool { return auth.NoConstraints(cs) }

// ExpelNodeAction allows the identity to sign an expulsion from the swarm. Needs the user key.
type ExpelNodeAction struct {
	auth.Check
	SubjectID *astral.Identity
}

func (ExpelNodeAction) ObjectType() string { return "mod.user.expel_node_action" }

func (a ExpelNodeAction) WriteTo(w io.Writer) (n int64, err error) {
	return astral.Objectify(&a).WriteTo(w)
}

func (a *ExpelNodeAction) ReadFrom(r io.Reader) (n int64, err error) {
	return astral.Objectify(a).ReadFrom(r)
}

func (ExpelNodeAction) ApplyConstraints(cs *astral.Bundle) bool { return auth.NoConstraints(cs) }

// IntroduceNodeAction allows the identity to make this node and another member exchange memberships.
type IntroduceNodeAction struct {
	auth.Check
	SubjectID *astral.Identity
}

func (IntroduceNodeAction) ObjectType() string { return "mod.user.introduce_node_action" }

func (a IntroduceNodeAction) WriteTo(w io.Writer) (n int64, err error) {
	return astral.Objectify(&a).WriteTo(w)
}

func (a *IntroduceNodeAction) ReadFrom(r io.Reader) (n int64, err error) {
	return astral.Objectify(a).ReadFrom(r)
}

func (IntroduceNodeAction) ApplyConstraints(cs *astral.Bundle) bool { return auth.NoConstraints(cs) }

// FileExpelRequestAction allows the identity to file a request to expel an identity.
type FileExpelRequestAction struct {
	auth.Check
	SubjectID *astral.Identity
}

func (FileExpelRequestAction) ObjectType() string { return "mod.user.file_expel_request_action" }

func (a FileExpelRequestAction) WriteTo(w io.Writer) (n int64, err error) {
	return astral.Objectify(&a).WriteTo(w)
}

func (a *FileExpelRequestAction) ReadFrom(r io.Reader) (n int64, err error) {
	return astral.Objectify(a).ReadFrom(r)
}

func (FileExpelRequestAction) ApplyConstraints(cs *astral.Bundle) bool { return auth.NoConstraints(cs) }

// ManageMnemonicAction allows the identity to read and forget the user mnemonic.
type ManageMnemonicAction struct {
	auth.Check
}

func (ManageMnemonicAction) ObjectType() string { return "mod.user.manage_mnemonic_action" }

func (a ManageMnemonicAction) WriteTo(w io.Writer) (n int64, err error) {
	return astral.Objectify(&a).WriteTo(w)
}

func (a *ManageMnemonicAction) ReadFrom(r io.Reader) (n int64, err error) {
	return astral.Objectify(a).ReadFrom(r)
}

func (ManageMnemonicAction) ApplyConstraints(cs *astral.Bundle) bool { return auth.NoConstraints(cs) }

func init() {
	astral.MustAdd(&ClaimNodeAction{})
	astral.MustAdd(&AdoptNodeAction{})
	astral.MustAdd(&ExpelNodeAction{})
	astral.MustAdd(&IntroduceNodeAction{})
	astral.MustAdd(&FileExpelRequestAction{})
	astral.MustAdd(&ManageMnemonicAction{})
}
