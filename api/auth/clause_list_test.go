package auth_test

import (
	"bytes"
	"reflect"
	"strings"
	"testing"

	"github.com/astralp2p/astral-go/api/apphost"
	"github.com/astralp2p/astral-go/api/auth"
	"github.com/astralp2p/astral-go/api/dir"
	"github.com/astralp2p/astral-go/api/fs"
	"github.com/astralp2p/astral-go/api/indexing"
	"github.com/astralp2p/astral-go/api/ip"
	"github.com/astralp2p/astral-go/api/kcp"
	"github.com/astralp2p/astral-go/api/log"
	"github.com/astralp2p/astral-go/api/mcp"
	"github.com/astralp2p/astral-go/api/messaging"
	"github.com/astralp2p/astral-go/api/nat"
	"github.com/astralp2p/astral-go/api/nearby"
	"github.com/astralp2p/astral-go/api/nodes"
	"github.com/astralp2p/astral-go/api/objects"
	"github.com/astralp2p/astral-go/api/services"
	"github.com/astralp2p/astral-go/api/shell"
	"github.com/astralp2p/astral-go/api/tcp"
	"github.com/astralp2p/astral-go/api/tree"
	"github.com/astralp2p/astral-go/api/user"
	"github.com/astralp2p/astral-go/api/vfs"
	"github.com/astralp2p/astral-go/astral"
)

// crypto.register_signer_action is auth.RegisterSignerAction: api/auth imports
// api/crypto, so the action cannot live in api/crypto.

func TestClauseListRoles(t *testing.T) {
	for _, tc := range []struct {
		objectType string
		role       auth.Role
		fields     string
	}{
		{"mod.user.swarm_manager_role", &user.SwarmManagerRole{}, ""},
		{"mod.user.swarm_trusted_member_role", &user.SwarmTrustedMemberRole{}, ""},
		{"mod.user.swarm_member_role", &user.SwarmMemberRole{}, ""},
		{"mod.apphost.hosted_identity_role", &apphost.HostedIdentityRole{}, ""},
		{"mod.messaging.hosted_mailbox_role", &messaging.HostedMailboxRole{}, ""},
	} {
		t.Run(tc.objectType, func(t *testing.T) { checkType(t, tc.objectType, tc.role, tc.fields) })
	}
}

