// Reads the chain settings: contract addresses and RPC for the local chain
// or Monad testnet.

package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/ethereum/go-ethereum/common"
)

// Chain selection for a node (F-CHN-08, R2 plan B):
//
//	EMBASSY_CHAIN           local | monad | "" (empty: only the explicit variables below)
//	                        local → chain id 31337, RPC http://hardhat:8545 (compose profile "chain")
//	                        monad → chain id 10143, RPC https://testnet-rpc.monad.xyz
//	MONAD_RPC_URL, MONAD_CHAIN_ID, EMBASSY_{REGISTRY,AGREEMENTS,JOBS}_ADDRESS,
//	EMBASSY_LISTENER_START_BLOCK   explicit values always win
//	EMBASSY_CONTRACTS_FILE  deployment artifact written by the local chain's deploy step
//	                        (/deployments/embassy-chain.json); fills missing addresses and
//	                        the start block. With EMBASSY_CHAIN=local the node waits for it up
//	                        to EMBASSY_CONTRACTS_WAIT (default 2m); without a chain choice a
//	                        missing file is ignored.
//
// A typo in EMBASSY_CHAIN, a MONAD_CHAIN_ID that contradicts it, or an
// artifact for another chain stops the node at start. A missing or unreadable
// artifact only leaves the addresses unset (chain features stay off, logged).

var chainPresets = map[string]struct {
	id  int64
	rpc string
}{
	"local": {31337, "http://hardhat:8545"},
	"monad": {10143, "https://testnet-rpc.monad.xyz"},
}

// contractsArtifact is embassy-chain.json (contracts/scripts/deploy-embassy-local.js).
type contractsArtifact struct {
	ChainID    int64             `json:"chainId"`
	StartBlock uint64            `json:"startBlock"`
	Contracts  map[string]string `json:"contracts"`
}

// errChainEnv is a configuration the node must not start with.
var errChainEnv = errors.New("chain configuration")

// resolveChainEnv returns the variables to set (only those not set
// explicitly). warn reports a soft failure (artifact missing or unreadable).
func resolveChainEnv(getenv func(string) string, readFile func(string) ([]byte, error), wait time.Duration,
	sleep func(time.Duration)) (set map[string]string, warn error, err error) {
	set = map[string]string{}
	get := func(k string) string { return strings.TrimSpace(getenv(k)) }
	chain := strings.ToLower(get("EMBASSY_CHAIN"))
	var chainID int64
	if chain != "" {
		p, ok := chainPresets[chain]
		if !ok {
			return nil, nil, fmt.Errorf("%w: EMBASSY_CHAIN=%q, want local or monad", errChainEnv, chain)
		}
		chainID = p.id
		if get("MONAD_RPC_URL") == "" {
			set["MONAD_RPC_URL"] = p.rpc
		}
	}
	if v := get("MONAD_CHAIN_ID"); v != "" {
		id, perr := strconv.ParseInt(v, 10, 64)
		if perr != nil || id <= 0 {
			return nil, nil, fmt.Errorf("%w: MONAD_CHAIN_ID must be a positive integer, got %q", errChainEnv, v)
		}
		if chainID != 0 && id != chainID {
			return nil, nil, fmt.Errorf("%w: EMBASSY_CHAIN=%s means chain id %d, but MONAD_CHAIN_ID=%d", errChainEnv, chain, chainID, id)
		}
		chainID = id
	} else if chainID != 0 {
		set["MONAD_CHAIN_ID"] = strconv.FormatInt(chainID, 10)
	}

	file := get("EMBASSY_CONTRACTS_FILE")
	if file == "" {
		return set, nil, nil
	}
	// Only the local chain publishes the artifact at start-up, so only then is
	// it worth waiting for; without a chain choice a missing file is normal.
	if chain != "local" {
		wait = 0
	}
	var raw []byte
	deadline := wait
	for {
		b, rerr := readFile(file)
		if rerr == nil {
			raw = b
			break
		}
		if errors.Is(rerr, fs.ErrNotExist) && chain == "" {
			return set, nil, nil
		}
		if !errors.Is(rerr, fs.ErrNotExist) || deadline <= 0 {
			return set, fmt.Errorf("contracts artifact %s: %v", file, rerr), nil
		}
		sleep(time.Second)
		deadline -= time.Second
	}
	var art contractsArtifact
	if jerr := json.Unmarshal(raw, &art); jerr != nil || art.ChainID == 0 || len(art.Contracts) == 0 {
		return set, fmt.Errorf("contracts artifact %s is not a deployment file (chainId + contracts)", file), nil
	}
	if chainID != 0 && art.ChainID != chainID {
		return nil, nil, fmt.Errorf("%w: %s is for chain %d, the node is on %d", errChainEnv, file, art.ChainID, chainID)
	}
	if chainID == 0 && get("MONAD_CHAIN_ID") == "" {
		set["MONAD_CHAIN_ID"] = strconv.FormatInt(art.ChainID, 10)
	}
	for env, name := range map[string]string{
		"EMBASSY_REGISTRY_ADDRESS":   "EmbassyRegistry",
		"EMBASSY_AGREEMENTS_ADDRESS": "EmbassyAgreements",
		"EMBASSY_JOBS_ADDRESS":       "EmbassyJobs",
	} {
		a := strings.TrimSpace(art.Contracts[name])
		if get(env) != "" || a == "" {
			continue
		}
		if !common.IsHexAddress(a) {
			return set, fmt.Errorf("contracts artifact %s: %s is not an address", file, name), nil
		}
		set[env] = a
	}
	if get("EMBASSY_LISTENER_START_BLOCK") == "" && art.StartBlock > 0 {
		set["EMBASSY_LISTENER_START_BLOCK"] = strconv.FormatUint(art.StartBlock, 10)
	}
	return set, nil, nil
}

// applyChainEnv resolves the chain selection once at start and exports the
// result, so every later read of these variables sees the same values.
func applyChainEnv() error {
	wait := 2 * time.Minute
	if d, err := time.ParseDuration(strings.TrimSpace(os.Getenv("EMBASSY_CONTRACTS_WAIT"))); err == nil && d >= 0 {
		wait = d
	}
	set, warn, err := resolveChainEnv(os.Getenv, os.ReadFile, wait, time.Sleep)
	if err != nil {
		return err
	}
	if warn != nil {
		log.Printf("embassy: %v — chain features stay off until it is fixed and the node restarts", warn)
	}
	for k, v := range set {
		if err := os.Setenv(k, v); err != nil {
			return err
		}
	}
	if len(set) > 0 {
		log.Printf("embassy: chain %q (chain id %s, rpc %s)", os.Getenv("EMBASSY_CHAIN"), os.Getenv("MONAD_CHAIN_ID"), redactURL(os.Getenv("MONAD_RPC_URL")))
	}
	return nil
}

// redactURL keeps scheme and host only (provider URLs often carry API keys).
func redactURL(u string) string {
	if i := strings.Index(u, "://"); i >= 0 {
		rest := u[i+3:]
		if j := strings.IndexAny(rest, "/?"); j >= 0 {
			rest = rest[:j]
		}
		if at := strings.LastIndex(rest, "@"); at >= 0 {
			rest = rest[at+1:]
		}
		return u[:i+3] + rest
	}
	return ""
}
