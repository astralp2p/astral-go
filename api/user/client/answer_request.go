package user

import (
	"github.com/astralp2p/astral-go/api/user"
	"github.com/astralp2p/astral-go/astral"
	"github.com/astralp2p/astral-go/astral/channel"
	"github.com/astralp2p/astral-go/lib/query"
)

// AnswerRequest answers the request whose entry ID is id in the target node's
// SwarmState: yes when approve is true, a Decline otherwise. It returns the
// signed answer the target wrote, such as a *user.SignedApproval or a
// *user.SignedDecline. An answer of a type this process has no blueprint for
// arrives as an *astral.UnparsedObject. id must not be nil.
//
// as names who signs the answer: "node", "user", or "" for the target's
// default, the node. It is sent only when not empty.
//
// The target refuses an answer that the caller or the target has no power to
// give, and an id that names no request it may answer; the call returns the
// refusal. A hardware user key signs only after a press on the device, so ctx
// bounds that wait.
func (client *Client) AnswerRequest(ctx *astral.Context, id *astral.ObjectID, approve bool, as string) (answer astral.Object, err error) {
	word := "decline"
	if approve {
		word = "approve"
	}

	args := query.Args{"id": id, "answer": word}
	if as != "" {
		args["as"] = as
	}

	ch, err := client.queryCh(ctx, user.OpAnswerRequest, args, channel.AllowUnparsed(true))
	if err != nil {
		return nil, err
	}
	defer ch.Close()

	err = readAnswer(ctx, ch, &answer)
	return
}

// AnswerRequest calls the operation on the default client.
func AnswerRequest(ctx *astral.Context, id *astral.ObjectID, approve bool, as string) (astral.Object, error) {
	return Default().AnswerRequest(ctx, id, approve, as)
}
