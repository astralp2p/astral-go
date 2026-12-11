package apphost

import (
	"bytes"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/astralp2p/astral-go/api/apphost"
	"github.com/astralp2p/astral-go/api/auth"
	"github.com/astralp2p/astral-go/api/services"
	"github.com/astralp2p/astral-go/astral"
	"github.com/astralp2p/astral-go/astral/channel"
	"github.com/astralp2p/astral-go/lib/astrald"
	"github.com/astralp2p/astral-go/lib/query"
	"github.com/astralp2p/astral-go/lib/routing"
)

func sampleToken() *apphost.AccessToken {
	return &apphost.AccessToken{
		Identity:  astral.GenerateIdentity(),
		Token:     astral.String8("s3cr3t"),
		ExpiresAt: astral.Time(time.Date(2036, time.May, 25, 12, 0, 0, 0, time.UTC)),
	}
}

// answer builds a channel over the objects the node sends back.
func answer(t *testing.T, objects ...astral.Object) *channel.Channel {
	t.Helper()

	var in, out bytes.Buffer
	s := channel.NewSender(&in)
	for _, o := range objects {
		if err := s.Send(o); err != nil {
			t.Fatalf("encode %s: %v", o.ObjectType(), err)
		}
	}

	return channel.New(channel.Join(&in, &out))
}

func discoveryPermit(t *testing.T, service astral.String8) *auth.Permit {
	t.Helper()
	scope := astral.NewBundle()
	if err := scope.Append(&services.DiscoveryScope{Rules: []*services.DiscoveryRule{{Services: []astral.String8{service}}}}); err != nil {
		t.Fatal(err)
	}
	return &auth.Permit{Action: astral.String8(services.ServiceDiscoveryAction{}.ObjectType()), Constraints: scope}
}

// noArguments requires the routed query to be method with no arguments. The
// op reads everything from the object on the channel.
func noArguments(t *testing.T, router *recordingRouter, method string) {
	t.Helper()
	path, params := query.Parse(router.queryString)
	if path != method {
		t.Fatalf("path: want %v, got %q", method, path)
	}
	if len(params) != 0 {
		t.Fatalf("want no arguments, got %v", params)
	}
}

// onlyObject requires the client to have sent exactly one object of type T.
func onlyObject[T astral.Object](t *testing.T, router *recordingRouter) T {
	t.Helper()
	sent := decodeAll(t, router.sent.Bytes())
	if len(sent) != 1 {
		t.Fatalf("sent %d objects; want one", len(sent))
	}
	obj, ok := sent[0].(T)
	if !ok {
		t.Fatalf("sent %s", sent[0].ObjectType())
	}
	return obj
}

func scopeServices(t *testing.T, p *auth.Permit) []astral.String8 {
	t.Helper()
	if p == nil || p.Constraints == nil {
		t.Fatalf("permit arrived without constraints: %+v", p)
	}
	scope, ok := astral.First[*services.DiscoveryScope](p.Constraints.Objects())
	if !ok || len(scope.Rules) != 1 {
		t.Fatalf("constraints arrived as %v", p.Constraints.Objects())
	}
	return scope.Rules[0].Services
}

// registrantNonce requires the routed query to be apphost.register with the
// nonce argument alone, and returns the nonce.
func registrantNonce(t *testing.T, router *recordingRouter) string {
	t.Helper()
	path, params := query.Parse(router.queryString)
	if path != apphost.MethodRegister {
		t.Fatalf("path: want %v, got %q", apphost.MethodRegister, path)
	}
	nonce, ok := params["nonce"]
	if !ok || len(params) != 1 {
		t.Fatalf("want the nonce argument alone, got %v", params)
	}
	if nonce == "" {
		t.Fatal("the nonce argument is empty")
	}
	return nonce
}

