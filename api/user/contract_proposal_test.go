package user

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/astralp2p/astral-go/api/auth"
	"github.com/astralp2p/astral-go/api/crypto"
	"github.com/astralp2p/astral-go/astral"
	"github.com/decred/dcrd/dcrec/secp256k1/v4"
)

// vectorProposal is the proposal of the vectors: the key of seed 3 proposes
// that the key of seed 1 grants the key of seed 2 a member permit until
// timeWithNanos, answering vectorRequestID.
func vectorProposal() *ContractProposal {
	_, issuer := vectorKey(1)
	_, subject := vectorKey(2)
	_, proposer := vectorKey(3)
	return &ContractProposal{
		Contract: &auth.Contract{
			Issuer:    issuer,
			Subject:   subject,
			Permits:   []*auth.Permit{{Action: astral.String8(MemberAction{}.ObjectType())}},
			ExpiresAt: astral.Time(timeWithNanos()),
			RequestID: vectorRequestID(),
		},
		ProposedBy: proposer,
	}
}

func signHash(t *testing.T, priv *secp256k1.PrivateKey, obj crypto.SignableObject) *crypto.Signature {
	t.Helper()
	sig, err := ecdsa.SignASN1(rand.Reader, priv.ToECDSA(), obj.SignableHash())
	if err != nil {
		t.Fatalf("SignASN1: %v", err)
	}
	return &crypto.Signature{Scheme: crypto.SchemeASN1, Data: sig}
}

func verifies(signer *astral.Identity, sig *crypto.Signature, obj crypto.SignableObject) bool {
	return ecdsa.VerifyASN1(signer.PublicKey().ToECDSA(), obj.SignableHash(), sig.Data)
}

func signedVectorProposal(t *testing.T) *SignedContractProposal {
	t.Helper()
	priv, _ := vectorKey(3)
	p := vectorProposal()
	return &SignedContractProposal{ContractProposal: p, ProposedBySig: signHash(t, priv, p)}
}

// signContract returns the ContractSignature by the key of seed on the
// contract of p.
func signContract(t *testing.T, p *SignedContractProposal, seed byte) *ContractSignature {
	t.Helper()
	priv, signer := vectorKey(seed)
	return &ContractSignature{
		ProposalID: mustID(t, p),
		Signer:     signer,
		Sig:        signHash(t, priv, p.Contract),
	}
}

func mustID(t *testing.T, obj astral.Object) *astral.ObjectID {
	t.Helper()
	id, err := astral.ResolveObjectID(obj)
	if err != nil {
		t.Fatalf("ResolveObjectID: %v", err)
	}
	return id
}

// The ID a ContractSignature names stays the same however the proposal
// travels, and two nodes that build the same proposal body get the same hash.
func TestProposalIDStable(t *testing.T) {
	p := signedVectorProposal(t)
	want := mustID(t, p)

	data, err := astral.EncodeBytes(p)
	if err != nil {
		t.Fatalf("encode: %v", err)
	}
	decoded, err := astral.DecodeAs[*SignedContractProposal](data)
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	if got := mustID(t, decoded); !got.IsEqual(want) {
		t.Errorf("ID after a binary round trip = %v; want %v", got, want)
	}

	js, err := p.MarshalJSON()
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	var fromJSON SignedContractProposal
	if err := fromJSON.UnmarshalJSON(js); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if got := mustID(t, &fromJSON); !got.IsEqual(want) {
		t.Errorf("ID after a JSON round trip = %v; want %v", got, want)
	}

	if !bytes.Equal(vectorProposal().SignableHash(), p.SignableHash()) {
		t.Error("two builds of one proposal body hash differently")
	}
	if mustID(t, p.ContractProposal).IsEqual(want) {
		t.Error("the entry ID of the signed proposal equals the ID of its body")
	}
}

// A party signs the contract body. The signature does not depend on the
// proposal around it, and it is not a signature of the proposal.
func TestSignatureVerifiesAgainstBodyOnly(t *testing.T) {
	p := signedVectorProposal(t)
	s := signContract(t, p, 1)

	if !verifies(s.Signer, s.Sig, p.Contract) {
		t.Fatal("signature does not verify against the contract body")
	}

	_, other := vectorKey(4)
	reproposed := &ContractProposal{Contract: vectorProposal().Contract, ProposedBy: other}
	if !verifies(s.Signer, s.Sig, reproposed.Contract) {
		t.Error("signature does not verify against the same body proposed by another node")
	}

	if verifies(s.Signer, s.Sig, p.ContractProposal) {
		t.Error("a signature of the contract body verifies as a signature of the proposal")
	}
}

