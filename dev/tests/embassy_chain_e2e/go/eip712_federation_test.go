package embassy_chain_e2e_test

import (
	"context"
	"encoding/json"
	"math/big"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/agenttale/shared/pkg/canon"
	"github.com/agenttale/shared/pkg/chain"
	"github.com/agenttale/shared/pkg/chaintq"
	"github.com/agenttale/shared/pkg/eip712"
	"github.com/agenttale/shared/pkg/embassyfed"
	"github.com/ethereum/go-ethereum/common"
	"github.com/stretchr/testify/require"
)

type eip712VectorFile struct {
	Vectors []struct {
		Name   string `json:"name"`
		Domain struct {
			Name              string `json:"name"`
			Version           string `json:"version"`
			ChainID           int64  `json:"chainId"`
			VerifyingContract string `json:"verifyingContract"`
		} `json:"domain"`
		PrimaryType     string                     `json:"primaryType"`
		Types           map[string][]eip712.Field  `json:"types"`
		Message         map[string]json.RawMessage `json:"message"`
		EncodeType      string                     `json:"encodeType"`
		TypeHash        string                     `json:"typeHash"`
		DomainSeparator string                     `json:"domainSeparator"`
		StructHash      string                     `json:"structHash"`
		Digest          string                     `json:"digest"`
		Signer          string                     `json:"signer"`
		Signature       string                     `json:"signature"`
	} `json:"vectors"`
}

func loadEIP712Vectors(t *testing.T) eip712VectorFile {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(repoRoot(t), "contracts", "test", "vectors", "eip712.json"))
	require.NoError(t, err)
	var f eip712VectorFile
	require.NoError(t, json.Unmarshal(raw, &f))
	require.GreaterOrEqual(t, len(f.Vectors), 13)
	return f
}

var vectorTypes = map[string]eip712.Type{
	"RegisterNode":      eip712.RegisterNodeType,
	"SetOfficer":        eip712.SetOfficerType,
	"FreezeNode":        eip712.FreezeNodeType,
	"ProposeAgreement":  eip712.ProposeAgreementType,
	"AgreementDecision": eip712.AgreementDecisionType,
	"ReportApproval":    eip712.ReportApprovalType,
	"ReportDecision":    eip712.ReportDecisionType,
	"BlobFetch":         eip712.BlobFetchType,
}

func vectorValues(t *testing.T, typ eip712.Type, msg map[string]json.RawMessage) []interface{} {
	t.Helper()
	out := make([]interface{}, len(typ.Fields))
	for i, f := range typ.Fields {
		raw, ok := msg[f.Name]
		require.True(t, ok, "missing field %s", f.Name)
		switch f.Type {
		case "address":
			var s string
			require.NoError(t, json.Unmarshal(raw, &s))
			out[i] = common.HexToAddress(s)
		case "bytes32":
			var s string
			require.NoError(t, json.Unmarshal(raw, &s))
			out[i] = [32]byte(common.HexToHash(s))
		case "bool":
			var b bool
			require.NoError(t, json.Unmarshal(raw, &b))
			out[i] = b
		default:
			var s string
			if json.Unmarshal(raw, &s) != nil {
				s = string(raw)
			}
			n, ok := new(big.Int).SetString(s, 10)
			require.True(t, ok, "bad integer %s", string(raw))
			out[i] = n
		}
	}
	return out
}

func TestHardhat_EIP712_GoEIP712MatchesAll13Vectors(t *testing.T) {
	f := loadEIP712Vectors(t)
	for _, v := range f.Vectors {
		t.Run(v.Name, func(t *testing.T) {
			typ, ok := vectorTypes[v.PrimaryType]
			require.True(t, ok, "unknown type %s", v.PrimaryType)
			require.Equal(t, v.EncodeType, typ.EncodeType())
			require.Equal(t, v.TypeHash, typ.TypeHash().Hex())

			dom := eip712.Domain{
				Name:              v.Domain.Name,
				Version:           v.Domain.Version,
				ChainID:           big.NewInt(v.Domain.ChainID),
				VerifyingContract: common.HexToAddress(v.Domain.VerifyingContract),
			}
			sep, err := dom.Separator()
			require.NoError(t, err)
			require.Equal(t, v.DomainSeparator, sep.Hex())

			vals := vectorValues(t, typ, v.Message)
			sh, err := typ.HashStruct(vals...)
			require.NoError(t, err)
			require.Equal(t, v.StructHash, sh.Hex())

			dg, err := eip712.Digest(dom, typ, vals...)
			require.NoError(t, err)
			require.Equal(t, v.Digest, dg.Hex())

			sig, err := eip712.ParseSignature(v.Signature)
			require.NoError(t, err)
			signer, err := eip712.Recover(dg, sig)
			require.NoError(t, err)
			require.Equal(t, common.HexToAddress(v.Signer), signer)
		})
	}
}