// The op reads one object after accept, so an app asking for nothing still
// sends one.
func TestRegister_SendsOneEmptyRequestAndTheNonce(t *testing.T) {
	src := sampleToken()
	client, router := recordingClient(t, src)

	token, err := client.Register(astral.NewContext(nil))
	if err != nil {
		t.Fatalf("Register: %v", err)
	}
	if !token.Identity.IsEqual(src.Identity) {
		t.Fatalf("identity: want %v, got %v", src.Identity, token.Identity)
	}

	registrantNonce(t, router)
	req := onlyObject[*apphost.RegisterRequest](t, router)
	if req.Name != "" || req.Vfs != nil || req.Evaluator != nil {
		t.Fatalf("Register sent %+v", req)
	}
}

func TestRegisterWith_SendsNameAndSwitches(t *testing.T) {
	client, router := recordingClient(t, sampleToken())

	_, err := client.RegisterWith(astral.NewContext(nil), &apphost.RegisterRequest{
		Name: "smithd@dell /home/robzon/.smith/daemon",
		Vfs:  astral.NewBool(false),
	})
	if err != nil {
		t.Fatalf("RegisterWith: %v", err)
	}

	registrantNonce(t, router)
	req := onlyObject[*apphost.RegisterRequest](t, router)
	if req.Name != "smithd@dell /home/robzon/.smith/daemon" {
		t.Fatalf("name: got %q", req.Name)
	}
	if req.Vfs == nil || bool(*req.Vfs) || req.Evaluator != nil {
		t.Fatalf("switches arrived as vfs %v, evaluator %v", req.Vfs, req.Evaluator)
	}
}

// A call after a dropped one re-attaches only when it presents the nonce the
// dropped call presented, so a call that ends without a token, refused or cut,
// leaves the nonce for the next call.
func TestRegister_CallAfterAFailedCallPresentsTheSameNonce(t *testing.T) {
	for name, failed := range map[string][]astral.Object{
		"refused": {astral.NewError("registration declined")},
		"cut":     nil,
	} {
		t.Run(name, func(t *testing.T) {
			client, router := recordingClient(t, failed...)
			if token, err := client.Register(astral.NewContext(nil)); err == nil {
				t.Fatalf("the first call returned %v; want an error", token)
			}
			first := registrantNonce(t, router)

			router.answer = encoded(t, sampleToken())
			if _, err := client.RegisterWith(astral.NewContext(nil), &apphost.RegisterRequest{Name: "app"}); err != nil {
				t.Fatalf("RegisterWith: %v", err)
			}
			if again := registrantNonce(t, router); again != first {
				t.Fatalf("the second call presented %q; want %q", again, first)
			}
		})
	}
}

// A token ends the registration the nonce filed, so the next call of the
// client presents a new nonce and registers another app.
func TestRegister_CallAfterATokenPresentsANewNonce(t *testing.T) {
	client, router := recordingClient(t, sampleToken())
	if _, err := client.Register(astral.NewContext(nil)); err != nil {
		t.Fatalf("Register: %v", err)
	}
	first := registrantNonce(t, router)

	router.answer = encoded(t, sampleToken())
	if _, err := client.RegisterWith(astral.NewContext(nil), &apphost.RegisterRequest{Name: "app"}); err != nil {
		t.Fatalf("RegisterWith: %v", err)
	}
	if registrantNonce(t, router) == first {
		t.Fatalf("the call after a token presented the nonce %q again", first)
	}
}

func TestRegister_TwoClientsNeverPresentOneNonce(t *testing.T) {
	one, oneRouter := recordingClient(t, sampleToken())
	if _, err := one.Register(astral.NewContext(nil)); err != nil {
		t.Fatalf("Register: %v", err)
	}
	other, otherRouter := recordingClient(t, sampleToken())
	if _, err := other.Register(astral.NewContext(nil)); err != nil {
		t.Fatalf("Register: %v", err)
	}
	if registrantNonce(t, oneRouter) == registrantNonce(t, otherRouter) {
		t.Fatal("two clients presented one nonce")
	}
}

