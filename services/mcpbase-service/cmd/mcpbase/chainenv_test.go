package main

import (
	"errors"
	"io/fs"
	"testing"
	"time"
)

func envOf(m map[string]string) func(string) string { return func(k string) string { return m[k] } }

const artifactLocal = `{"chainId":31337,"startBlock":1,"contracts":{"EmbassyRegistry":"0x5FbDB2315678afecb367f032d93F642f64180aa3","EmbassyAgreements":"0x9fE46736679d2D9a65F0992F2272dE9f3c7fa6e0","EmbassyJobs":"0xe7f1725E7734CE288F8367e1Bb143E90bb3F0512"}}`

func TestResolveChainEnv(t *testing.T) {
	noFile := func(string) ([]byte, error) { return nil, fs.ErrNotExist }
	file := func(b string) func(string) ([]byte, error) {
		return func(string) ([]byte, error) { return []byte(b), nil }
	}
	noSleep := func(time.Duration) {}
	cases := []struct {
		name     string
		env      map[string]string
		read     func(string) ([]byte, error)
		want     map[string]string
		wantErr  bool
		wantWarn bool
	}{
		{name: "nothing set changes nothing", env: map[string]string{}, read: noFile, want: map[string]string{}},
		{name: "local preset", env: map[string]string{"EMBASSY_CHAIN": "local"}, read: noFile,
			want: map[string]string{"MONAD_RPC_URL": "http://hardhat:8545", "MONAD_CHAIN_ID": "31337"}},
		{name: "monad preset keeps an explicit RPC", env: map[string]string{"EMBASSY_CHAIN": "Monad", "MONAD_RPC_URL": "https://rpc.example"}, read: noFile,
			want: map[string]string{"MONAD_CHAIN_ID": "10143"}},
		{name: "typo is refused", env: map[string]string{"EMBASSY_CHAIN": "mainnet"}, read: noFile, wantErr: true},
		{name: "chain id contradicting the preset is refused", env: map[string]string{"EMBASSY_CHAIN": "local", "MONAD_CHAIN_ID": "10143"}, read: noFile, wantErr: true},
		{name: "non-numeric chain id is refused", env: map[string]string{"MONAD_CHAIN_ID": "x"}, read: noFile, wantErr: true},
		{name: "artifact fills addresses and start block", env: map[string]string{"EMBASSY_CHAIN": "local", "EMBASSY_CONTRACTS_FILE": "/d/a.json",
			"EMBASSY_AGREEMENTS_ADDRESS": "0x0000000000000000000000000000000000000001"}, read: file(artifactLocal),
			want: map[string]string{"MONAD_RPC_URL": "http://hardhat:8545", "MONAD_CHAIN_ID": "31337",
				"EMBASSY_REGISTRY_ADDRESS": "0x5FbDB2315678afecb367f032d93F642f64180aa3", "EMBASSY_JOBS_ADDRESS": "0xe7f1725E7734CE288F8367e1Bb143E90bb3F0512",
				"EMBASSY_LISTENER_START_BLOCK": "1"}},
		{name: "artifact of another chain is refused", env: map[string]string{"EMBASSY_CHAIN": "monad", "EMBASSY_CONTRACTS_FILE": "/d/a.json"}, read: file(artifactLocal), wantErr: true},
		{name: "corrupt artifact only warns", env: map[string]string{"EMBASSY_CONTRACTS_FILE": "/d/a.json"}, read: file(`{not json`), want: map[string]string{}, wantWarn: true},
		{name: "missing artifact without a chain choice is ignored", env: map[string]string{"EMBASSY_CONTRACTS_FILE": "/d/a.json"}, read: noFile, want: map[string]string{}},
		{name: "missing artifact on the local chain warns after the wait", env: map[string]string{"EMBASSY_CHAIN": "local", "EMBASSY_CONTRACTS_FILE": "/d/a.json"}, read: noFile,
			want: map[string]string{"MONAD_RPC_URL": "http://hardhat:8545", "MONAD_CHAIN_ID": "31337"}, wantWarn: true},
		{name: "unreadable artifact warns", env: map[string]string{"EMBASSY_CONTRACTS_FILE": "/d/a.json"},
			read: func(string) ([]byte, error) { return nil, errors.New("permission denied") }, want: map[string]string{}, wantWarn: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			set, warn, err := resolveChainEnv(envOf(c.env), c.read, 3*time.Second, noSleep)
			if (err != nil) != c.wantErr {
				t.Fatalf("err = %v", err)
			}
			if c.wantErr {
				return
			}
			if (warn != nil) != c.wantWarn {
				t.Fatalf("warn = %v", warn)
			}
			if len(set) != len(c.want) {
				t.Fatalf("set = %v, want %v", set, c.want)
			}
			for k, v := range c.want {
				if set[k] != v {
					t.Fatalf("%s = %q, want %q (set %v)", k, set[k], v, set)
				}
			}
		})
	}
}

// The node waits for the artifact the local chain writes after deploying.
func TestResolveChainEnv_WaitsForArtifact(t *testing.T) {
	calls := 0
	read := func(string) ([]byte, error) {
		calls++
		if calls < 3 {
			return nil, fs.ErrNotExist
		}
		return []byte(artifactLocal), nil
	}
	set, warn, err := resolveChainEnv(envOf(map[string]string{"EMBASSY_CHAIN": "local", "EMBASSY_CONTRACTS_FILE": "/d/a.json"}), read, 10*time.Second, func(time.Duration) {})
	if err != nil || warn != nil || set["EMBASSY_REGISTRY_ADDRESS"] == "" || set["MONAD_CHAIN_ID"] != "31337" || calls != 3 {
		t.Fatalf("set=%v warn=%v err=%v calls=%d", set, warn, err, calls)
	}
}

func TestRedactURL(t *testing.T) {
	if got := redactURL("https://user:key@rpc.example.com/v1/abc?x=1"); got != "https://rpc.example.com" {
		t.Fatalf("got %q", got)
	}
}
