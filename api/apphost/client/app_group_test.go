package apphost

import (
	"errors"
	"io"
	"maps"
	"testing"

	"github.com/astralp2p/astral-go/api/apphost"
	"github.com/astralp2p/astral-go/astral"
	"github.com/astralp2p/astral-go/lib/query"
)

func requireQuery(t *testing.T, router *recordingRouter, method string, want map[string]string) {
	t.Helper()
	path, params := query.Parse(router.queryString)
	if path != method || !maps.Equal(params, want) {
		t.Fatalf("routed %v %v; want %v %v", path, params, method, want)
	}
}

func TestCreateGroup(t *testing.T) {
	want, err := astral.ResolveObjectID(astral.NewString8("group"))
	if err != nil {
		t.Fatal(err)
	}
	client, router := recordingClient(t, want)
	id, err := client.CreateGroup(astral.NewContext(nil), "Home wiki", "wiki")
	if err != nil || !id.IsEqual(want) {
		t.Fatalf("got %v, %v; want %v", id, err, want)
	}
	requireQuery(t, router, apphost.MethodCreateGroup, map[string]string{"name": "Home wiki", "purpose": "wiki"})

	client, _ = recordingClient(t, apphost.ErrAppGroupExists)
	if _, err = client.CreateGroup(astral.NewContext(nil), "Home wiki", "wiki"); !errors.Is(err, apphost.ErrAppGroupExists) {
		t.Fatalf("err = %v; want %v", err, apphost.ErrAppGroupExists)
	}
}

func TestListGroupSendsOnlyTheFiltersSet(t *testing.T) {
	info := &apphost.AppGroupInfo{Name: "Home wiki", Purpose: "wiki", Members: []*astral.Identity{astral.GenerateIdentity()}}
	client, router := recordingClient(t, info, &astral.EOS{})
	groups, err := client.ListGroup(astral.NewContext(nil), "", "wiki", true)
	if err != nil || len(groups) != 1 || groups[0].Name != info.Name || len(groups[0].Members) != 1 {
		t.Fatalf("got %v, %v; want the group", groups, err)
	}
	requireQuery(t, router, apphost.MethodListGroup, map[string]string{"purpose": "wiki", "joined": "true"})

	client, router = recordingClient(t, &astral.EOS{})
	if groups, err = client.ListGroup(astral.NewContext(nil), "", "", false); err != nil || len(groups) != 0 {
		t.Fatalf("got %v, %v; want none", groups, err)
	}
	requireQuery(t, router, apphost.MethodListGroup, map[string]string{})
}

func TestJoinGroup(t *testing.T) {
	requestID, err := astral.ResolveObjectID(astral.NewString8("request"))
	if err != nil {
		t.Fatal(err)
	}
	want := appContract()
	client, router := recordingClient(t, requestID, want)
	var progress []astral.Object
	got, err := client.JoinGroup(astral.NewContext(nil), "Home wiki", nil, func(o astral.Object) { progress = append(progress, o) })
	if err != nil || !got.Subject.IsEqual(want.Subject) || len(progress) != 1 {
		t.Fatalf("got %v, %v after %v; want the contract after the request ID", got, err, progress)
	}
	requireQuery(t, router, apphost.MethodJoinGroup, map[string]string{"name": "Home wiki"})

	client, router = recordingClient(t, apphost.ErrAppGroupNotFound)
	if _, err = client.JoinGroup(astral.NewContext(nil), "", requestID, nil); !errors.Is(err, apphost.ErrAppGroupNotFound) {
		t.Fatalf("err = %v; want %v", err, apphost.ErrAppGroupNotFound)
	}
	requireQuery(t, router, apphost.MethodJoinGroup, map[string]string{"id": requestID.String()})

	client, _ = recordingClient(t, apphost.ErrAppGroupNotFound)
	if _, err = client.JoinGroup(astral.NewContext(nil), "Home wiki", nil, nil); !errors.Is(err, apphost.ErrAppGroupNotFound) {
		t.Fatalf("err = %v; want %v", err, apphost.ErrAppGroupNotFound)
	}
	client, _ = recordingClient(t, requestID)
	if _, err = client.JoinGroup(astral.NewContext(nil), "Home wiki", nil, nil); !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatalf("err = %v; want %v", err, io.ErrUnexpectedEOF)
	}
}