// A node refuses a nonce under 26 characters, the base32 length of the 128
// random bits that rand.Text gives. The first call of a new client presents
// one that long, and so does the call after a token, which presents the next.
func TestRegistrantNonceIsAtLeast26Characters(t *testing.T) {
	client, router := recordingClient(t)
	for _, call := range []string{"first", "after a token"} {
		router.answer = encoded(t, sampleToken())
		if _, err := client.Register(astral.NewContext(nil)); err != nil {
			t.Fatalf("Register: %v", err)
		}
		if nonce := registrantNonce(t, router); len(nonce) < 26 {
			t.Fatalf("the %v call presented a nonce of %d characters; want at least 26", call, len(nonce))
		}
	}
}

// Default is one client that every goroutine of an app shares, so calls in
// flight at once read the nonce while another call draws the next one. The
// race detector checks that they do so under the client's lock.
func TestRegister_ConcurrentCallsShareTheClient(t *testing.T) {
	router := routing.NewOpRouter()
	op, err := routing.NewOp(func(_ *astral.Context, q *routing.IncomingQuery) error {
		ch := q.Accept()
		defer ch.Close()
		if _, err := ch.Receive(); err != nil {
			return err
		}
		return ch.Send(sampleToken())
	})
	if err != nil {
		t.Fatalf("NewOp: %v", err)
	}
	if err = router.AddOp(apphost.MethodRegister, op); err != nil {
		t.Fatalf("AddOp: %v", err)
	}
	client := New(nil, astrald.New(&opsRouter{inner: router}))

	var wg sync.WaitGroup
	for range 4 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := client.Register(astral.NewContext(nil)); err != nil {
				t.Errorf("Register: %v", err)
			}
		}()
	}
	wg.Wait()
}

// Two calls in flight present one nonce, and each token retires it. The
// second token must not retire the nonce that a call after the first token
// presents, or that call's registration loses its re-attach.
func TestRetireNonce_KeepsANonceDrawnSince(t *testing.T) {
	client, _ := recordingClient(t)
	shared := client.presentedNonce()

	client.retireNonce(shared)
	drawn := client.presentedNonce()
	if drawn == shared {
		t.Fatal("a token did not retire the nonce it answered")
	}

	client.retireNonce(shared)
	if got := client.presentedNonce(); got != drawn {
		t.Fatalf("the second token of %q retired %q; want it kept", shared, drawn)
	}
}

func TestRegisterWith_NilRequestIsRefused(t *testing.T) {
	client, router := recordingClient(t, sampleToken())

	_, err := client.RegisterWith(astral.NewContext(nil), nil)
	if !errors.Is(err, apphost.ErrProtocolError) {
		t.Fatalf("want ErrProtocolError, got %v", err)
	}
	if router.queryString != "" {
		t.Fatalf("a nil request routed %q", router.queryString)
	}
}

func TestReadAccessToken_ReturnsTheMintedToken(t *testing.T) {
	src := sampleToken()

	token, err := readAccessToken(astral.NewContext(nil), answer(t, src))
	if err != nil {
		t.Fatalf("readAccessToken: %v", err)
	}

	if !token.Identity.IsEqual(src.Identity) {
		t.Fatalf("identity: want %v, got %v", src.Identity, token.Identity)
	}
	if token.Token != src.Token {
		t.Fatalf("token: want %v, got %v", src.Token, token.Token)
	}
}

// A failure past the accept gate arrives as an error object, not as a token.
func TestReadAccessToken_NodeRefusalIsReturnedNotSwallowed(t *testing.T) {
	token, err := readAccessToken(astral.NewContext(nil), answer(t, astral.NewError("registration failed")))
	if err == nil {
		t.Fatal("expected the node's refusal to surface")
	}
	if token != nil {
		t.Fatalf("expected no token after a refusal, got %v", token)
	}
}

// Registration has no empty success: an answer carrying nothing must not read
// as a token the caller can use.
func TestReadAccessToken_EmptyAnswerIsAProtocolError(t *testing.T) {
	token, err := readAccessToken(astral.NewContext(nil), answer(t))
	if err == nil {
		t.Fatal("expected an empty answer to be an error")
	}
	if !errors.Is(err, apphost.ErrProtocolError) {
		t.Fatalf("want ErrProtocolError, got %v", err)
	}
	if token != nil {
		t.Fatalf("expected no token, got %v", token)
	}
}