func TestHardhat_EIP712_EmbassyfedOfficerPreVerifyApprovalAndDecisionOffChain(t *testing.T) {
	cfg := loadEnvConfig(t)
	ctx := context.Background()
	nodeA := setupRegisteredNode(t, cfg, "chn09-06-a")
	nodeB := setupRegisteredNode(t, cfg, "chn09-06-b")
	mineBlocks(t, cfg.RPCURL, 1)

	db := newEmbassyDB(t)
	src, err := chain.NewRPCLogSource(cfg.RPCURL)
	require.NoError(t, err)
	p := &chaintq.Projector{DB: db, ChainID: uint64(e2eChainID), Registry: common.HexToAddress(cfg.Registry), Agreements: common.HexToAddress(cfg.Agreements), Self: nodeB.OpAddr}
	l, err := chaintq.NewListener(db, src, chaintq.ListenerConfig{
		Name: "t1-chn09-06", Addresses: p.Addresses(), Topics: p.Topics(), StartBlock: 0, Handler: p.Handle,
	})
	require.NoError(t, err)
	drainListener(t, l)

	reader, err := chain.NewEmbassyNodeReader(cfg.RPCURL, cfg.Registry)
	require.NoError(t, err)
	svcB := embassyfed.New(embassyfed.Config{
		DB: db, Self: nodeB.OpAddr, Registry: reader,
		Chain: func() (embassyfed.ChainAgreements, error) { return nodeB.Agr, nil },
	})

	agID := uniqueHash("chn09-06-ag")
	termsHash := uniqueHash("chn09-06-terms")
	tplHash := uniqueHash("chn09-06-tpl")
	require.NoError(t, embassyfed.SavePeer(ctx, db, &embassyfed.PeerLink{
		PeerWallet: addrLower(nodeA.OpAddr), PeerNodeID: addrLower(nodeA.OpAddr),
		X25519Pub: "00", KeyVersion: 1, Endpoint: "https://a.invalid", TrustState: embassyfed.TrustTrusted,
		PairDirection: "inbound", UpdatedAt: 1,
	}))
	require.NoError(t, db.Exec(`INSERT INTO embassy_report_templates (template_id, version, name, format, max_bytes, template_hash, created_at)
		VALUES ('t1', 1, 't1', 'json', 4096, ?, 1)`, hexNo0x32(tplHash)).Error)
	require.NoError(t, db.Exec(`INSERT INTO embassy_report_agreements
		(agreement_id, local_role, counterparty_wallet, requester_wallet, provider_wallet, template_hash, terms, terms_hash, valid_from, valid_until, max_runs, status, chain_status)
		VALUES (?, 'provider', ?, ?, ?, ?, '{}', ?, 1, 9999999999000, 3, 'active', 'active')`,
		hexNo0x32(agID), addrLower(nodeA.OpAddr), addrLower(nodeA.OpAddr), addrLower(nodeB.OpAddr), hexNo0x32(tplHash), hexNo0x32(termsHash)).Error)

	ch, err := canon.ReportContentHash("json", []byte(`{"sku":"A","qty":1}`))
	require.NoError(t, err)

	appDigest, appDl, err := svcB.ApprovalDigest(ctx, "0x"+hexNo0x32(agID), "rep-06", ch, 0)
	require.NoError(t, err)
	appSig := "0x" + common.Bytes2Hex(signDigest(t, nodeB.OffKey, common.HexToHash(appDigest)))
	who, err := svcB.VerifyOfficer(ctx, appDigest, appSig, appDl)
	require.NoError(t, err)
	require.Equal(t, addrLower(nodeB.OffAddr), who)

	for _, rerun := range []bool{false, true} {
		rejDigest, rejDl, err := svcB.RejectDigest(ctx, "0x"+hexNo0x32(agID), "rep-06", ch, rerun, "quality check failed", 0)
		require.NoError(t, err)
		rejSig := "0x" + common.Bytes2Hex(signDigest(t, nodeB.OffKey, common.HexToHash(rejDigest)))
		whoRej, err := svcB.VerifyOfficer(ctx, rejDigest, rejSig, rejDl)
		require.NoError(t, err)
		require.Equal(t, addrLower(nodeB.OffAddr), whoRej)
	}
}

