package chaintq

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/agenttale/shared/pkg/chain"
	"github.com/agenttale/shared/pkg/embassyports"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/stretchr/testify/require"
)

// jobsRPC is the smallest JSON-RPC node an EmbassyJobsClient write needs:
// it accepts every transaction, mines it at once (status 1, no logs) and
// records the calldata.
type jobsRPC struct {
	mu   sync.Mutex
	sent [][]byte
}

func (f *jobsRPC) handler(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ID     json.RawMessage   `json:"id"`
		Method string            `json:"method"`
		Params []json.RawMessage `json:"params"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)
	reply := func(result string) { fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"result":%s}`, req.ID, result) }
	switch req.Method {
	case "eth_chainId":
		reply(`"0x279f"`)
	case "eth_getTransactionCount":
		reply(`"0x0"`)
	case "eth_gasPrice":
		reply(`"0x3b9aca00"`)
	case "eth_call":
		reply(`"0x"`)
	case "eth_estimateGas":
		reply(`null`)
	case "eth_sendRawTransaction":
		var raw string
		_ = json.Unmarshal(req.Params[0], &raw)
		var tx types.Transaction
		if b, err := hexutil.Decode(raw); err == nil && tx.UnmarshalBinary(b) == nil {
			f.mu.Lock()
			f.sent = append(f.sent, tx.Data())
			f.mu.Unlock()
		}
		reply(`"0x00000000000000000000000000000000000000000000000000000000000000aa"`)
	case "eth_getTransactionReceipt":
		reply(`{"status":"0x1","transactionHash":"0x00000000000000000000000000000000000000000000000000000000000000aa","blockNumber":"0x1","blockHash":"0x0000000000000000000000000000000000000000000000000000000000000002","transactionIndex":"0x0","cumulativeGasUsed":"0x5208","gasUsed":"0x5208","logs":[],"logsBloom":"0x` + strings.Repeat("00", 256) + `","type":"0x0","contractAddress":null,"effectiveGasPrice":"0x3b9aca00"}`)
	default:
		reply(`null`)
	}
}

func (f *jobsRPC) last() []byte {
	f.mu.Lock()
	defer f.mu.Unlock()
	if len(f.sent) == 0 {
		return nil
	}
	return f.sent[len(f.sent)-1]
}

func newJobsClient(t *testing.T) (*chain.EmbassyJobsClient, *jobsRPC) {
	t.Helper()
	f := &jobsRPC{}
	srv := httptest.NewServer(http.HandlerFunc(f.handler))
	t.Cleanup(srv.Close)
	key, err := crypto.GenerateKey()
	require.NoError(t, err)
	c, err := chain.NewEmbassyJobsClient(srv.URL, "0x00000000000000000000000000000000000000e2",
		hex.EncodeToString(crypto.FromECDSA(key)), 10143)
	require.NoError(t, err)
	return c, f
}

func selector(sig string) string { return hex.EncodeToString(crypto.Keccak256([]byte(sig))[:4]) }

// Every link/job op reaches its own EmbassyJobs function.
func TestSendJobs_EachOpCallsItsContractFunction(t *testing.T) {
	c, rpc := newJobsClient(t)
	ctx := context.Background()
	h := "0x" + strings.Repeat("11", 32)
	peer, other := nodeB.Hex(), common.HexToAddress("0x00000000000000000000000000000000000000c3").Hex()
	cases := []struct {
		in  JobsWriteInput
		sig string
	}{
		{JobsWriteInput{Op: JobsOpLinkPropose, Peer: peer, ScopeHash: h}, "proposeLink(address,bytes32)"},
		{JobsWriteInput{Op: JobsOpLinkAccept, Peer: peer, ScopeHash: h}, "acceptLink(address,bytes32)"},
		{JobsWriteInput{Op: JobsOpLinkCounter, Peer: peer, ScopeHash: h}, "counterLink(address,bytes32)"},
		{JobsWriteInput{Op: JobsOpLinkAcceptCounter, Peer: peer, ScopeHash: h}, "acceptCounter(address,bytes32)"},
		{JobsWriteInput{Op: JobsOpLinkGrant, Peer: peer}, "setGrant(address,bytes32)"},
		{JobsWriteInput{Op: JobsOpLinkReject, From: peer, To: other}, "rejectLink(address,address)"},
		{JobsWriteInput{Op: JobsOpLinkRevoke, From: peer, To: other}, "revokeLink(address,address)"},
		{JobsWriteInput{Op: JobsOpJobCreate, Peer: peer, ToKeyVersion: 2, PayloadHash: h, PayloadBlobID: h, PayloadSize: 9},
			"createJob(address,uint32,bytes32,bytes32,uint32)"},
		{JobsWriteInput{Op: JobsOpJobAccept, JobID: "7"}, "acceptJob(uint256)"},
		{JobsWriteInput{Op: JobsOpJobReject, JobID: "7", ReasonCode: 5}, "rejectJob(uint256,uint8)"},
		{JobsWriteInput{Op: JobsOpJobCancel, JobID: "7"}, "cancelJob(uint256)"},
		{JobsWriteInput{Op: JobsOpJobComplete, JobID: "7", ResultHash: h, ResultBlobID: h, ResultSize: 3, OK: true},
			"completeJob(uint256,bytes32,bytes32,uint32,bool)"},
	}
	for _, tc := range cases {
		t.Run(tc.in.Op, func(t *testing.T) {
			tx, err := sendJobs(ctx, c, tc.in)
			require.NoError(t, err)
			require.NotEmpty(t, tx)
			require.Equal(t, selector(tc.sig), hex.EncodeToString(rpc.last()[:4]))
		})
	}
}

