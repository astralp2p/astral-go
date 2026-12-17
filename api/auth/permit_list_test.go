package auth_test

import (
	"bytes"
	"reflect"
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

func TestPermitListRoles(t *testing.T) {
	for _, tc := range []struct {
		objectType string
		role       auth.Role
	}{
		{"mod.user.swarm_manager_role", &user.SwarmManagerRole{}},
		{"mod.user.swarm_trusted_member_role", &user.SwarmTrustedMemberRole{}},
		{"mod.user.swarm_member_role", &user.SwarmMemberRole{}},
		{"mod.apphost.hosted_identity_role", &apphost.HostedIdentityRole{}},
		{"mod.messaging.hosted_mailbox_role", &messaging.HostedMailboxRole{}},
	} {
		t.Run(tc.objectType, func(t *testing.T) { checkType(t, tc.objectType, tc.role) })
	}
}

func TestPermitListActions(t *testing.T) {
	for _, tc := range []struct {
		objectType string
		action     auth.Authorizable
	}{
		{"mod.objects.read_object_action", &objects.ReadObjectAction{}},
		{"mod.objects.search_object_action", &objects.SearchObjectAction{}},
		{"mod.objects.list_repositories_action", &objects.ListRepositoriesAction{}},
		{"mod.objects.store_object_action", &objects.StoreObjectAction{}},
		{"mod.objects.delete_object_action", &objects.DeleteObjectAction{}},
		{"mod.objects.manage_repository_action", &objects.ManageRepositoryAction{}},
		{"mod.objects.read_blueprint_action", &objects.ReadBlueprintAction{}},
		{"mod.objects.register_blueprint_action", &objects.RegisterBlueprintAction{}},
		{"mod.objects.register_describer_action", &objects.RegisterDescriberAction{}},
		{"mod.objects.register_finder_action", &objects.RegisterFinderAction{}},
		{"mod.objects.register_searcher_action", &objects.RegisterSearcherAction{}},
		{"mod.indexing.register_indexer_action", &indexing.RegisterIndexerAction{}},
		{"mod.indexing.manage_indexing_action", &indexing.ManageIndexingAction{}},
		{"mod.fs.attach_path_action", &fs.AttachPathAction{}},
		{"mod.vfs.read_action", &vfs.ReadAction{}},
		{"mod.vfs.write_action", &vfs.WriteAction{}},
		{"mod.vfs.manage_action", &vfs.ManageAction{}},
		{"mod.tree.read_action", &tree.ReadAction{}},
		{"mod.tree.write_action", &tree.WriteAction{}},
		{"mod.dir.list_aliases_action", &dir.ListAliasesAction{}},
		{"mod.dir.apply_filters_action", &dir.ApplyFiltersAction{}},
		{"mod.dir.set_alias_action", &dir.SetAliasAction{}},
		{"mod.log.listen_action", &log.ListenAction{}},
		{"mod.mcp.see_agent_action", &mcp.SeeAgentAction{}},
		{"mod.mcp.manage_agent_action", &mcp.ManageAgentAction{}},
		{"mod.user.claim_node_action", &user.ClaimNodeAction{}},
		{"mod.user.adopt_node_action", &user.AdoptNodeAction{}},
		{"mod.user.expel_node_action", &user.ExpelNodeAction{}},
		{"mod.user.introduce_node_action", &user.IntroduceNodeAction{}},
		{"mod.user.file_expel_request_action", &user.FileExpelRequestAction{}},
		{"mod.user.answer_request_action", &user.AnswerRequestAction{}},
		{"mod.user.approve_contract_request_action", &user.ApproveContractRequestAction{}},
		{"mod.user.see_swarm_action", &user.SeeSwarmAction{}},
		{"mod.user.manage_mnemonic_action", &user.ManageMnemonicAction{}},
		{"mod.apphost.register_handler_action", &apphost.RegisterHandlerAction{}},
		{"mod.apphost.manage_handler_action", &apphost.ManageHandlerAction{}},
		{"mod.apphost.cancel_query_action", &apphost.CancelQueryAction{}},
		{"mod.apphost.manage_token_action", &apphost.ManageTokenAction{}},
		{"mod.apphost.hold_object_action", &apphost.HoldObjectAction{}},
		{"mod.apphost.approve_app_registration_action", &apphost.ApproveAppRegistrationAction{}},
		{"mod.services.advertise_service_action", &services.AdvertiseServiceAction{}},
		{"mod.services.discover_service_action", &services.DiscoverServiceAction{}},
		{"mod.shell.open_shell_action", &shell.OpenShellAction{}},
		{"mod.shell.sudo_action", &shell.SudoAction{}},
		{"mod.nodes.resolve_endpoints_action", &nodes.ResolveEndpointsAction{}},
		{"mod.nodes.manage_endpoints_action", &nodes.ManageEndpointsAction{}},
		{"mod.nodes.see_links_action", &nodes.SeeLinksAction{}},
		{"mod.nodes.manage_links_action", &nodes.ManageLinksAction{}},
		{"mod.nodes.see_sessions_action", &nodes.SeeSessionsAction{}},
		{"mod.nodes.manage_sessions_action", &nodes.ManageSessionsAction{}},
		{"mod.nodes.migrate_session_action", &nodes.MigrateSessionAction{}},
		{"mod.nat.traverse_action", &nat.TraverseAction{}},
		{"mod.nat.punch_action", &nat.PunchAction{}},
		{"mod.nat.see_holes_action", &nat.SeeHolesAction{}},
		{"mod.nat.configure_nat_action", &nat.ConfigureNatAction{}},
		{"mod.kcp.manage_endpoint_port_action", &kcp.ManageEndpointPortAction{}},
		{"mod.kcp.see_endpoint_ports_action", &kcp.SeeEndpointPortsAction{}},
		{"mod.tcp.manage_listener_action", &tcp.ManageListenerAction{}},
		{"mod.ip.see_addresses_action", &ip.SeeAddressesAction{}},
		{"mod.nearby.see_nearby_action", &nearby.SeeNearbyAction{}},
		{"mod.nearby.broadcast_action", &nearby.BroadcastAction{}},
		{"mod.messaging.see_mailbox_action", &messaging.SeeMailboxAction{}},
		{"mod.messaging.manage_mailbox_action", &messaging.ManageMailboxAction{}},
		{"mod.messaging.send_message_action", &messaging.SendMessageAction{}},
		{"mod.messaging.receive_message_action", &messaging.ReceiveMessageAction{}},
		{"mod.messaging.read_mailbox_action", &messaging.ReadMailboxAction{}},
		{"mod.crypto.register_signer_action", &auth.RegisterSignerAction{}},
		{"mod.auth.manage_authorizer_action", &auth.ManageAuthorizerAction{}},
	} {
		t.Run(tc.objectType, func(t *testing.T) { checkType(t, tc.objectType, tc.action) })
	}
}

// checkType asserts that the exported type of a registers under objectType and
// survives an encode and a decode.
func checkType(t *testing.T, objectType string, a auth.Authorizable) {
	t.Helper()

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
