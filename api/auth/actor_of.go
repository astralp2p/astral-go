package auth

import "github.com/astralp2p/astral-go/astral"

// ActorOf returns what holds the actor of a role or an action: o itself when its type is compiled in, or the Check
// field of an object whose type was registered at runtime. It returns false when o is neither.
//
// An action type registered at runtime is a struct with a field "Check" of type mod.auth.check, which is how
// astral.BlueprintOf describes a Go struct that embeds Check.
func ActorOf(o astral.Object) (Authorizable, bool) {
	switch o := o.(type) {
	case *Check, *RoleCheck:
		// why: each is what a role or an action embeds, and names neither.
		return nil, false
	case Authorizable:
		return o, true
	case *astral.RuntimeObject:
		// why the early return: a nil *Check in an Authorizable is not a nil Authorizable.
		if c, ok := o.Get("Check").(*Check); ok && c != nil {
			return c, true
		}
	}
	return nil, false
}
