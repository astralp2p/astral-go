/*
Package messaging describes a module that keeps mail for the identities whose
mailboxes a node hosts.

A participant is an identity with a mailbox: an inbox and an outbox. The node
mints it with MethodCreateMailbox and knows no role beside it: an MCP agent and
an account owner are both participants, and what makes them either is the
product holding their credentials.

A node hosts a mailbox only under a contract it issues and the mailbox identity
signs too: Issuer the hosting node, Subject the mailbox identity, and a permit
for mod.messaging.host_mailbox_action (HostMailboxAction) with Delegation 0 and
no constraints. The action's actor is the mailbox identity and its Host the
node. The walk starts at the mailbox and re-enters as the issuer of each
contract the mailbox is subject to; the root rule allows only when that issuer
equals Host, so a contract another node issued grants Host no hosting.
MethodCreateMailbox issues the hosting contract to the identity it mints,
beside the identity's hosted_app contract (mod.apphost.hosted_app_action), and
neither contract grants what the other does. MethodDeleteMailbox withdraws
hosting on the node alone: it revokes no contract, and the hosting contract
stays valid until it expires.

Two participants exchange mail across mod.messaging.send_action, asked of the
sender, and mod.messaging.receive_action, asked of the recipient; the auth
module answers both. Hosting is a separate question: a hosting grant admits no
message, and neither mail action grants hosting.

Every operation is local-only. A query arriving over a link is rejected, and so
is a query carrying the mcp origin, so an agent reaches none of these
operations on its own host node. A caller of the mail operations acts on its own
boxes, and the node must host the caller's mailbox.

MethodListMessages and MethodReadMessages may name another mailbox: a delegated
read. The caller must be a nonzero identity other than the node, the node must
host the named mailbox, and the caller must hold
mod.messaging.read_mailbox_action (ReadMailboxAction) for it; the caller's own
mailbox need not be hosted there. The authority decides: no root rule answers
the action, so a handler registered for it or the external authority the node
names for it grants the read, and a node with neither refuses every delegated
read. No permit carries the action: ReadMailboxAction refuses every permit, so
no contract carries a delegated read and the authority is asked about the
reader alone. A delegated read never stamps: no message it answers, reply
included, is marked read, and no sender is told a body was collected.
MethodSendMessage, MethodWait and MethodArchive name no mailbox and act on the
caller's own.

A participant answers two queries of its own. MethodMessage carries a Message to
the participant's identity, and its node stores it in that participant's inbox.
MethodReceipt carries a Receipt back to a sender, and the sender's node stamps
the message collected. Both are addressed to a participant rather than to a
node, so they are the queries here a caller reaches over a link. The node
sending either query routes it as itself, with the participant the query comes
from as its caller — the message's sender for a delivery, its recipient for a
receipt — so a link carries both as relay queries. A node takes either only when
it arrived over a link or came from the node's own send path, and rejects any
other copy whatever its target; it answers them only for a mailbox it hosts,
and any other path addressed to that mailbox is a missing route.
*/
package messaging

import "github.com/astralp2p/astral-go/astral"

const (
	MethodCreateMailbox = "messaging.create_mailbox"
	MethodMailbox       = "messaging.mailbox"
	MethodDeleteMailbox = "messaging.delete_mailbox"
	MethodSendMessage   = "messaging.send_message"
	MethodListMessages  = "messaging.list_messages"
	MethodReadMessages  = "messaging.read_messages"
	MethodWait          = "messaging.wait"
	MethodArchive       = "messaging.archive"
)

// MethodMessage is the query that delivers a Message, addressed to the
// recipient participant's identity. It is not an operation: no node serves it,
// and the participant's own node answers it on the participant's behalf.
const MethodMessage = "messaging.message"

// MethodReceipt is the query that carries a Receipt, addressed to the original
// sender's identity. Like MethodMessage it is not an operation: no node serves
// it, and the sender's own node answers it on the sender's behalf.
//
// why neither is an operation: an operation is addressed to a node's identity,
// and both of these are addressed to a participant's. A node mounts its
// modules' operations behind that check, so an operation carrying a receipt
// would be unreachable by the only caller that ever sends one.
//
// why it is the reverse of MethodMessage: the recipient calls and the sender is
// the target, so the pair of identities on the route is the same pair the
// delivery carried, exchanged.
const MethodReceipt = "messaging.receipt"

// RejectNotAdmitted is the reject code a participant's node answered, before
// ErrNotAdmitted, a caller whose message the participant's own side will not
// take. A sender still reads it from a node that predates ErrNotAdmitted.
//
// why a reject code and not a missing route: a missing route is also the answer
// for an identity no node holds and for a node that could not be reached, so a
// caller reading one could not tell a door closed to it from a door that is not
// there — the first is permanent and the second is worth retrying.
//
// The code carries no reason. Which senders a participant takes is held by an
// authority the node asks and that answers one bit, so every ground for the
// refusal reaches the caller as this one code.
//
// note: the sender reads this code whichever node hosts the recipient's
// mailbox. A sending node reaches a recipient on another node through the
// hosted_app contract that node issued the recipient, and the recipient's node
// answers this code over the link. When no relay accepts, the sending node's relay path answers the
// first rejection whose code is not the generic one, with that code.
const RejectNotAdmitted = 5

// ErrNotAdmitted is the answer a participant's node sends, on an accepted
// delivery, to a caller whose message the participant's own side will not take.
// It carries no reason, for the reason RejectNotAdmitted carries none.
var ErrNotAdmitted = astral.NewError("not admitted")

// The two boxes a stored message sits in. A message is in one of them for its
// whole life: inbox is what was written to the owner, outbox what the owner
// wrote. The archive is a state and not a third box — ArchivedAt carries it.
const (
	BoxInbox  = "inbox"
	BoxOutbox = "outbox"
)

// The lists MethodListMessages answers. ListInbox and ListOutbox hold what the
// owner has not archived, from either box as named; ListArchive holds what it
// has, from both.
const (
	ListInbox   = "inbox"
	ListOutbox  = "outbox"
	ListArchive = "archive"
)

// How much of each message's direct replies MethodReadMessages answers:
// ChildrenNone none, ChildrenEnvelopes each reply without its body, and
// ChildrenFull each reply with it. An empty value reads as ChildrenEnvelopes.
//
// The reply ids come back in every mode: they are the shape of the
// conversation, and the mode decides only how much of the replies' content
// one answer carries.
const (
	ChildrenNone      = "none"
	ChildrenEnvelopes = "envelopes"
	ChildrenFull      = "full"
)

// The module's bounds on one read. MaxReadRefs is the most distinct messages
// one read names. MaxChildren is the most replies one read answers per message
// and the default when a request names none.
//
// why the bounds are the module's: a body may be 64 KiB and a message may have
// any number of replies, so an unbounded read is the caller deciding how much
// of the reader's context a stranger fills.
const (
	MaxReadRefs = 20
	MaxChildren = 10
)