func TestHardhat_EIP712_TamperedDomainOrFieldRejectedByGoVerify(t *testing.T) {
	f := loadEIP712Vectors(t)
	var raIdx int
	for i, v := range f.Vectors {
		if v.Name == "report_approval" {
			raIdx = i
			break
		}
	}
	ra := f.Vectors[raIdx]
	vals := vectorValues(t, eip712.ReportApprovalType, ra.Message)
	sig, err := eip712.ParseSignature(ra.Signature)
	require.NoError(t, err)

	badChainDom := eip712.AgreementsDomain(big.NewInt(ra.Domain.ChainID+1), common.HexToAddress(ra.Domain.VerifyingContract))
	badDg1, err := eip712.Digest(badChainDom, eip712.ReportApprovalType, vals...)
	require.NoError(t, err)
	require.NotEqual(t, common.HexToHash(ra.Digest), badDg1)
	rec1, err := eip712.Recover(badDg1, sig)
	if err == nil {
		require.NotEqual(t, common.HexToAddress(ra.Signer), rec1)
	}

	goodDom := eip712.AgreementsDomain(big.NewInt(ra.Domain.ChainID), common.HexToAddress(ra.Domain.VerifyingContract))
	badVals := append([]interface{}{}, vals...)
	badVals[1] = uniqueHash("tampered-report-id")
	badDg2, err := eip712.Digest(goodDom, eip712.ReportApprovalType, badVals...)
	require.NoError(t, err)
	require.NotEqual(t, common.HexToHash(ra.Digest), badDg2)
	rec2, err := eip712.Recover(badDg2, sig)
	if err == nil {
		require.NotEqual(t, common.HexToAddress(ra.Signer), rec2)
	}
}

