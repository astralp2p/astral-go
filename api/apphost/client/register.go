package apphost

import (
	"fmt"

	"github.com/astralp2p/astral-go/api/apphost"
	"github.com/astralp2p/astral-go/astral"
	"github.com/astralp2p/astral-go/astral/channel"
	"github.com/astralp2p/astral-go/lib/query"
)

// Register provisions a fresh guest identity on the default node.
func Register(ctx *astral.Context) (*apphost.AccessToken, error) {
	return Default().Register(ctx)
}

// RegisterWith provisions a fresh guest identity on the default node.
func RegisterWith(ctx *astral.Context, req *apphost.RegisterRequest) (*apphost.AccessToken, error) {
	return Default().RegisterWith(ctx, req)
}

// Register provisions a fresh guest identity end to end: once the
// registration is approved, the node generates a keypair, signs its
// hosted_app contract to the new identity, and mints an access token for the
// identity. This is how an app bootstraps itself on first run, so the session
// issuing the query is normally anonymous — the credential being asked for is
// the one the caller does not have yet.
//
// Register asks for no permits; an app asks for them with RequestContract.
// RegisterWith also names the app, sets its VFS switches and sends its
// attachments.
//
// Every call of one client presents the client's registrant nonce as the
// nonce argument. A call that ends without a token, dropped or refused, keeps
// the nonce. Until the registration's Timeout, the next call then re-attaches
// to the registration the earlier call filed and receives a token of its app,
// instead of filing another. The node re-attaches a call after it has answered
// with a token too, so a call whose token was lost on the way gets one on the
// next call. Once a token arrives the client draws a new nonce, so one client
// registers several apps one after another, each with a registration of its
// own. Two calls in flight at once present one nonce and share one
// registration; registering apps at the same time takes a client each.
//
// The node accepts the query before the registration is decided, so a refusal
// arrives as an error object, which surfaces here as an error, as does any
// failure past the accept gate. The wait may be long, as an approval may wait
// on a person. It ends with ctx: Register closes the query, which tells the
// node that nobody waits for its answer, and returns ctx's error.
func (client *Client) Register(ctx *astral.Context) (*apphost.AccessToken, error) {
	return client.RegisterWith(ctx, &apphost.RegisterRequest{})
}

// RegisterWith is Register with the whole registration: the app's name, its
// VFS switches and its attachments. The query carries the nonce argument alone; req travels on the
// channel as one object, even when it is empty. A nil req is refused with
// apphost.ErrProtocolError before anything is sent.
func (client *Client) RegisterWith(ctx *astral.Context, req *apphost.RegisterRequest) (*apphost.AccessToken, error) {
	if req == nil {
		return nil, fmt.Errorf("%w: nil register request", apphost.ErrProtocolError)
	}

	nonce := client.presentedNonce()
	ch, err := client.queryCh(ctx, apphost.MethodRegister, query.Args{"nonce": nonce})
	if err != nil {
		return nil, err
	}
	defer ch.Close()

	if err = ch.Send(req); err != nil {
		return nil, err
	}

	token, err := readAccessToken(ctx, ch)
	if err != nil {
		return nil, err
	}
	client.retireNonce(nonce)
	return token, nil
}

// readAccessToken reads the node's answer: the minted token, or the error
// object a failed step streams. An answer carrying neither is a protocol
// error — registration has no empty success, and a nil token returned with a
// nil error would strand the caller at the one call it cannot retry blind.
// The read ends with ctx, and a token that arrived stands however ctx ends.
func readAccessToken(ctx *astral.Context, ch *channel.Channel) (token *apphost.AccessToken, err error) {
	err = ch.Switch(channel.Expect(&token), channel.PassErrors, channel.WithContext(ctx))

	// why: WithContext ends the read by closing the channel, which reads as an
	// answer without a token or as a transport error, not as the end of ctx.
	if token == nil && ctx.Err() != nil {
		return nil, ctx.Err()
	}
	if err != nil {
		return nil, err
	}

	if token == nil {
		return nil, fmt.Errorf("%w: apphost.register returned no access token", apphost.ErrProtocolError)
	}

	return token, nil
}
