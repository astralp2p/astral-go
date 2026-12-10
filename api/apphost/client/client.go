package apphost

import (
	"crypto/rand"

	"github.com/astralp2p/astral-go/astral"
	"github.com/astralp2p/astral-go/astral/channel"
	"github.com/astralp2p/astral-go/lib/astrald"
)

var DefaultProtocol = "tcp"

// Client sends apphost RPC requests on behalf of an application identity.
type Client struct {
	astral   *astrald.Client
	targetID *astral.Identity

	// registrant is the nonce every Register and RegisterWith of this client
	// presents as the nonce argument of apphost.register.
	//
	// why per client: a call after a dropped one re-attaches to the
	// registration the dropped call filed only when it presents the same
	// nonce, and an app calls again with the client it called with.
	//
	// note: the nonce is a bearer credential, as whoever presents it while the
	// registration is open takes the app's token. It travels in the query
	// string, so the node must redact the nonce argument from its logs as it
	// redacts token and passphrase (secretArgs in astrald core/query_log.go).
	registrant string
}

var defaultClient *Client

func New(targetID *astral.Identity, client *astrald.Client) *Client {
	if client == nil {
		client = astrald.Default()
	}
	return &Client{astral: client, targetID: targetID, registrant: rand.Text()}
}

func Default() *Client {
	if defaultClient == nil {
		defaultClient = New(nil, astrald.Default())
	}
	return defaultClient
}

func (client *Client) queryCh(ctx *astral.Context, method string, args any, cfg ...channel.ConfigFunc) (*channel.Channel, error) {
	return client.astral.WithTarget(client.targetID).QueryChannel(ctx, method, args, cfg...)
}
