package apphost

import "github.com/astralp2p/astral-go/astral"

var ErrInvalidAppGroup = astral.NewError("invalid app group name or purpose")
var ErrAppGroupExists = astral.NewError("an app group with this name exists")
var ErrAppGroupNotFound = astral.NewError("app group not found")
var ErrAlreadyAppGroupMember = astral.NewError("already a member of the app group")