func TestSignatureOfOtherBodyFails(t *testing.T) {
	p := signedVectorProposal(t)
	priv, signer := vectorKey(1)

	for name, change := range map[string]func(c *auth.Contract){
		"request id": func(c *auth.Contract) {
			c.RequestID = &astral.ObjectID{Size: 128, Hash: sha256.Sum256([]byte("another request"))}
		},
		"expiry":  func(c *auth.Contract) { c.ExpiresAt = astral.Time(timeWithNanos().Add(time.Second)) },
		"subject": func(c *auth.Contract) { _, c.Subject = vectorKey(4) },
		"permits": func(c *auth.Contract) { c.Permits = nil },
	} {
		other := vectorProposal().Contract
		change(other)
		if verifies(signer, signHash(t, priv, other), p.Contract) {
			t.Errorf("%v: a signature of another body verifies against the proposal's", name)
		}
	}
}

// Node keys sign with randomized ECDSA, so a party that signs twice leaves two
// entries with other bytes. Every node still assembles the same contract: the
// one with the lowest entry ID per party.
func TestTwoSignaturesDifferButAssembleSame(t *testing.T) {
	p := signedVectorProposal(t)
	issuer := signContract(t, p, 1)
	first, second := signContract(t, p, 2), signContract(t, p, 2)
	if bytes.Equal(first.Sig.Data, second.Sig.Data) {
		t.Fatal("two ASN.1 signatures of one body are equal")
	}

	a := AssembleContract(p, []*ContractSignature{issuer, first, second})
	b := AssembleContract(p, []*ContractSignature{second, first, issuer})
	if a == nil || b == nil {
		t.Fatal("no contract assembled from both parties' signatures")
	}
	aBytes, err := astral.EncodeBytes(a)
	if err != nil {
		t.Fatalf("encode: %v", err)
	}
	bBytes, err := astral.EncodeBytes(b)
	if err != nil {
		t.Fatalf("encode: %v", err)
	}
	if !bytes.Equal(aBytes, bBytes) {
		t.Fatal("the order of the signatures changes the assembled contract")
	}

	lowest := first
	if bytes.Compare(mustID(t, second).Hash[:], mustID(t, first).Hash[:]) < 0 {
		lowest = second
	}
	if !bytes.Equal(a.SubjectSig.Data, lowest.Sig.Data) {
		t.Error("the subject signature is not the one with the lowest entry ID")
	}
	if !verifies(a.Issuer, a.IssuerSig, a.Contract) || !verifies(a.Subject, a.SubjectSig, a.Contract) {
		t.Error("the assembled contract does not verify")
	}
}

func TestAssembleContractNeedsBothPartiesOfThisProposal(t *testing.T) {
	p := signedVectorProposal(t)
	issuer, subject, outsider := signContract(t, p, 1), signContract(t, p, 2), signContract(t, p, 4)
	elsewhere := signContract(t, p, 2)
	elsewhere.ProposalID = vectorRequestID()

	for name, sigs := range map[string][]*ContractSignature{
		"issuer only":                    {issuer, outsider},
		"subject only":                   {subject, outsider},
		"subject of another proposal":    {issuer, elsewhere},
		"subject signature without sig":  {issuer, {ProposalID: subject.ProposalID, Signer: subject.Signer}},
		"subject signature without name": {issuer, {Signer: subject.Signer, Sig: subject.Sig}},
	} {
		if c := AssembleContract(p, sigs); c != nil {
			t.Errorf("%v: assembled %v", name, c)
		}
	}
	if c := AssembleContract(nil, []*ContractSignature{issuer, subject}); c != nil {
		t.Errorf("nil proposal: assembled %v", c)
	}
	if c := AssembleContract(p, []*ContractSignature{issuer, subject}); c == nil {
		t.Error("no contract assembled from both parties' signatures")
	}
}

