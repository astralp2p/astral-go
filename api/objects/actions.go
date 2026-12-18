package objects

import (
	"io"

	"github.com/astralp2p/astral-go/api/auth"
	"github.com/astralp2p/astral-go/astral"
)

// ReadObjectAction allows the identity to read, load and probe an object.
type ReadObjectAction struct {
	auth.Check
	ObjectID *astral.ObjectID
	Repo     astral.String8
}

func (ReadObjectAction) ObjectType() string { return "mod.objects.read_object_action" }

func (ReadObjectAction) Grantable() {}

func (a ReadObjectAction) WriteTo(w io.Writer) (n int64, err error) {
	return astral.Objectify(&a).WriteTo(w)
}

func (a *ReadObjectAction) ReadFrom(r io.Reader) (n int64, err error) {
	return astral.Objectify(a).ReadFrom(r)
}

func (ReadObjectAction) ApplyConstraints(cs *astral.Bundle) bool { return auth.NoConstraints(cs) }

// SearchObjectAction allows the identity to learn where objects are: contains, find, describe, search, scan.
type SearchObjectAction struct {
	auth.Check
	ObjectID *astral.ObjectID
	Repo     astral.String8
}

func (SearchObjectAction) ObjectType() string { return "mod.objects.search_object_action" }

func (SearchObjectAction) Grantable() {}

func (a SearchObjectAction) WriteTo(w io.Writer) (n int64, err error) {
	return astral.Objectify(&a).WriteTo(w)
}

func (a *SearchObjectAction) ReadFrom(r io.Reader) (n int64, err error) {
	return astral.Objectify(a).ReadFrom(r)
}

func (SearchObjectAction) ApplyConstraints(cs *astral.Bundle) bool { return auth.NoConstraints(cs) }

// ListRepositoriesAction allows the identity to list repositories.
type ListRepositoriesAction struct {
	auth.Check
}

func (ListRepositoriesAction) ObjectType() string { return "mod.objects.list_repositories_action" }

func (a ListRepositoriesAction) WriteTo(w io.Writer) (n int64, err error) {
	return astral.Objectify(&a).WriteTo(w)
}

func (a *ListRepositoriesAction) ReadFrom(r io.Reader) (n int64, err error) {
	return astral.Objectify(a).ReadFrom(r)
}

func (ListRepositoriesAction) ApplyConstraints(cs *astral.Bundle) bool { return auth.NoConstraints(cs) }

// StoreObjectAction allows the identity to create and store objects.
type StoreObjectAction struct {
	auth.Check
	Repo astral.String8
}

func (StoreObjectAction) ObjectType() string { return "mod.objects.store_object_action" }

func (a StoreObjectAction) WriteTo(w io.Writer) (n int64, err error) {
	return astral.Objectify(&a).WriteTo(w)
}

func (a *StoreObjectAction) ReadFrom(r io.Reader) (n int64, err error) {
	return astral.Objectify(a).ReadFrom(r)
}

func (StoreObjectAction) ApplyConstraints(cs *astral.Bundle) bool { return auth.NoConstraints(cs) }

// DeleteObjectAction allows the identity to delete an object and purge a repository.
type DeleteObjectAction struct {
	auth.Check
	ObjectID *astral.ObjectID
	Repo     astral.String8
}

func (DeleteObjectAction) ObjectType() string { return "mod.objects.delete_object_action" }

func (a DeleteObjectAction) WriteTo(w io.Writer) (n int64, err error) {
	return astral.Objectify(&a).WriteTo(w)
}

func (a *DeleteObjectAction) ReadFrom(r io.Reader) (n int64, err error) {
	return astral.Objectify(a).ReadFrom(r)
}

func (DeleteObjectAction) ApplyConstraints(cs *astral.Bundle) bool { return auth.NoConstraints(cs) }

// ManageRepositoryAction allows the identity to add a memory repository and remove a repository.
type ManageRepositoryAction struct {
	auth.Check
	Repo astral.String8
}

func (ManageRepositoryAction) ObjectType() string { return "mod.objects.manage_repository_action" }

func (a ManageRepositoryAction) WriteTo(w io.Writer) (n int64, err error) {
	return astral.Objectify(&a).WriteTo(w)
}

