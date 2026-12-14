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

	// MethodWithdrawHostedApp takes back the node's hosted_app contract to
	// an app or a mailbox identity. It was apphost.withdraw_relay.
	MethodWithdrawHostedApp = "apphost.withdraw_hosted_app"

	// MethodRequestApproval files an app request (CustomRequest) with the
	// host and streams its outcome; MethodRequestOutcome re-attaches to one.
	MethodRequestApproval = "apphost.request_approval"
	MethodRequestOutcome  = "apphost.request_outcome"

	// MethodRequestAnswered is the op an app serves, not the node: the host
	// queries astral://<app>:apphost.request_answered with a
	// RequestAnsweredMsg.
	MethodRequestAnswered = "apphost.request_answered"
)

var ErrProtocolError = errors.New("protocol error")
