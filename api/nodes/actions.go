package nodes

import (
	"io"

	"github.com/astralp2p/astral-go/api/auth"
	"github.com/astralp2p/astral-go/astral"
)

// ResolveEndpointsAction allows the identity to resolve this node's endpoints.
type ResolveEndpointsAction struct {
	auth.Check
}

func (ResolveEndpointsAction) ObjectType() string { return "mod.nodes.resolve_endpoints_action" }

func (a ResolveEndpointsAction) WriteTo(w io.Writer) (n int64, err error) {
	return astral.Objectify(&a).WriteTo(w)
}

func (a *ResolveEndpointsAction) ReadFrom(r io.Reader) (n int64, err error) {
	return astral.Objectify(a).ReadFrom(r)
}

func (ResolveEndpointsAction) ApplyConstraints(cs *astral.Bundle) bool { return auth.NoConstraints(cs) }

// ManageEndpointsAction allows the identity to add an endpoint of a node.
type ManageEndpointsAction struct {
	auth.Check
}

func (ManageEndpointsAction) ObjectType() string { return "mod.nodes.manage_endpoints_action" }

func (a ManageEndpointsAction) WriteTo(w io.Writer) (n int64, err error) {
	return astral.Objectify(&a).WriteTo(w)
}

func (a *ManageEndpointsAction) ReadFrom(r io.Reader) (n int64, err error) {
	return astral.Objectify(a).ReadFrom(r)
}

func (ManageEndpointsAction) ApplyConstraints(cs *astral.Bundle) bool { return auth.NoConstraints(cs) }

// SeeLinksAction allows the identity to list links.
type SeeLinksAction struct {
	auth.Check
}

func (SeeLinksAction) ObjectType() string { return "mod.nodes.see_links_action" }

func (a SeeLinksAction) WriteTo(w io.Writer) (n int64, err error) {
	return astral.Objectify(&a).WriteTo(w)
}

func (a *SeeLinksAction) ReadFrom(r io.Reader) (n int64, err error) {
	return astral.Objectify(a).ReadFrom(r)
}

func (SeeLinksAction) ApplyConstraints(cs *astral.Bundle) bool { return auth.NoConstraints(cs) }

// ManageLinksAction allows the identity to open and close links.
type ManageLinksAction struct {
	auth.Check
}

func (ManageLinksAction) ObjectType() string { return "mod.nodes.manage_links_action" }

func (a ManageLinksAction) WriteTo(w io.Writer) (n int64, err error) {
	return astral.Objectify(&a).WriteTo(w)
}

func (a *ManageLinksAction) ReadFrom(r io.Reader) (n int64, err error) {
	return astral.Objectify(a).ReadFrom(r)
}

func (ManageLinksAction) ApplyConstraints(cs *astral.Bundle) bool { return auth.NoConstraints(cs) }

// SeeSessionsAction allows the identity to list sessions.
type SeeSessionsAction struct {
	auth.Check
}

func (SeeSessionsAction) ObjectType() string { return "mod.nodes.see_sessions_action" }

func (a SeeSessionsAction) WriteTo(w io.Writer) (n int64, err error) {
	return astral.Objectify(&a).WriteTo(w)
}

func (a *SeeSessionsAction) ReadFrom(r io.Reader) (n int64, err error) {
	return astral.Objectify(a).ReadFrom(r)
}

func (SeeSessionsAction) ApplyConstraints(cs *astral.Bundle) bool { return auth.NoConstraints(cs) }

// ManageSessionsAction allows the identity to start a session migration.
type ManageSessionsAction struct {
	auth.Check
}

func (ManageSessionsAction) ObjectType() string { return "mod.nodes.manage_sessions_action" }

func (a ManageSessionsAction) WriteTo(w io.Writer) (n int64, err error) {
	return astral.Objectify(&a).WriteTo(w)
}

func (a *ManageSessionsAction) ReadFrom(r io.Reader) (n int64, err error) {
	return astral.Objectify(a).ReadFrom(r)
}

func (ManageSessionsAction) ApplyConstraints(cs *astral.Bundle) bool { return auth.NoConstraints(cs) }

// MigrateSessionAction allows the identity to answer a session migration its peer started.
type MigrateSessionAction struct {
	auth.Check
}

func (MigrateSessionAction) ObjectType() string { return "mod.nodes.migrate_session_action" }

func (a MigrateSessionAction) WriteTo(w io.Writer) (n int64, err error) {
	return astral.Objectify(&a).WriteTo(w)
}

func (a *MigrateSessionAction) ReadFrom(r io.Reader) (n int64, err error) {
	return astral.Objectify(a).ReadFrom(r)
}

func (MigrateSessionAction) ApplyConstraints(cs *astral.Bundle) bool { return auth.NoConstraints(cs) }

func init() {
	astral.MustAdd(&ResolveEndpointsAction{})
	astral.MustAdd(&ManageEndpointsAction{})
	astral.MustAdd(&SeeLinksAction{})
	astral.MustAdd(&ManageLinksAction{})
	astral.MustAdd(&SeeSessionsAction{})
	astral.MustAdd(&ManageSessionsAction{})
	astral.MustAdd(&MigrateSessionAction{})
}
