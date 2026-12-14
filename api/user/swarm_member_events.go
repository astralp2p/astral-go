package user

import (
	"io"

	"github.com/astralp2p/astral-go/astral"
)

// SwarmMemberJoined is the events.Event data the user module emits locally when
// NodeID enters the local swarm member set.
type SwarmMemberJoined struct {
	NodeID *astral.Identity
}

var _ astral.Object = &SwarmMemberJoined{}

func (SwarmMemberJoined) ObjectType() string { return "mod.user.swarm_member_joined" }

func (e SwarmMemberJoined) WriteTo(w io.Writer) (int64, error) {
	return astral.Objectify(&e).WriteTo(w)
}

func (e *SwarmMemberJoined) ReadFrom(r io.Reader) (int64, error) {
	return astral.Objectify(e).ReadFrom(r)
}

func (e SwarmMemberJoined) MarshalJSON() ([]byte, error) {
	return astral.Objectify(&e).MarshalJSON()
}

func (e *SwarmMemberJoined) UnmarshalJSON(b []byte) error {
	return astral.Objectify(e).UnmarshalJSON(b)
}

// SwarmMemberLeft is the events.Event data the user module emits locally when
// NodeID leaves the local swarm member set.
type SwarmMemberLeft struct {
	NodeID *astral.Identity
}

var _ astral.Object = &SwarmMemberLeft{}

func (SwarmMemberLeft) ObjectType() string { return "mod.user.swarm_member_left" }

func (e SwarmMemberLeft) WriteTo(w io.Writer) (int64, error) {
	return astral.Objectify(&e).WriteTo(w)
}

func (e *SwarmMemberLeft) ReadFrom(r io.Reader) (int64, error) {
	return astral.Objectify(e).ReadFrom(r)
}

func (e SwarmMemberLeft) MarshalJSON() ([]byte, error) {
	return astral.Objectify(&e).MarshalJSON()
}

func (e *SwarmMemberLeft) UnmarshalJSON(b []byte) error {
	return astral.Objectify(e).UnmarshalJSON(b)
}

// SwarmMemberPowerChanged is the events.Event data the user module emits
// locally when the management contracts in force for NodeID, a member, change:
// one is granted, expires, or is voided at read. It is a signal to re-read the
// powers NodeID holds; a handler does not trust the node it names. Joined and
// Left keep their payloads.
type SwarmMemberPowerChanged struct {
	NodeID *astral.Identity
}

var _ astral.Object = &SwarmMemberPowerChanged{}

func (SwarmMemberPowerChanged) ObjectType() string { return "mod.user.swarm_member_power_changed" }

func (e SwarmMemberPowerChanged) WriteTo(w io.Writer) (int64, error) {
	return astral.Objectify(&e).WriteTo(w)
}

func (e *SwarmMemberPowerChanged) ReadFrom(r io.Reader) (int64, error) {
	return astral.Objectify(e).ReadFrom(r)
}

func (e SwarmMemberPowerChanged) MarshalJSON() ([]byte, error) {
	return astral.Objectify(&e).MarshalJSON()
}

func (e *SwarmMemberPowerChanged) UnmarshalJSON(b []byte) error {
	return astral.Objectify(e).UnmarshalJSON(b)
}

// SwarmNodeBanned is the events.Event data the user module emits locally when
// a stored ban (Expulsion) on NodeID takes effect, whether or not NodeID is in
// the member set: a banned node can be linked without being a member. It is a
// signal to re-read the bans; a handler does not trust the node it names.
type SwarmNodeBanned struct {
	NodeID *astral.Identity
}

var _ astral.Object = &SwarmNodeBanned{}

func (SwarmNodeBanned) ObjectType() string { return "mod.user.swarm_node_banned" }

func (e SwarmNodeBanned) WriteTo(w io.Writer) (int64, error) {
	return astral.Objectify(&e).WriteTo(w)
}

func (e *SwarmNodeBanned) ReadFrom(r io.Reader) (int64, error) {
	return astral.Objectify(e).ReadFrom(r)
}

func (e SwarmNodeBanned) MarshalJSON() ([]byte, error) {
	return astral.Objectify(&e).MarshalJSON()
}

func (e *SwarmNodeBanned) UnmarshalJSON(b []byte) error {
	return astral.Objectify(e).UnmarshalJSON(b)
}

func init() {
	_ = astral.Add(&SwarmMemberJoined{})
	_ = astral.Add(&SwarmMemberLeft{})
	_ = astral.Add(&SwarmMemberPowerChanged{})
	_ = astral.Add(&SwarmNodeBanned{})
}