func TestClauseListActions(t *testing.T) {
	for _, tc := range []struct {
		objectType string
		action     auth.Authorizable
		fields     string
	}{
		{"mod.objects.read_object_action", &objects.ReadObjectAction{}, "ObjectID *astral.ObjectID, Repo astral.String8"},
		{"mod.objects.search_object_action", &objects.SearchObjectAction{}, "ObjectID *astral.ObjectID, Repo astral.String8"},
		{"mod.objects.list_repositories_action", &objects.ListRepositoriesAction{}, ""},
		{"mod.objects.store_object_action", &objects.StoreObjectAction{}, "Repo astral.String8"},
		{"mod.objects.delete_object_action", &objects.DeleteObjectAction{}, "ObjectID *astral.ObjectID, Repo astral.String8"},
		{"mod.objects.manage_repository_action", &objects.ManageRepositoryAction{}, "Repo astral.String8"},
		{"mod.objects.read_blueprint_action", &objects.ReadBlueprintAction{}, "Type astral.String8"},
		{"mod.objects.register_blueprint_action", &objects.RegisterBlueprintAction{}, ""},
		{"mod.objects.register_describer_action", &objects.RegisterDescriberAction{}, ""},
		{"mod.objects.register_finder_action", &objects.RegisterFinderAction{}, ""},
		{"mod.objects.register_searcher_action", &objects.RegisterSearcherAction{}, ""},
		{"mod.indexing.register_indexer_action", &indexing.RegisterIndexerAction{}, ""},
		{"mod.indexing.manage_indexing_action", &indexing.ManageIndexingAction{}, "Repo astral.String8"},
		{"mod.fs.attach_path_action", &fs.AttachPathAction{}, "Repo astral.String8, Path astral.String16"},
		{"mod.vfs.read_action", &vfs.ReadAction{}, "VFSID *astral.Identity, Name astral.String8, Path astral.String16"},
		{"mod.vfs.write_action", &vfs.WriteAction{}, "VFSID *astral.Identity, Name astral.String8, Path astral.String16"},
		{"mod.vfs.manage_action", &vfs.ManageAction{}, "VFSID *astral.Identity, Name astral.String8"},
		{"mod.tree.read_action", &tree.ReadAction{}, "Path astral.String16"},
		{"mod.tree.write_action", &tree.WriteAction{}, "Path astral.String16"},
		{"mod.dir.list_aliases_action", &dir.ListAliasesAction{}, ""},
		{"mod.dir.apply_filters_action", &dir.ApplyFiltersAction{}, ""},
		{"mod.dir.set_alias_action", &dir.SetAliasAction{}, ""},
		{"mod.log.listen_action", &log.ListenAction{}, ""},
		{"mod.mcp.see_agent_action", &mcp.SeeAgentAction{}, "AgentID *astral.Identity"},
		{"mod.mcp.manage_agent_action", &mcp.ManageAgentAction{}, "AgentID *astral.Identity"},
		{"mod.user.claim_node_action", &user.ClaimNodeAction{}, ""},
		{"mod.user.adopt_node_action", &user.AdoptNodeAction{}, "NodeID *astral.Identity, Powers []astral.String8"},
		{"mod.user.expel_node_action", &user.ExpelNodeAction{}, "SubjectID *astral.Identity"},
		{"mod.user.introduce_node_action", &user.IntroduceNodeAction{}, "SubjectID *astral.Identity"},
		{"mod.user.file_expel_request_action", &user.FileExpelRequestAction{}, "SubjectID *astral.Identity"},
		{"mod.user.answer_request_action", &user.AnswerRequestAction{}, "RequestID *astral.ObjectID"},
		{"mod.user.approve_contract_request_action", &user.ApproveContractRequestAction{}, "RequestID *astral.ObjectID"},
		{"mod.user.see_swarm_action", &user.SeeSwarmAction{}, "EntryID *astral.ObjectID"},
		{"mod.user.manage_mnemonic_action", &user.ManageMnemonicAction{}, ""},
		{"mod.apphost.register_handler_action", &apphost.RegisterHandlerAction{}, ""},
		{"mod.apphost.manage_handler_action", &apphost.ManageHandlerAction{}, ""},
		{"mod.apphost.cancel_query_action", &apphost.CancelQueryAction{}, "QueryID astral.Nonce"},
		{"mod.apphost.manage_token_action", &apphost.ManageTokenAction{}, "IdentityID *astral.Identity"},
		{"mod.apphost.hold_object_action", &apphost.HoldObjectAction{}, "ObjectID *astral.ObjectID"},
		{"mod.apphost.approve_app_registration_action", &apphost.ApproveAppRegistrationAction{}, "RequestID *astral.ObjectID"},
		{"mod.services.advertise_service_action", &services.AdvertiseServiceAction{}, "Service astral.String8"},
		{"mod.services.discover_service_action", &services.DiscoverServiceAction{}, "Service astral.String8, NodeID *astral.Identity"},
		{"mod.shell.open_shell_action", &shell.OpenShellAction{}, ""},
		{"mod.shell.sudo_action", &shell.SudoAction{}, "AsID *astral.Identity"},
		{"mod.nodes.resolve_endpoints_action", &nodes.ResolveEndpointsAction{}, ""},
		{"mod.nodes.manage_endpoints_action", &nodes.ManageEndpointsAction{}, ""},
		{"mod.nodes.see_links_action", &nodes.SeeLinksAction{}, ""},
		{"mod.nodes.manage_links_action", &nodes.ManageLinksAction{}, ""},
		{"mod.nodes.see_sessions_action", &nodes.SeeSessionsAction{}, ""},
		{"mod.nodes.manage_sessions_action", &nodes.ManageSessionsAction{}, ""},
		{"mod.nodes.migrate_session_action", &nodes.MigrateSessionAction{}, ""},
		{"mod.nat.traverse_action", &nat.TraverseAction{}, ""},
		{"mod.nat.punch_action", &nat.PunchAction{}, ""},
		{"mod.nat.see_holes_action", &nat.SeeHolesAction{}, ""},
		{"mod.nat.configure_nat_action", &nat.ConfigureNatAction{}, ""},
		{"mod.kcp.manage_endpoint_port_action", &kcp.ManageEndpointPortAction{}, ""},
		{"mod.kcp.see_endpoint_ports_action", &kcp.SeeEndpointPortsAction{}, ""},
		{"mod.tcp.manage_listener_action", &tcp.ManageListenerAction{}, ""},
		{"mod.ip.see_addresses_action", &ip.SeeAddressesAction{}, ""},
		{"mod.nearby.see_nearby_action", &nearby.SeeNearbyAction{}, ""},
		{"mod.nearby.broadcast_action", &nearby.BroadcastAction{}, ""},
		{"mod.messaging.see_mailbox_action", &messaging.SeeMailboxAction{}, "MailboxID *astral.Identity"},
		{"mod.messaging.manage_mailbox_action", &messaging.ManageMailboxAction{}, "MailboxID *astral.Identity"},
		{"mod.messaging.send_message_action", &messaging.SendMessageAction{}, "ToID *astral.Identity"},
		{"mod.messaging.receive_message_action", &messaging.ReceiveMessageAction{}, "FromID *astral.Identity"},
		{"mod.messaging.read_mailbox_action", &messaging.ReadMailboxAction{}, "MailboxID *astral.Identity"},
		{"mod.crypto.register_signer_action", &auth.RegisterSignerAction{}, "Key *crypto.PublicKey"},
		{"mod.auth.manage_authorizer_action", &auth.ManageAuthorizerAction{}, "Action astral.String8, TargetID *astral.Identity"},
	} {
		t.Run(tc.objectType, func(t *testing.T) { checkType(t, tc.objectType, tc.action, tc.fields) })
	}
}

