# lib/apps

`lib/apps` registers an external app handler with the local node and routes
inbound apphost queries through an `astral.Router`.

`Serve(ctx, router, opts...)` creates a local IPC handler, registers it through
the default `AppRegistrar`, gates inbound queries until the registrar is ready,
then blocks routing queries until `ctx` is cancelled.

`ServeWith(ctx, router, registrar, opts...)` uses an explicit registrar. If the
registrar implements `lib/astrald.ReadyGate`, queries are gated until
`Ready()` closes. If serve options add registration hooks, the registrar must
implement `RegistrationHookRegistrar`.

## Basic app with routing.NewApp

`routing.NewApp` exposes exported methods with the op signature as routes.
Method names are converted to snake case, so `Hello` becomes `hello`.

```go
package main

import (
	"fmt"
	"os"

	"github.com/astralp2p/astrald/astral"
	"github.com/astralp2p/astrald/astral/channel"
	"github.com/astralp2p/astrald/lib/apps"
	libastrald "github.com/astralp2p/astrald/lib/astrald"
	"github.com/astralp2p/astrald/lib/routing"
)

type API struct{}

type helloArgs struct {
	Name string `query:"required"`
	Out  string
}

func (api *API) Hello(ctx *astral.Context, q *routing.IncomingQuery, args helloArgs) error {
	ch := q.Accept(channel.WithOutputFormat(args.Out))
	defer ch.Close()

	return ch.Send(astral.NewString16("hello, " + args.Name))
}

func main() {
	if err := apps.Serve(libastrald.NewContext(), routing.NewApp(&API{})); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
```

The app handles queries for `hello?name=alice`. `routing.NewApp` also exposes
`.spec`, which streams operation specs for the app.

To control registration explicitly, create a registrar and pass it to
`ServeWith`:

```go
ctx := libastrald.NewContext()
app := routing.NewApp(&API{})
reg := apps.NewAppRegistrar(ctx, apps.WithRetry())

if err := apps.ServeWith(ctx, app, reg); err != nil {
	panic(err)
}
```

`ServeWith` applies route mounts from serve options before registration, just
like `Serve`.

## Wiring configurations

Use these combinations for the common app shapes:

```go
// Plain app: routes only.
err := apps.Serve(ctx, routing.NewApp(api))

// App whose API implements objects.Finder: generate objects.find and register it.
err := apps.Serve(ctx, routing.NewApp(api), apps.WithObjectFinder(api))

// App whose API implements objects.Searcher: generate objects.search and register it.
err := apps.Serve(ctx, routing.NewApp(api), apps.WithObjectSearcher(api))

// App whose API implements objects.Describer: generate objects.describe and register it.
err := apps.Serve(ctx, routing.NewApp(api), apps.WithObjectDescriber(api))

// Combine several capabilities on the same app.
err := apps.Serve(ctx, routing.NewApp(api),
    apps.WithObjectFinder(api),
    apps.WithObjectSearcher(api),
    apps.WithObjectDescriber(api),
)

// App with its own objects.* implementation: mount the route yourself and
// register the app as an external provider via WithRegistrationHook.
app := routing.NewApp(api)
app.Add("objects", objectOps)
err := apps.Serve(ctx, app, apps.WithRegistrationHook(objectsclient.RegisterFinder))

// Explicit registrar: useful for retry policy, test doubles, or custom bind setup.
reg := apps.NewAppRegistrar(ctx, apps.WithRetry())
err := apps.ServeWith(ctx, routing.NewApp(api), reg)
```

## Node actions

Each piece of a served app calls node ops that check an action. Every app
its host registered holds `mod.apphost.hosted_identity_role` on that host,
which backs the actions below. The app asks for another action, such as
`mod.vfs.read_action`, with `apphost.request_contract`, which answers with a
signed contract. The contract passes an action on only when its issuer holds
the action through a role marked `ChainRoot()`, or when the node's external
authority allows the issuer the action.

An app defines an action of its own as a type that embeds `auth.Check`, pushes
it to the node with `WithBlueprintSync`, and asks the node about it with the
`auth` client's `Authorize`.

