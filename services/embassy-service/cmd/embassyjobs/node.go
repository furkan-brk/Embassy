// Wires the node service: registry reads through RPC, registry writes
// through the chain-tq queue.

package main

import (
	"log"
	"math/big"

	"github.com/agenttale/embassy-service/embassyjobs"
	"github.com/agenttale/shared/pkg/chain"
	"github.com/agenttale/shared/pkg/chaintq"
	"github.com/agenttale/shared/pkg/config"
	"github.com/agenttale/shared/pkg/database"
	"github.com/agenttale/shared/pkg/eip712"
	"github.com/agenttale/shared/pkg/embassycrypto"
	"github.com/agenttale/shared/pkg/embassydb"
	"github.com/agenttale/shared/pkg/netguard"
	"github.com/ethereum/go-ethereum/common"
	"go.temporal.io/sdk/client"
)

func officerDecisions(node *embassyjobs.NodeService, self, jobs common.Address, chainID *big.Int) *embassyjobs.OfficerDecisions {
	reader, _ := node.Reader.(embassyjobs.OfficerReader)
	return &embassyjobs.OfficerDecisions{Registry: reader, Recipient: self, Domain: eip712.BlobDomain(chainID, jobs)}
}

// newNodeService wires the E9 #20 node registration service: key-less RPC
// reads (registry record, balance, gas price) and chain-tq writes through
// chaintq.RegistryWorkflow, which runs on this worker's own queue.
func newNodeService(cfg *config.Config, keys *embassyjobs.KeyringStore, kr *embassycrypto.Keyring, self common.Address, tc client.Client) *embassyjobs.NodeService {
	th, err := embassyjobs.ParseGasThresholds(cfg.EmbassyGasLowWei, cfg.EmbassyGasCriticalWei)
	if err != nil {
		log.Fatalf("embassyjobs: %v", err)
	}
	svc := &embassyjobs.NodeService{
		DB: database.DB, Keys: keys, Keyring: kr, Self: self, Gas: th, ChainID: big.NewInt(cfg.MonadChainID),
		Guard:       netguard.New(cfg.AllowedToolCIDRs),
		Writer:      chaintq.NewClient(tc, cfg.EmbassyJobsQueue, cfg.TemporalChainQueue),
		Checkpoints: embassydb.NewChainCheckpoints(database.DB),
	}
	if cfg.MonadRPCURL == "" {
		log.Print("[embassyjobs] MONAD_RPC_URL empty — node state, gas warning and key alarm unavailable; registry writes refused")
		return svc
	}
	r, err := chain.NewEmbassyNodeReader(cfg.MonadRPCURL, cfg.EmbassyRegistryAddress)
	if err != nil {
		log.Fatalf("embassyjobs: node reader: %v", err)
	}
	svc.Reader = r
	svc.RegistryPort = chain.RegistryPort{R: r}
	if cfg.EmbassyAgreementsAddress != "" {
		agrReader, err := chain.NewEmbassyAgreementsReader(cfg.MonadRPCURL, cfg.EmbassyAgreementsAddress)
		if err != nil {
			log.Fatalf("embassyjobs: agreements reader: %v", err)
		}
		checker, _ := chain.NewRPCLogSource(cfg.MonadRPCURL)
		anchorSvc, err := chaintq.NewAnchorPort(chaintq.AnchorPortConfig{
			DB:       database.DB,
			Reader:   agrReader,
			Temporal: chaintq.NewClient(tc, cfg.EmbassyJobsQueue, cfg.TemporalChainQueue),
			Checker:  checker,
		})
		if err != nil {
			log.Fatalf("embassyjobs: anchor port: %v", err)
		}
		svc.AnchorSvc = anchorSvc
	}
	return svc
}