// Bad input is refused before anything is signed.
func TestSendJobs_RefusesBadInputWithoutSending(t *testing.T) {
	c, rpc := newJobsClient(t)
	ctx := context.Background()
	for name, in := range map[string]JobsWriteInput{
		"scope hash":      {Op: JobsOpLinkPropose, Peer: nodeB.Hex(), ScopeHash: "0x12"},
		"peer":            {Op: JobsOpLinkPropose, Peer: "nobody"},
		"from":            {Op: JobsOpLinkReject, From: "x", To: nodeB.Hex()},
		"to":              {Op: JobsOpLinkRevoke, From: nodeB.Hex(), To: "y"},
		"job id":          {Op: JobsOpJobAccept, JobID: "seven"},
		"payload hash":    {Op: JobsOpJobCreate, Peer: nodeB.Hex(), PayloadHash: "0x1"},
		"payload blob id": {Op: JobsOpJobCreate, Peer: nodeB.Hex(), PayloadHash: "0x" + strings.Repeat("22", 32), PayloadBlobID: ""},
		"create peer":     {Op: JobsOpJobCreate, Peer: ""},
		"result hash":     {Op: JobsOpJobComplete, JobID: "1", ResultHash: "zz"},
		"result blob id":  {Op: JobsOpJobComplete, JobID: "1", ResultHash: "0x" + strings.Repeat("33", 32), ResultBlobID: "0x"},
		"unknown op":      {Op: "link.dance"},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := sendJobs(ctx, c, in)
			require.Error(t, err)
		})
	}
	require.Nil(t, rpc.last(), "nothing was sent")
}

// Through the queue: SetJobs late-binds the client and the task finishes
// "confirmed" with the transaction hash.
func TestAnchorPort_SendsQueuedLinkWrite(t *testing.T) {
	for name, db := range projectionDBs(t) {
		t.Run(name, func(t *testing.T) {
			ctx := context.Background()
			c, rpc := newJobsClient(t)
			port, err := NewAnchorPort(AnchorPortConfig{DB: db,
				Jobs: func() (*chain.EmbassyJobsClient, error) { return nil, fmt.Errorf("contract address not known yet") }})
			require.NoError(t, err)
			defer port.Close()
			port.SetJobs(func() (*chain.EmbassyJobsClient, error) { return c, nil })

			id, err := port.SubmitLinkOrJob(ctx, JobsWriteInput{Op: JobsOpLinkPropose, Peer: nodeB.Hex(),
				ScopeHash: "0x" + strings.Repeat("44", 32)}, "propose-send")
			require.NoError(t, err)
			var task embassyports.ChainTask
			require.Eventually(t, func() bool {
				task, err = port.TaskStatus(ctx, id)
				return err == nil && (task.Status == "confirmed" || task.Status == "failed")
			}, 15*time.Second, 20*time.Millisecond)
			require.Equal(t, "confirmed", task.Status, task.Error)
			require.Equal(t, selector("proposeLink(address,bytes32)"), hex.EncodeToString(rpc.last()[:4]))
		})
	}
}
