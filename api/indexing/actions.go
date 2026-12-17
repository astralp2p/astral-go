package indexing

import (
	"io"

	"github.com/astralp2p/astral-go/api/auth"
	"github.com/astralp2p/astral-go/astral"
)

// RegisterIndexerAction allows the identity to register an indexer and subscribe to it.
type RegisterIndexerAction struct {
	auth.Check
}

func (RegisterIndexerAction) ObjectType() string { return "mod.indexing.register_indexer_action" }

func (a RegisterIndexerAction) WriteTo(w io.Writer) (n int64, err error) {
	return astral.Objectify(&a).WriteTo(w)
}

func (a *RegisterIndexerAction) ReadFrom(r io.Reader) (n int64, err error) {
	return astral.Objectify(a).ReadFrom(r)
}

func (RegisterIndexerAction) ApplyConstraints(cs *astral.Bundle) bool { return auth.NoConstraints(cs) }

// ManageIndexingAction allows the identity to enable indexing of a repository and unregister another identity's indexer.
type ManageIndexingAction struct {
	auth.Check
	Repo astral.String8
}

func (ManageIndexingAction) ObjectType() string { return "mod.indexing.manage_indexing_action" }

func (a ManageIndexingAction) WriteTo(w io.Writer) (n int64, err error) {
	return astral.Objectify(&a).WriteTo(w)
}

func (a *ManageIndexingAction) ReadFrom(r io.Reader) (n int64, err error) {
	return astral.Objectify(a).ReadFrom(r)
}

func (ManageIndexingAction) ApplyConstraints(cs *astral.Bundle) bool { return auth.NoConstraints(cs) }

func init() {
	astral.MustAdd(&RegisterIndexerAction{})
	astral.MustAdd(&ManageIndexingAction{})
}