| Option | Node op | Action |
|---|---|---|
| `Serve`, `ServeWith` | `apphost.register_handler` | `mod.apphost.register_handler_action` |
| `WithServices` | `services.advertise` | `mod.services.advertise_service_action` |
| `WithObjectFinder` | `objects.register_finder` | `mod.objects.register_finder_action` |
| `WithObjectSearcher` | `objects.register_searcher` | `mod.objects.register_searcher_action` |
| `WithObjectDescriber` | `objects.register_describer` | `mod.objects.register_describer_action` |
| `WithBlueprintSync` | `objects.blueprints`, `objects.register_blueprint` | `mod.objects.read_blueprint_action`, `mod.objects.register_blueprint_action` |
| `auth` client `Authorize` | `auth.authorize` | `mod.auth.ask_authorization_action` |
| `crypto` client `RegisterSigner` | `crypto.register_signer` | `mod.crypto.register_signer_action` |

A refused `objects.blueprints` fails the first registration with
`blueprint sync: objects.blueprints refused; the app needs
mod.objects.read_blueprint_action`. A refused `objects.register_blueprint` is
logged per type and does not fail the registration.

## Generated objects.find route

`WithObjectFinder(finder)` mounts an `objects.find` route onto a
`routing.ScopedOpRouter` such as `routing.NewApp(...)`, and adds the replayable
registration hook that calls `objects.register_finder` on the local node.
The snippets below use `sig.Send` and `sig.RecvOk` so finder streams unblock
when the query context is cancelled.

```go
// App carries any regular routing ops. Left empty here for brevity.
type App struct{}

// MyFinder is a separate value that implements objects.Finder.
type MyFinder struct {
	ids map[string]struct{}
}

func (f *MyFinder) FindObject(ctx *astral.Context, id *astral.ObjectID) (<-chan *astral.Identity, error) {
	out := make(chan *astral.Identity)
	go func() {
		defer close(out)

		if id == nil {
			return
		}
		if _, ok := f.ids[id.String()]; !ok {
			return
		}
		if provider := ctx.Identity(); provider != nil && !provider.IsZero() {
			_ = sig.Send(ctx, out, provider)
		}
	}()
	return out, nil
}

func main() {
	app := &App{}
	finder := &MyFinder{ids: map[string]struct{}{
		"2e56f...": {},
	}}

	err := apps.Serve(
		libastrald.NewContext(),
		routing.NewApp(app),
		apps.WithObjectFinder(finder),
	)
	if err != nil {
		panic(err)
	}
}
```

`routing.NewApp(app)` and `apps.WithObjectFinder(finder)` take distinct
values: the first defines the routing surface (custom ops, `.spec`), the
second installs the finder capability. Nothing forces them to be the same
struct — they can be, but the two roles stay separable.

The generated route accepts `objects.find?id=<object-id>&out=<format>`, calls
each configured finder, streams non-zero provider identities, and finishes with
`astral.EOS`. Missing or zero `id` sends an Astral error followed by `EOS`.

## Generated objects.search route

`WithObjectSearcher(searcher)` mounts an `objects.search` route onto a
`routing.ScopedOpRouter`, and adds the replayable registration hook that calls
`objects.register_searcher` on the local node. The generated route fans the
query out across every configured searcher and forwards each result. Dedup
is left to the node-side `objects.search` op, which already dedupes across
all searchers.

```go
type App struct{}

// MySearcher is a separate value that implements objects.Searcher.
type MySearcher struct {
    index map[string]*astral.ObjectID
}

func (s *MySearcher) SearchObject(ctx *astral.Context, query objects.SearchQuery) (<-chan *objects.SearchResult, error) {
    out := make(chan *objects.SearchResult)
    go func() {
        defer close(out)

        needle := strings.ToLower(string(query.Query))
        for name, id := range s.index {
            if needle != "" && !strings.Contains(strings.ToLower(name), needle) {
                continue
            }
            _ = sig.Send(ctx, out, &objects.SearchResult{ObjectID: id})
        }
    }()
    return out, nil
}

func main() {
    app := &App{}
    searcher := &MySearcher{index: map[string]*astral.ObjectID{
        "alpha": &astral.ObjectID{ /* ... */ },
        "beta":  &astral.ObjectID{ /* ... */ },
    }}

    err := apps.Serve(
        libastrald.NewContext(),
        routing.NewApp(app),
        apps.WithObjectSearcher(searcher),
    )
    if err != nil {
        panic(err)
    }
}
```

