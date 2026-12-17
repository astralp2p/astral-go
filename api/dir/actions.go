package dir

import (
	"io"

	"github.com/astralp2p/astral-go/api/auth"
	"github.com/astralp2p/astral-go/astral"
)

// ListAliasesAction allows the identity to read the whole alias map.
type ListAliasesAction struct {
	auth.Check
}

func (ListAliasesAction) ObjectType() string { return "mod.dir.list_aliases_action" }

func (a ListAliasesAction) WriteTo(w io.Writer) (n int64, err error) {
	return astral.Objectify(&a).WriteTo(w)
}

func (a *ListAliasesAction) ReadFrom(r io.Reader) (n int64, err error) {
	return astral.Objectify(a).ReadFrom(r)
}

func (ListAliasesAction) ApplyConstraints(cs *astral.Bundle) bool { return auth.NoConstraints(cs) }

// ApplyFiltersAction allows the identity to list identity filters and apply them.
type ApplyFiltersAction struct {
	auth.Check
}

func (ApplyFiltersAction) ObjectType() string { return "mod.dir.apply_filters_action" }

func (a ApplyFiltersAction) WriteTo(w io.Writer) (n int64, err error) {
	return astral.Objectify(&a).WriteTo(w)
}

func (a *ApplyFiltersAction) ReadFrom(r io.Reader) (n int64, err error) {
	return astral.Objectify(a).ReadFrom(r)
}

func (ApplyFiltersAction) ApplyConstraints(cs *astral.Bundle) bool { return auth.NoConstraints(cs) }

// SetAliasAction allows the identity to set an alias.
type SetAliasAction struct {
	auth.Check
}

func (SetAliasAction) ObjectType() string { return "mod.dir.set_alias_action" }

func (a SetAliasAction) WriteTo(w io.Writer) (n int64, err error) {
	return astral.Objectify(&a).WriteTo(w)
}

func (a *SetAliasAction) ReadFrom(r io.Reader) (n int64, err error) {
	return astral.Objectify(a).ReadFrom(r)
}

func (SetAliasAction) ApplyConstraints(cs *astral.Bundle) bool { return auth.NoConstraints(cs) }

func init() {
	astral.MustAdd(&ListAliasesAction{})
	astral.MustAdd(&ApplyFiltersAction{})
	astral.MustAdd(&SetAliasAction{})
}
