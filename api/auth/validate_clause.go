package auth

import (
	"errors"
	"fmt"

	"github.com/astralp2p/astral-go/astral"
)

var errMissingType = errors.New("missing type")
var errUnknownType = errors.New("unknown type")
var errRequiresConstraints = errors.New("requires constraints")
var errDelegableRole = errors.New("a role is not delegable")
var errRequestedRole = errors.New("a role is not requestable")
var errNotGrantable = errors.New("not grantable")
var errBareRoleCheck = errors.New("a bare role check is not a role")

type grantable interface{ Grantable() }

// ValidateClause accepts a role at Delegation 0 or a grantable action. A requested clause must be a grantable action.
func ValidateClause(p *Clause, requested bool) error {
	if p == nil || p.Type == "" {
		return fmt.Errorf("%w: %v", ErrInvalidClause, errMissingType)
	}
	typ := string(p.Type)

	prototype := astral.New(typ)
	if prototype == nil {
		return fmt.Errorf("%w: %s: %v", ErrInvalidClause, typ, errUnknownType)
	}

	if _, bare := prototype.(*RoleCheck); bare {
		return fmt.Errorf("%w: %s: %v", ErrInvalidClause, typ, errBareRoleCheck)
	}

	_, role := prototype.(Role)
	_, grant := prototype.(grantable)
	switch {
	case role && requested:
		return fmt.Errorf("%w: %s: %v", ErrInvalidClause, typ, errRequestedRole)
	case role && p.Delegation > 0:
		return fmt.Errorf("%w: %s: %v", ErrInvalidClause, typ, errDelegableRole)
	case !role && !grant:
		return fmt.Errorf("%w: %s: %v", ErrInvalidClause, typ, errNotGrantable)
	}

	constrained := !NoConstraints(p.Constraints)

	if c, ok := prototype.(Constrainable); ok && !constrained && !c.ApplyConstraints(nil) {
		return fmt.Errorf("%w: %s: %v", ErrInvalidClause, typ, errRequiresConstraints)
	}

	if v, ok := prototype.(ConstraintValidator); ok && constrained {
		if err := v.ValidateConstraints(p.Constraints); err != nil {
			return fmt.Errorf("%w: %s: %v", ErrInvalidClause, typ, err)
		}
	}

	return nil
}