func (a *ManageRepositoryAction) ReadFrom(r io.Reader) (n int64, err error) {
	return astral.Objectify(a).ReadFrom(r)
}

func (ManageRepositoryAction) ApplyConstraints(cs *astral.Bundle) bool { return auth.NoConstraints(cs) }

// ReadBlueprintAction allows the identity to list and get blueprints.
type ReadBlueprintAction struct {
	auth.Check
	Type astral.String8
}

func (ReadBlueprintAction) ObjectType() string { return "mod.objects.read_blueprint_action" }

func (a ReadBlueprintAction) WriteTo(w io.Writer) (n int64, err error) {
	return astral.Objectify(&a).WriteTo(w)
}

func (a *ReadBlueprintAction) ReadFrom(r io.Reader) (n int64, err error) {
	return astral.Objectify(a).ReadFrom(r)
}

func (ReadBlueprintAction) ApplyConstraints(cs *astral.Bundle) bool { return auth.NoConstraints(cs) }

// RegisterBlueprintAction allows the identity to register a blueprint.
type RegisterBlueprintAction struct {
	auth.Check
}

func (RegisterBlueprintAction) ObjectType() string { return "mod.objects.register_blueprint_action" }

func (a RegisterBlueprintAction) WriteTo(w io.Writer) (n int64, err error) {
	return astral.Objectify(&a).WriteTo(w)
}

func (a *RegisterBlueprintAction) ReadFrom(r io.Reader) (n int64, err error) {
	return astral.Objectify(a).ReadFrom(r)
}

func (RegisterBlueprintAction) ApplyConstraints(cs *astral.Bundle) bool {
	return auth.NoConstraints(cs)
}

// RegisterDescriberAction allows the identity to register a describer.
type RegisterDescriberAction struct {
	auth.Check
}

func (RegisterDescriberAction) ObjectType() string { return "mod.objects.register_describer_action" }

func (a RegisterDescriberAction) WriteTo(w io.Writer) (n int64, err error) {
	return astral.Objectify(&a).WriteTo(w)
}

func (a *RegisterDescriberAction) ReadFrom(r io.Reader) (n int64, err error) {
	return astral.Objectify(a).ReadFrom(r)
}

func (RegisterDescriberAction) ApplyConstraints(cs *astral.Bundle) bool {
	return auth.NoConstraints(cs)
}

// RegisterFinderAction allows the identity to register a finder.
type RegisterFinderAction struct {
	auth.Check
}

func (RegisterFinderAction) ObjectType() string { return "mod.objects.register_finder_action" }

func (a RegisterFinderAction) WriteTo(w io.Writer) (n int64, err error) {
	return astral.Objectify(&a).WriteTo(w)
}

func (a *RegisterFinderAction) ReadFrom(r io.Reader) (n int64, err error) {
	return astral.Objectify(a).ReadFrom(r)
}

func (RegisterFinderAction) ApplyConstraints(cs *astral.Bundle) bool { return auth.NoConstraints(cs) }

// RegisterSearcherAction allows the identity to register a searcher.
type RegisterSearcherAction struct {
	auth.Check
}

func (RegisterSearcherAction) ObjectType() string { return "mod.objects.register_searcher_action" }

func (a RegisterSearcherAction) WriteTo(w io.Writer) (n int64, err error) {
	return astral.Objectify(&a).WriteTo(w)
}

func (a *RegisterSearcherAction) ReadFrom(r io.Reader) (n int64, err error) {
	return astral.Objectify(a).ReadFrom(r)
}

func (RegisterSearcherAction) ApplyConstraints(cs *astral.Bundle) bool { return auth.NoConstraints(cs) }

func init() {
	astral.MustAdd(&ReadObjectAction{})
	astral.MustAdd(&SearchObjectAction{})
	astral.MustAdd(&ListRepositoriesAction{})
	astral.MustAdd(&StoreObjectAction{})
	astral.MustAdd(&DeleteObjectAction{})
	astral.MustAdd(&ManageRepositoryAction{})
	astral.MustAdd(&ReadBlueprintAction{})
	astral.MustAdd(&RegisterBlueprintAction{})
	astral.MustAdd(&RegisterDescriberAction{})
	astral.MustAdd(&RegisterFinderAction{})
	astral.MustAdd(&RegisterSearcherAction{})
}