// checkType asserts that the exported type of a registers under objectType, has
// exactly the arguments in fields and survives an encode and a decode.
func checkType(t *testing.T, objectType string, a auth.Authorizable, fields string) {
	t.Helper()

	var got []string
	rt := reflect.TypeOf(a).Elem()
	for i := 0; i < rt.NumField(); i++ {
		if f := rt.Field(i); !f.Anonymous {
			got = append(got, f.Name+" "+f.Type.String())
		}
	}
	if joined := strings.Join(got, ", "); joined != fields {
		t.Fatalf("%s has arguments %q; want %q", objectType, joined, fields)
	}

	if got := a.ObjectType(); got != objectType {
		t.Fatalf("ObjectType() = %q; want %q", got, objectType)
	}

	registered := astral.New(objectType)
	if registered == nil || reflect.TypeOf(registered) != reflect.TypeOf(a) {
		t.Fatalf("astral.New(%q) = %T; want %T", objectType, registered, a)
	}

	a.SetActor(astral.GenerateIdentity())
	var buf bytes.Buffer
	if _, err := a.WriteTo(&buf); err != nil {
		t.Fatalf("write: %v", err)
	}
	back := astral.New(objectType)
	if _, err := back.ReadFrom(&buf); err != nil {
		t.Fatalf("read: %v", err)
	}
	if got := back.(auth.Authorizable).Actor(); !got.IsEqual(a.Actor()) {
		t.Fatalf("actor %v; want %v", got, a.Actor())
	}
}