// A reader that knows only the type name on the wire gets each type back.
func TestContractProposalDecodesByTypeName(t *testing.T) {
	p := signedVectorProposal(t)
	for _, obj := range []astral.Object{p.ContractProposal, p, signContract(t, p, 1)} {
		data, err := astral.EncodeBytes(obj)
		if err != nil {
			t.Fatalf("%v: encode: %v", obj.ObjectType(), err)
		}
		got, _, err := astral.Decode(bytes.NewReader(data))
		if err != nil {
			t.Fatalf("%v: decode: %v", obj.ObjectType(), err)
		}
		if got.ObjectType() != obj.ObjectType() {
			t.Fatalf("decoded %v; want %v", got.ObjectType(), obj.ObjectType())
		}
		if !mustID(t, got).IsEqual(mustID(t, obj)) {
			t.Errorf("%v: decoded object has another ID", obj.ObjectType())
		}
	}
}

// The payload is the fields in order, each pointer behind a presence byte
// (00 nil, 01 set). A ContractProposal is the auth.Contract payload (Issuer,
// Subject, Permits as a uint32 count and each permit's Action, Constraints and
// Delegation, ExpiresAt as big-endian Unix nanoseconds, RequestID), then
// ProposedBy as a compressed key. A ContractSignature is ProposalID as
// big-endian Size and then Hash, Signer, then Sig as a string8 scheme and
// bytes16 data. SignableHash is SHA-256 over the stamp 41444330, the type name
// as a string8 and the payload.
func TestContractProposalEncodingGolden(t *testing.T) {
	const (
		issuer   = "031b84c5567b126440995d3ed5aaba0565d71e1834604819ff9c17f5e9d5dd078f"
		subject  = "024d4b6cd1361032ca9bd2aeb9d900aa4d45d9ead80ac9423374c451a7254d0766"
		proposer = "02531fe6068134503d2723133227c867ac8fa6c83c537e9a44c3c5bdbdcb1fe337"
	)
	golden := []struct {
		name    string
		obj     astral.Object
		payload string
	}{{
		name: "contract proposal",
		obj:  vectorProposal(),
		payload: "01" + "01" + issuer + "01" + subject +
			"00000001" + "01" + "16" + hex.EncodeToString([]byte("mod.user.member_action")) + "00" + "00" +
			"17979cfe3d85cd15" +
			"01" + "0000000000000080" + "d33a2f5669e7deb08144d47bde97102bfff67b881b92dc4573124ca86fd06fd5" +
			"01" + proposer,
	}, {
		name: "contract signature",
		obj: &ContractSignature{
			ProposalID: &astral.ObjectID{Size: 512, Hash: sha256.Sum256([]byte("proposal"))},
			Signer:     vectorProposal().Contract.Issuer,
			Sig:        &crypto.Signature{Scheme: crypto.SchemeASN1, Data: astral.Bytes16("sig")},
		},
		payload: "01" + "0000000000000200" + "ecd1378bc9dc130008f00d58db5d26f60db55934a49b949af7e6f6a8da2a2beb" +
			"01" + issuer +
			"01" + "04" + hex.EncodeToString([]byte("asn1")) + "0003" + hex.EncodeToString([]byte("sig")),
	}}
	for _, g := range golden {
		var buf bytes.Buffer
		if _, err := g.obj.WriteTo(&buf); err != nil {
			t.Fatalf("%v: WriteTo: %v", g.name, err)
		}
		if got := hex.EncodeToString(buf.Bytes()); got != g.payload {
			t.Errorf("%v: payload = %v; want %v", g.name, got, g.payload)
		}
	}

	const hash = "6c9ec7b657d2cfda2f1615390991ae56bce9a556949754783f6c82121bb93e0a"
	if got := hex.EncodeToString(vectorProposal().SignableHash()); got != hash {
		t.Errorf("SignableHash = %v; want %v", got, hash)
	}
}

// The text names the contract by its ID, whose string grows with Size up to
// the width of the largest Size; the text still fits a text signer then.
func TestContractProposalTextFitsTheLongestContractID(t *testing.T) {
	p := vectorProposal()
	id := mustID(t, p.Contract).String()
	longest := astral.ObjectID{Size: math.MaxUint64}.String()
	if len(longest) <= len(id) {
		t.Fatalf("an ID of the largest Size prints as %d bytes, the vector's as %d", len(longest), len(id))
	}

	text := strings.Replace(p.SignableText(), id, longest, 1)
	if n := commitmentPrefixLen + len(text); n > textSignerLimit {
		t.Fatalf("signed message is %d bytes, over %d: %q", n, textSignerLimit, text)
	}
}
