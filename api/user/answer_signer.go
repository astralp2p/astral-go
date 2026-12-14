package user

// The values of the as argument of user.answer_request: the key that signs
// the answer. AnswerAsNode signs with the node key; AnswerAsUser signs with
// the user key. An absent as answers with each kind's own signer: the user key
// for join and expel, the node key for app registration and contract request,
// and for an app request the key its Approver names (the user key for user,
// the node key for manage_swarm). A decline keeps the node key for every
// kind, so a user-level app request is declined with AnswerAsUser.
//
// why not in module.go: its test reads every string constant there as an op
// name.
const (
	AnswerAsNode = "node"
	AnswerAsUser = "user"
)
