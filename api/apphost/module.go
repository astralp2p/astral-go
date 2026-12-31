package apphost

import (
	"errors"
)

const (
	MethodRegister        = "apphost.register"
	MethodCreateToken     = "apphost.create_token"
	MethodDeleteToken     = "apphost.delete_token"
	MethodListTokens      = "apphost.list_tokens"
	MethodRegisterHandler = "apphost.register_handler"
	MethodCancel          = "apphost.cancel"
	MethodBind            = "apphost.bind"
	MethodHoldObject      = "apphost.hold_object"
	MethodUnholdObject    = "apphost.unhold_object"
	MethodListHeldObjects = "apphost.list_held_objects"
	MethodRequestContract = "apphost.request_contract"
	MethodWhoami          = "apphost.whoami"
	MethodHosts           = "apphost.hosts"
	MethodCreateGroup     = "apphost.create_group"
	MethodListGroup       = "apphost.list_group"
	MethodJoinGroup       = "apphost.join_group"
)

var ErrProtocolError = errors.New("protocol error")
