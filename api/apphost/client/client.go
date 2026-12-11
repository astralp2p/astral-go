package apphost

import (
	"crypto/rand"
	"sync"

	"github.com/astralp2p/astral-go/astral"
	"github.com/astralp2p/astral-go/astral/channel"
	"github.com/astralp2p/astral-go/lib/astrald"
)

var DefaultProtocol = "tcp"

// Client sends apphost RPC requests on behalf of an application identity.
type Client struct {
	astral   *astrald.Client
	targetID *astral.Identity

	// registrant is the nonce the next Register or RegisterWith of this
	// client presents as the nonce argument of apphost.register. A call that
	// ends without a token keeps it. Once a token arrives, the client draws a
	// new one, so the next call registers another app.
	//
	// The nonce is at least 128 random bits: rand.Text gives 26 base32
	// characters, and the node refuses a nonce under 26 characters.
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

	// why: Default is one client that the goroutines of an app share.
	registrantMu sync.Mutex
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

// presentedNonce returns the registrant nonce the next call presents.
func (client *Client) presentedNonce() string {
	client.registrantMu.Lock()
	defer client.registrantMu.Unlock()
	return client.registrant
}

// retireNonce draws a new registrant nonce once the registration that nonce
// filed has delivered its token. It keeps a nonce that another call has
// drawn since.
//
// why: two calls in flight present one nonce. The second token must not
// retire the nonce a third call has presented since the first token.
func (client *Client) retireNonce(nonce string) {
	client.registrantMu.Lock()
	defer client.registrantMu.Unlock()
	if client.registrant == nonce {
		client.registrant = rand.Text()
	}
}

func (client *Client) queryCh(ctx *astral.Context, method string, args any, cfg ...channel.ConfigFunc) (*channel.Channel, error) {
	return client.astral.WithTarget(client.targetID).QueryChannel(ctx, method, args, cfg...)
}