The generated route accepts `objects.search?q=<query>&out=<format>`, parses
`q` via `objects.SearchQuery.UnmarshalText`, fans across every configured
searcher, drops `nil`/zero `ObjectID`s, and finishes with `astral.EOS`. An
empty `q` is a valid "match everything" query — passed through unchanged.
The node-side op dedupes across all searchers, so this route forwards
duplicates as-is.

## Generated objects.describe route

`WithObjectDescriber(describer)` mounts an `objects.describe` route onto a
`routing.ScopedOpRouter`, and adds the replayable registration hook that calls
`objects.register_describer` on the local node. The generated route fans the
request across every configured describer and forwards each non-empty
descriptor.

```go
type App struct{}

// MyDescriber is a separate value that implements objects.Describer.
type MyDescriber struct {
    titles map[string]string
}

func (d *MyDescriber) DescribeObject(ctx *astral.Context, id *astral.ObjectID) (<-chan *objects.Descriptor, error) {
    out := make(chan *objects.Descriptor)
    go func() {
        defer close(out)

        if id == nil || id.IsZero() {
            return
        }
        title, ok := d.titles[id.String()]
        if !ok {
            return
        }
        _ = sig.Send(ctx, out, &objects.Descriptor{
            ObjectID: id,
            Data:     astral.NewString16(title),
        })
    }()
    return out, nil
}

func main() {
    app := &App{}
    describer := &MyDescriber{titles: map[string]string{
        "2e56f...": "example object",
    }}

    err := apps.Serve(
        libastrald.NewContext(),
        routing.NewApp(app),
        apps.WithObjectDescriber(describer),
    )
    if err != nil {
        panic(err)
    }
}
```

The generated route accepts `objects.describe?id=<object-id>&out=<format>`,
fans across every configured describer, drops descriptors with `nil` `Data`,
and finishes with `astral.EOS`. Missing or zero `id` sends an Astral error
followed by `EOS`. `SourceID` is left to the describer; the node-side
`ExternalDescriber` stamps it from the registration identity later.

## Custom objects.* route plus registration

When the app exposes its own `objects.find`, `objects.search`, or
`objects.describe` route, register it as an external provider by passing the
matching `objectsclient.Register*` to `WithRegistrationHook`. The hook calls
the corresponding `objects.register_*` op on the local node after the app
handler is attached, and `AppRegistrar` replays it on reconnect. The example
below shows the Finder shape; Searcher and Describer follow the same
pattern.

```go
type objectOps struct {
	finder *API
}

type findArgs struct {
	ID  *astral.ObjectID `query:"required"`
	Out string
}

func (ops *objectOps) Find(ctx *astral.Context, q *routing.IncomingQuery, args findArgs) error {
	ctx, cancel := ctx.WithCancel()
	defer cancel()

	ch := q.Accept(channel.WithOutputFormat(args.Out))
	defer ch.Close()

	if args.ID == nil || args.ID.IsZero() {
		if err := ch.Send(astral.NewError("id is required")); err != nil {
			return err
		}
		return ch.Send(&astral.EOS{})
	}

	providers, err := ops.finder.FindObject(ctx, args.ID)
	if err != nil {
		return ch.Send(astral.Err(err))
	}

	for {
		provider, ok, err := sig.RecvOk(ctx, providers)
		if err != nil || !ok {
			break
		}
		if provider != nil && !provider.IsZero() {
			if err := ch.Send(provider); err != nil {
				return err
			}
		}
	}
	return ch.Send(&astral.EOS{})
}

func main() {
	finder := &API{ids: map[string]struct{}{"2e56f...": {}}}

	app := routing.NewApp(&API{})
	app.Add("objects", &objectOps{finder: finder})

	err := apps.Serve(
		libastrald.NewContext(),
		app,
		apps.WithRegistrationHook(objectsclient.RegisterFinder),
	)
	if err != nil {
		panic(err)
	}
}
```