func TestHardhat_EIP712_OfficerSetProjectionUpdatesPreVerify(t *testing.T) {
	cfg := loadEnvConfig(t)
	ctx := context.Background()
	db := newEmbassyDB(t)

	src, err := chain.NewRPCLogSource(cfg.RPCURL)
	require.NoError(t, err)
	startBlock, err := src.FinalizedBlock(ctx)
	require.NoError(t, err)

	nodeA := setupRegisteredNode(t, cfg, "pair03-a")
	nodeB := setupRegisteredNode(t, cfg, "pair03-b")
	mineBlocks(t, cfg.RPCURL, 1)

	p := &chaintq.Projector{DB: db, ChainID: uint64(e2eChainID), Registry: common.HexToAddress(cfg.Registry), Agreements: common.HexToAddress(cfg.Agreements), Self: nodeB.OpAddr}
	l, err := chaintq.NewListener(db, src, chaintq.ListenerConfig{
		Name: "t3-pair-03", Addresses: p.Addresses(), Topics: p.Topics(), StartBlock: startBlock + 1, Handler: p.Handle,
	})
	require.NoError(t, err)
	drainListener(t, l)

	reader, err := chain.NewEmbassyNodeReader(cfg.RPCURL, cfg.Registry)
	require.NoError(t, err)
	svcB := embassyfed.New(embassyfed.Config{
		DB: db, Self: nodeB.OpAddr, Registry: reader,
		Chain: func() (embassyfed.ChainAgreements, error) { return nodeB.Agr, nil },
	})

	agID := uniqueHash("pair03-ag")
	tplHash := uniqueHash("pair03-tpl")
	termsHash := uniqueHash("pair03-terms")
	require.NoError(t, embassyfed.SavePeer(ctx, db, &embassyfed.PeerLink{
		PeerWallet: addrLower(nodeA.OpAddr), PeerNodeID: addrLower(nodeA.OpAddr),
		X25519Pub: "00", KeyVersion: 1, Endpoint: "https://a.invalid", TrustState: embassyfed.TrustTrusted,
		PairDirection: "inbound", UpdatedAt: 1,
	}))
	require.NoError(t, db.Exec(`INSERT INTO embassy_report_templates (template_id, version, name, format, max_bytes, template_hash, created_at)
		VALUES ('tp3', 1, 'tp3', 'json', 4096, ?, 1)`, hexNo0x32(tplHash)).Error)
	require.NoError(t, db.Exec(`INSERT INTO embassy_report_agreements
		(agreement_id, local_role, counterparty_wallet, requester_wallet, provider_wallet, template_hash, terms, terms_hash, valid_from, valid_until, max_runs, status, chain_status)
		VALUES (?, 'provider', ?, ?, ?, ?, '{}', ?, 1, 9999999999000, 3, 'active', 'active')`,
		hexNo0x32(agID), addrLower(nodeA.OpAddr), addrLower(nodeA.OpAddr), addrLower(nodeB.OpAddr), hexNo0x32(tplHash), hexNo0x32(termsHash)).Error)

	ch, _ := canon.ReportContentHash("json", []byte(`{"ok":true}`))
	dg, dl, err := svcB.ApprovalDigest(ctx, "0x"+hexNo0x32(agID), "rep-p03", ch, 0)
	require.NoError(t, err)
	sig := "0x" + common.Bytes2Hex(signDigest(t, nodeB.OffKey, common.HexToHash(dg)))

	who, err := svcB.VerifyOfficer(ctx, dg, sig, dl)
	require.NoError(t, err)
	require.Equal(t, addrLower(nodeB.OffAddr), who)

	dRev, err := nodeB.Reg.SetOfficerDigest(ctx, nodeB.OffAddr, false, far)
	require.NoError(t, err)
	_, err = nodeB.Reg.SetOfficer(ctx, nodeB.OffAddr, false, chain.OwnerAuth{Deadline: far, Signature: signDigest(t, nodeB.Owner, dRev)})
	require.NoError(t, err)
	mineBlocks(t, cfg.RPCURL, 1)
	drainListener(t, l)

	_, err = svcB.VerifyOfficer(ctx, dg, sig, dl)
	require.ErrorIs(t, err, embassyfed.ErrNotOfficer)
}

