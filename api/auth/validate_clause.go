package auth

import (
	"errors"
	"fmt"

	"github.com/astralp2p/astral-go/astral"
)

var errMissingType = errors.New("missing type")
var errRequiresConstraints = errors.New("requires constraints")
var errTakesNoConstraints = errors.New("takes no constraints")
var errDelegableRole = errors.New("a role is not delegable")
var errRequestedRole = errors.New("a role is not requestable")
var errBareRoleCheck = errors.New("a bare role check is not a role")
var errNotAction = errors.New("not a role or an action")
var errRequestedRuntime = errors.New("a type registered at runtime is not requestable")

// ValidateClause accepts a role at Delegation 0 or any registered action. A requested clause must be an action of a
// type compiled into this process.
//
// A clause for an action registered at runtime (ActorOf) may carry any constraints whose types are known.
func ValidateClause(p *Clause, requested bool) error {
	if p == nil || p.Type == "" {
		return fmt.Errorf("%w: %v", ErrInvalidClause, errMissingType)
	}
	typ := string(p.Type)

	prototype := astral.New(typ)
	if prototype == nil {
		return fmt.Errorf("%w: %s: %w", ErrInvalidClause, typ, ErrUnknownType)
	}

	if _, bare := prototype.(*RoleCheck); bare {
		return fmt.Errorf("%w: %s: %v", ErrInvalidClause, typ, errBareRoleCheck)
	}

	if _, ok := ActorOf(prototype); !ok {
		return fmt.Errorf("%w: %s: %v", ErrInvalidClause, typ, errNotAction)
	}
	if u, found := unparsedConstraint(p.Constraints); found {
		return fmt.Errorf("%w: %s: constraint %s: %w", ErrInvalidClause, typ, u.Type, ErrUnknownType)
	}
	if _, runtime := prototype.(*astral.RuntimeObject); runtime {
		if requested {
			return fmt.Errorf("%w: %s: %v", ErrInvalidClause, typ, errRequestedRuntime)
		}
		return nil
	}

	_, role := prototype.(Role)
	switch {
	case role && requested:
		return fmt.Errorf("%w: %s: %v", ErrInvalidClause, typ, errRequestedRole)
	case role && p.Delegation > 0:
		return fmt.Errorf("%w: %s: %v", ErrInvalidClause, typ, errDelegableRole)
	}

	constrained := !NoConstraints(p.Constraints)
	c, constrainable := prototype.(Constrainable)

	switch {
	case constrained && !constrainable:
		return fmt.Errorf("%w: %s: %v", ErrInvalidClause, typ, errTakesNoConstraints)
	case constrainable && !constrained && !c.ApplyConstraints(nil):
		return fmt.Errorf("%w: %s: %v", ErrInvalidClause, typ, errRequiresConstraints)
	}

	if v, ok := prototype.(ConstraintValidator); ok && constrained {
		if err := v.ValidateConstraints(p.Constraints); err != nil {
			return fmt.Errorf("%w: %s: %v", ErrInvalidClause, typ, err)
		}
	}

	return nil
}
