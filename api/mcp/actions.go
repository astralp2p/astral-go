package mcp

import (
	"io"

	"github.com/astralp2p/astral-go/api/auth"
	"github.com/astralp2p/astral-go/astral"
)

// SeeAgentAction allows the identity to read one MCP agent.
type SeeAgentAction struct {
	auth.Check
	AgentID *astral.Identity
}

func (SeeAgentAction) ObjectType() string { return "mod.mcp.see_agent_action" }

func (a SeeAgentAction) WriteTo(w io.Writer) (n int64, err error) {
	return astral.Objectify(&a).WriteTo(w)
}

func (a *SeeAgentAction) ReadFrom(r io.Reader) (n int64, err error) {
	return astral.Objectify(a).ReadFrom(r)
}

func (SeeAgentAction) ApplyConstraints(cs *astral.Bundle) bool { return auth.NoConstraints(cs) }

// ManageAgentAction allows the identity to create, list and delete MCP agents.
type ManageAgentAction struct {
	auth.Check
	AgentID *astral.Identity
}

func (ManageAgentAction) ObjectType() string { return "mod.mcp.manage_agent_action" }

func (a ManageAgentAction) WriteTo(w io.Writer) (n int64, err error) {
	return astral.Objectify(&a).WriteTo(w)
}

func (a *ManageAgentAction) ReadFrom(r io.Reader) (n int64, err error) {
	return astral.Objectify(a).ReadFrom(r)
}

func (ManageAgentAction) ApplyConstraints(cs *astral.Bundle) bool { return auth.NoConstraints(cs) }

func init() {
	astral.MustAdd(&SeeAgentAction{})
	astral.MustAdd(&ManageAgentAction{})
}