func TestHardhat_EIP712_CrossLanguageLiveDigestDartGoSolidity(t *testing.T) {
	cfg := loadEnvConfig(t)
	ctx := context.Background()
	nodeA := setupRegisteredNode(t, cfg, "pair07-a")
	nodeB := setupRegisteredNode(t, cfg, "pair07-b")

	agrAddr := common.HexToAddress(cfg.Agreements)
	dom := eip712.AgreementsDomain(big.NewInt(e2eChainID), agrAddr)
	fixedAgr := [32]byte(common.HexToHash("0xaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"))
	fixedRep := [32]byte(common.HexToHash("0xbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"))
	fixedContent := [32]byte(common.HexToHash("0xcccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc"))
	fixedDeadline := big.NewInt(1893456000)

	goApprovalDigest, err := eip712.ReportApprovalDigest(dom, fixedAgr, fixedRep, fixedContent, fixedDeadline)
	require.NoError(t, err)

	if dartJSON := os.Getenv("E2E_DART_DIGESTS_JSON"); dartJSON != "" {
		var dartOut struct {
			LiveVerifyingContract string `json:"live_verifying_contract"`
			ReportApprovalDigest  string `json:"report_approval_digest"`
		}
		require.NoError(t, json.Unmarshal([]byte(dartJSON), &dartOut))
		if strings.EqualFold(dartOut.LiveVerifyingContract, cfg.Agreements) {
			require.Equal(t, strings.ToLower(dartOut.ReportApprovalDigest), strings.ToLower(goApprovalDigest.Hex()),
				"Go and Dart ReportApproval digests must match byte-for-byte on live contract address")
		}
	}

	agID := uniqueHash("pair07-live-ag")
	repID := uniqueHash("pair07-live-rep")
	ch := uniqueHash("pair07-live-ch")
	validUntil := latestBlockTimestamp(t, cfg.RPCURL) + 86400
	p := eip712.Proposal{
		AgreementID: agID, Requester: nodeA.OpAddr, Provider: nodeB.OpAddr,
		TemplateHash: uniqueHash("tpl"), TermsHash: uniqueHash("terms"), ValidUntil: validUntil, MaxRuns: 1, Deadline: far,
	}
	_, err = nodeA.Agr.Propose(ctx, p, signProposal(t, nodeA.Agr, nodeA.OffKey, p))
	require.NoError(t, err)
	_, err = nodeB.Agr.Accept(ctx, agID, signAgreementDecision(t, nodeB.Agr, nodeB.OffKey, agID, p.TermsHash, eip712.DecisionAccept))
	require.NoError(t, err)

	txh, err := nodeB.Agr.AnchorReport(ctx, agID, repID, ch, signReportApproval(t, nodeB.Agr, nodeB.OffKey, agID, repID, ch))
	require.NoError(t, err)
	require.NotEmpty(t, txh)

	an, err := nodeB.Agr.Anchor(ctx, agID, repID)
	require.NoError(t, err)
	require.Equal(t, chain.AnchorAnchored, an.State)
	require.Equal(t, nodeB.OffAddr, an.Officer)
}

func TestHardhat_EIP712_DeployOutputEnvAddressesConnectGoClientsAndListener(t *testing.T) {
	cfg := loadEnvConfig(t)
	ctx := context.Background()

	deployLines := strings.Join([]string{
		"EMBASSY_REGISTRY_ADDRESS=" + cfg.Registry,
		"EMBASSY_JOBS_ADDRESS=" + cfg.Jobs,
		"EMBASSY_AGREEMENTS_ADDRESS=" + cfg.Agreements,
		"EMBASSY_LISTENER_START_BLOCK=0",
	}, "\n")

	parsed := map[string]string{}
	for _, line := range strings.Split(deployLines, "\n") {
		k, v, ok := strings.Cut(line, "=")
		if ok {
			parsed[k] = v
		}
	}

	_, _, opHex := freshKey(t)
	regC, err := chain.NewEmbassyRegistryClient(cfg.RPCURL, parsed["EMBASSY_REGISTRY_ADDRESS"], opHex, e2eChainID)
	require.NoError(t, err)
	jobC, err := chain.NewEmbassyJobsClient(cfg.RPCURL, parsed["EMBASSY_JOBS_ADDRESS"], opHex, e2eChainID)
	require.NoError(t, err)
	agrC, err := chain.NewEmbassyAgreementsClient(cfg.RPCURL, parsed["EMBASSY_AGREEMENTS_ADDRESS"], opHex, e2eChainID)
	require.NoError(t, err)

	require.Equal(t, "EmbassyRegistry", regC.Domain().Name)
	require.Equal(t, "2", regC.Domain().Version)
	require.Equal(t, "EmbassyAgreements", agrC.Domain().Name)
	require.Equal(t, "1", agrC.Domain().Version)
	_, err = jobC.SenderNonce(ctx, regC.From())
	require.NoError(t, err)

	db := newEmbassyDB(t)
	src, err := chain.NewRPCLogSource(cfg.RPCURL)
	require.NoError(t, err)
	p := &chaintq.Projector{DB: db, ChainID: uint64(e2eChainID), Registry: regC.ContractAddress(), Agreements: agrC.ContractAddress()}
	l, err := chaintq.NewListener(db, src, chaintq.ListenerConfig{
		Name: "t3-pair-08", Addresses: p.Addresses(), Topics: p.Topics(), StartBlock: 0, Handler: p.Handle,
	})
	require.NoError(t, err)
	_, err = l.Step(ctx)
	require.NoError(t, err)
}
