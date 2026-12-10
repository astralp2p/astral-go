package user

import (
	"bytes"
	"fmt"
	"io"

	"github.com/astralp2p/astral-go/api/auth"
	"github.com/astralp2p/astral-go/api/crypto"
	"github.com/astralp2p/astral-go/astral"
)

// ContractProposal is a contract waiting for its signatures: ProposedBy puts
// Contract up for its issuer and its subject to sign. Each party signs the
// contract body, not the proposal, and stores the signature as a
// ContractSignature. A proposal grants nothing: only the auth.SignedContract
// assembled from it (AssembleContract) carries authority.
//
// Contract.RequestID names the request the proposal answers.
//
// why no Timeout: the request Contract.RequestID names has its own; a
// proposal that names no request never expires on its own.
type ContractProposal struct {
	Contract   *auth.Contract
	ProposedBy *astral.Identity
}

var _ crypto.SignableTextObject = &ContractProposal{}

func (ContractProposal) ObjectType() string { return "mod.user.contract_proposal" }

func (p ContractProposal) WriteTo(w io.Writer) (int64, error) { return astral.Objectify(&p).WriteTo(w) }
func (p *ContractProposal) ReadFrom(src io.Reader) (int64, error) {
	return astral.Objectify(p).ReadFrom(src)
}

func (p ContractProposal) MarshalJSON() ([]byte, error)  { return astral.Objectify(&p).MarshalJSON() }
func (p *ContractProposal) UnmarshalJSON(b []byte) error { return astral.Objectify(p).UnmarshalJSON(b) }

func (p *ContractProposal) SignableHash() []byte {
	id, err := astral.ResolveObjectID(p)
	if err != nil {
		return nil
	}
	return id.Hash[:]
}

// SignableText: <proposed by> proposes contract <contract id>, at most 154
// bytes: an identity prints as 66 characters and an object ID as at most 69.
func (p *ContractProposal) SignableText() string {
	contract := "none"
	if p.Contract != nil {
		if id, err := astral.ResolveObjectID(p.Contract); err == nil {
			contract = id.String()
		}
	}
	return fmt.Sprintf("%s proposes contract %s", p.ProposedBy.String(), contract)
}

// SignedContractProposal is the SwarmState form of a ContractProposal, signed
// by ProposedBy. Its entry ID (astral.ResolveObjectID) is the ProposalID each
// ContractSignature names.
type SignedContractProposal struct {
	*ContractProposal
	ProposedBySig *crypto.Signature
}

func (SignedContractProposal) ObjectType() string { return "mod.user.signed_contract_proposal" }

func (p SignedContractProposal) WriteTo(w io.Writer) (int64, error) {
	return astral.Objectify(&p).WriteTo(w)
}
func (p *SignedContractProposal) ReadFrom(src io.Reader) (int64, error) {
	return astral.Objectify(p).ReadFrom(src)
}

func (p SignedContractProposal) MarshalJSON() ([]byte, error) {
	return astral.Objectify(&p).MarshalJSON()
}
func (p *SignedContractProposal) UnmarshalJSON(b []byte) error {
	return astral.Objectify(p).UnmarshalJSON(b)
}

// IsNil guards against both a nil receiver and an embedded nil body.
func (p *SignedContractProposal) IsNil() bool { return p == nil || p.ContractProposal == nil }

// ContractSignature is one party's signature on the contract of a proposal.
// Sig is the signature auth.SignedContract carries as IssuerSig or
// SubjectSig: Signer signs the proposal's Contract, so Sig verifies against
// the contract body alone and the entry needs no signature of its own.
type ContractSignature struct {
	ProposalID *astral.ObjectID // entry ID of the SignedContractProposal
	Signer     *astral.Identity // the contract's issuer or subject
	Sig        *crypto.Signature
}

func (ContractSignature) ObjectType() string { return "mod.user.contract_signature" }

func (s ContractSignature) WriteTo(w io.Writer) (int64, error) {
	return astral.Objectify(&s).WriteTo(w)
}
func (s *ContractSignature) ReadFrom(src io.Reader) (int64, error) {
	return astral.Objectify(s).ReadFrom(src)
}

func (s ContractSignature) MarshalJSON() ([]byte, error) { return astral.Objectify(&s).MarshalJSON() }
func (s *ContractSignature) UnmarshalJSON(b []byte) error {
	return astral.Objectify(s).UnmarshalJSON(b)
}

// AssembleContract returns the contract p proposes, signed by its issuer and
// its subject, or nil while either party has not signed. Of the entries in
// sigs that name p, it takes for each party the one with the lowest entry ID,
// so every node that holds the same entries builds the same bytes and the
// same contract ID. An entry ID is lower when its Hash is lower as bytes.
//
// why: node keys sign with randomized ECDSA, so two signatures by one party
// differ, and each would give the contract another ID.
// note: it verifies no signature; the caller admits only signatures that
// verify against the contract body.
func AssembleContract(p *SignedContractProposal, sigs []*ContractSignature) *auth.SignedContract {
	if p.IsNil() || p.Contract == nil {
		return nil
	}
	proposalID, err := astral.ResolveObjectID(p)
	if err != nil {
		return nil
	}

	issuerSig := lowestSignature(sigs, proposalID, p.Contract.Issuer)
	subjectSig := lowestSignature(sigs, proposalID, p.Contract.Subject)
	if issuerSig == nil || subjectSig == nil {
		return nil
	}
	return &auth.SignedContract{Contract: p.Contract, IssuerSig: issuerSig, SubjectSig: subjectSig}
}

// lowestSignature returns the Sig of the entry in sigs with the lowest entry
// ID that names proposalID and is signed by party, or nil.
func lowestSignature(sigs []*ContractSignature, proposalID *astral.ObjectID, party *astral.Identity) *crypto.Signature {
	if party.IsZero() {
		return nil
	}
	var lowest *ContractSignature
	var lowestID *astral.ObjectID
	for _, s := range sigs {
		if s == nil || s.Sig == nil || s.ProposalID == nil ||
			!s.ProposalID.IsEqual(proposalID) || !s.Signer.IsEqual(party) {
			continue
		}
		id, err := astral.ResolveObjectID(s)
		if err != nil {
			continue
		}
		if lowestID == nil || bytes.Compare(id.Hash[:], lowestID.Hash[:]) < 0 {
			lowest, lowestID = s, id
		}
	}
	if lowest == nil {
		return nil
	}
	return lowest.Sig
}

func init() {
	astral.MustAdd(&ContractProposal{}, &SignedContractProposal{}, &ContractSignature{})
}