`app.Add("objects", ops)` scopes `Find` under `objects`, so the method handles
`objects.find`. The registration hook makes the node add this app as an
external finder, causing the node's own `objects.find` implementation to query
the app later.

## Custom replay hook

Registration hooks run after the app handler is attached to the node. The
default `AppRegistrar` also runs them after reconnect replay, after all known
handlers have been re-attached.

Use hooks for plug-and-play registrations the node forgets when the bind
channel drops — external finders, describers, and searchers. Do not use
them for registrations the node persists in its own state (for example
indexers); those survive reconnects without replay.

```go
func main() {
	app := routing.NewApp(&API{})

	err := apps.Serve(
		libastrald.NewContext(),
		app,
		apps.WithRegistrationHook(objectsclient.RegisterDescriber),
		apps.WithRegistrationHook(objectsclient.RegisterSearcher),
	)
	if err != nil {
		panic(err)
	}
}
```

`WithRegistrationHooks(h1, h2, ...)` adds several hooks in one call. Nil
serve options or nil hooks return an error before serving.

## Offering services

`WithServices` advertises a provider's services on every registration and
reconnect. The node asks the provider what each caller is offered; the
provider answers with one function per service.

```go
p := services.NewProvider(map[string]services.OfferingFunc{
	"player": func(ctx *astral.Context, caller *astral.Identity) (*api.Update, error) {
		ops := astral.NewBundle()
		_ = ops.Append(&api.OperationsList{Operations: []astral.String8{"player.play", "player.pause"}})
		return &api.Update{Available: true, Info: ops}, nil
	},
})

err := apps.Serve(ctx, routing.NewApp(&API{}), apps.WithServices(p))
```

`services` is `api/services/client` and `api` is `api/services`.

* The handler leaves `Name` and `ProviderID` empty; the SDK sets `Name` and the
  node sets `ProviderID`.
* A handler error or a nil update is answered as unavailable.
* `p.Change(callers...)` asks the node to re-evaluate those callers;
  `p.ChangeAll()` re-evaluates every following caller. Without an open binding
  both do nothing.
* An advertise refused because the node still holds the previous binding is
  retried with backoff for 30 seconds.

A consumer follows offerings with `services.Watch(ctx, names)`, which keeps the
current set and reports the outcome of the initial attempt on `Initial()`.
`Initial()` closes without an outcome when the stream fails first; `Err()`
then names the failure. `Close()` ends the stream.

`services.WithReconnect(min, max)` makes the Watcher reopen its follow after
the stream ends, after a node restart or a lost connection. The wait starts at
`min` (default 1 s), doubles up to `max` (default 30 s), and returns to `min`
after a follow that reached its boundary.

* The Watcher keeps the set it held and `Stale()` reports true from the end of
  a stream until a reopened follow's complete boundary.
* A reopened follow's events are staged until its boundary, then applied in one
  step: one `Changed()` signal and one `Synced()` signal.
* An incomplete boundary keeps the offerings it did not show, and `Stale()`
  stays true until each of them is updated or removed, or a later boundary is
  complete.
* `Initial()` reports the first boundary only; `Synced()` signals every
  boundary.
* `Err()` stays nil while the Watcher reopens. The Watcher stops on `Close()`,
  on the end of its context, or when the node refuses the very first follow
  before its boundary.

`WithDiscovery(names, reach, onChange)` runs such a Watcher for as long as
`Serve` runs, and calls `onChange` after every change:

```go
err := apps.Serve(ctx, routing.NewApp(&API{}),
	apps.WithDiscovery([]string{"player"}, api.ReachSwarm, func(w *services.Watcher) {
		if !w.Stale() {
			show(w.Offerings())
		}
	}))
```

`services.FollowReconnecting(ctx, reach, names)` is the same reopen loop for
a caller that reads discovery events: a reopened follow sends the difference
to the events before it, then its own `Initial`.
