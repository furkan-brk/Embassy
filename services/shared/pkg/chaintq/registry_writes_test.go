package chaintq

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/agenttale/shared/pkg/chain"
	"github.com/ethereum/go-ethereum/common"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"go.temporal.io/sdk/activity"
	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/converter"
	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/testsuite"
)

type fakeRegistry struct {
	from    common.Address
	node    chain.EmbassyNode
	hash    string
	err     error
	calls   []string
	gotKey  [32]byte
	gotComp bool
	gotEP   string
	gotName string
	nodeErr error

	gotAuth    chain.OwnerAuth
	gotOfficer common.Address
	gotActive  bool
	gotNode    common.Address
}

var testOwnerSig = "0x" + strings.Repeat("11", 64) + "1b"

func (f *fakeRegistry) Register(_ context.Context, k [32]byte, ep, name string, auth chain.OwnerAuth) (string, error) {
	f.calls = append(f.calls, "register")
	f.gotKey, f.gotEP, f.gotName, f.gotAuth = k, ep, name, auth
	return f.hash, f.err
}
func (f *fakeRegistry) SetOfficer(_ context.Context, officer common.Address, active bool, auth chain.OwnerAuth) (string, error) {
	f.calls = append(f.calls, "setOfficer")
	f.gotOfficer, f.gotActive, f.gotAuth = officer, active, auth
	return f.hash, f.err
}
func (f *fakeRegistry) FreezeNode(_ context.Context, node common.Address, auth chain.OwnerAuth) (string, error) {
	f.calls = append(f.calls, "freezeNode")
	f.gotNode, f.gotAuth = node, auth
	return f.hash, f.err
}
func (f *fakeRegistry) RotateKey(_ context.Context, k [32]byte, c bool) (string, error) {
	f.calls = append(f.calls, "rotateKey")
	f.gotKey, f.gotComp = k, c
	return f.hash, f.err
}
func (f *fakeRegistry) UpdateEndpoint(_ context.Context, ep string) (string, error) {
	f.calls = append(f.calls, "updateEndpoint")
	f.gotEP = ep
	return f.hash, f.err
}
func (f *fakeRegistry) UpdateDisplayName(_ context.Context, n string) (string, error) {
	f.calls = append(f.calls, "updateDisplayName")
	f.gotName = n
	return f.hash, f.err
}
func (f *fakeRegistry) Deregister(context.Context) (string, error) {
	f.calls = append(f.calls, "deregister")
	return f.hash, f.err
}
func (f *fakeRegistry) Node(context.Context, common.Address) (chain.EmbassyNode, error) {
	return f.node, f.nodeErr
}
func (f *fakeRegistry) From() common.Address { return f.from }

func TestRegistryActivities_NotConfigured(t *testing.T) {
	a := &Activities{}
	_, err := a.RegistryRegister(context.Background(), RegistryWriteInput{EncPubKey: hex32a})
	typ, _ := appErrType(t, err)
	require.Equal(t, ErrTypeNotConfigured, typ)
	_, err = a.RegistrySelf(context.Background(), RegistrySelfInput{})
	typ, _ = appErrType(t, err)
	require.Equal(t, ErrTypeNotConfigured, typ)
}

func TestRegistryActivities_HappyPathPassesValues(t *testing.T) {
	f := &fakeRegistry{hash: "0xaa"}
	a := &Activities{Registry: f}
	ctx := context.Background()

	owner := "0x00000000000000000000000000000000000000Aa"
	res, err := a.RegistryRegister(ctx, RegistryWriteInput{EncPubKey: "0x" + hex32a, BlobEndpoint: "https://n.example", DisplayName: "Acme",
		Owner: owner, OwnerDeadline: "1700000000", OwnerSig: testOwnerSig})
	require.NoError(t, err)
	require.Equal(t, "0xaa", res.TxHash)
	require.Equal(t, byte(0xab), f.gotKey[0])
	require.Equal(t, "https://n.example", f.gotEP)
	require.Equal(t, "Acme", f.gotName)
	require.Equal(t, common.HexToAddress(owner), f.gotAuth.Owner)
	require.Equal(t, int64(1700000000), f.gotAuth.Deadline.Int64())
	require.Len(t, f.gotAuth.Signature, 65)

	_, err = a.RegistryRotateKey(ctx, RegistryWriteInput{EncPubKey: hex32a, Compromised: true})
	require.NoError(t, err)
	require.True(t, f.gotComp)
	_, err = a.RegistryUpdateEndpoint(ctx, RegistryWriteInput{BlobEndpoint: "https://m.example"})
	require.NoError(t, err)
	_, err = a.RegistryUpdateDisplayName(ctx, RegistryWriteInput{DisplayName: "B"})
	require.NoError(t, err)
	_, err = a.RegistryDeregister(ctx, RegistryWriteInput{})
	require.NoError(t, err)
	_, err = a.RegistrySetOfficer(ctx, RegistryWriteInput{Officer: owner, Active: true, OwnerDeadline: "5", OwnerSig: testOwnerSig})
	require.NoError(t, err)
	require.Equal(t, common.HexToAddress(owner), f.gotOfficer)
	require.True(t, f.gotActive)
	_, err = a.RegistryFreezeNode(ctx, RegistryWriteInput{Node: owner, OwnerDeadline: "5", OwnerSig: testOwnerSig})
	require.NoError(t, err)
	require.Equal(t, common.HexToAddress(owner), f.gotNode)
	require.Equal(t, []string{"register", "rotateKey", "updateEndpoint", "updateDisplayName", "deregister", "setOfficer", "freezeNode"}, f.calls)
}

func TestRegistryActivities_BadKeyNeverSent(t *testing.T) {
	f := &fakeRegistry{}
	a := &Activities{Registry: f}
	_, err := a.RegistryRegister(context.Background(), RegistryWriteInput{EncPubKey: "0x12"})
	typ, _ := appErrType(t, err)
	require.Equal(t, ErrTypeEmbassyRegistryBadInput, typ)
	// Owner signature fields are parsed before anything is sent.
	for name, in := range map[string]RegistryWriteInput{
		"no owner":     {EncPubKey: hex32a, OwnerDeadline: "1", OwnerSig: testOwnerSig},
		"bad deadline": {EncPubKey: hex32a, Owner: "0x00000000000000000000000000000000000000aa", OwnerDeadline: "soon", OwnerSig: testOwnerSig},
		"short sig":    {EncPubKey: hex32a, Owner: "0x00000000000000000000000000000000000000aa", OwnerDeadline: "1", OwnerSig: "0x1234"},
	} {
		_, err = a.RegistryRegister(context.Background(), in)
		typ, _ = appErrType(t, err)
		require.Equal(t, ErrTypeEmbassyOwnerSignature, typ, name)
	}
	_, err = a.RegistrySetOfficer(context.Background(), RegistryWriteInput{Officer: "nope", OwnerDeadline: "1", OwnerSig: testOwnerSig})
	typ, _ = appErrType(t, err)
	require.Equal(t, ErrTypeEmbassyRegistryBadInput, typ)
	require.Empty(t, f.calls)
}

func TestRegistryActivities_TypedOutcomes(t *testing.T) {
	cases := []struct {
		err  error
		want string
	}{
		{errors.New("chain: send tx: insufficient funds for gas * price + value"), ErrTypeInsufficientFunds},
		{fmt.Errorf("chain: register simulation: %w", chain.ErrNodeAlreadyActive), ErrTypeEmbassyNodeAlreadyActive},
		{fmt.Errorf("chain: rotateKey simulation: %w", chain.ErrNodeNotActive), ErrTypeEmbassyNodeInactive},
		{fmt.Errorf("chain: x: %w", chain.ErrInvalidEndpoint), ErrTypeEmbassyRegistryBadInput},
		{fmt.Errorf("chain: x: %w", chain.ErrInvalidDisplayName), ErrTypeEmbassyRegistryBadInput},
		{fmt.Errorf("chain: register simulation: %w", chain.ErrPaused), ErrTypeEmbassyPaused},
		{errors.New("reverted"), ErrTypeTxFailed},
	}
	for _, c := range cases {
		a := &Activities{Registry: &fakeRegistry{err: c.err}}
		_, err := a.RegistryDeregister(context.Background(), RegistryWriteInput{})
		typ, _ := appErrType(t, err)
		require.Equal(t, c.want, typ, "for %v", c.err)
	}
}

func TestRegistryActivities_AmbiguousAndPending(t *testing.T) {
	h := common.HexToHash("0x01")
	a := &Activities{Registry: &fakeRegistry{err: &chain.ErrSendAmbiguous{TxHash: h, Err: errors.New("eof")}}}
	_, err := a.RegistryDeregister(context.Background(), RegistryWriteInput{})
	typ, hash := appErrType(t, err)
	require.Equal(t, ErrTypeSendAmbiguous, typ)
	require.Equal(t, h.Hex(), hash)

	a = &Activities{Registry: &fakeRegistry{hash: "0x02", err: chain.ErrReceiptTimeout}}
	res, err := a.RegistryDeregister(context.Background(), RegistryWriteInput{})
	require.NoError(t, err)
	require.True(t, res.Pending)
	require.Equal(t, "0x02", res.TxHash)
}

func TestRegistrySelf_ReturnsSignerRecord(t *testing.T) {
	from := common.HexToAddress(goodAddr)
	f := &fakeRegistry{from: from, node: chain.EmbassyNode{KeyVersion: 3, Active: true, DisplayName: "Acme", BlobEndpoint: "https://n"}}
	info, err := (&Activities{Registry: f}).RegistrySelf(context.Background(), RegistrySelfInput{})
	require.NoError(t, err)
	require.Equal(t, from.Hex(), info.Signer)
	require.Equal(t, uint32(3), info.KeyVersion)
	require.True(t, info.Active)
	require.Equal(t, "Acme", info.DisplayName)
}

func newRegistryEnv() (*testsuite.TestWorkflowEnvironment, *[]string) {
	ts := &testsuite.WorkflowTestSuite{}
	env := ts.NewTestWorkflowEnvironment()
	env.RegisterWorkflow(RegistryWorkflow)
	env.RegisterActivity(&Activities{})
	queues := &[]string{}
	env.SetOnActivityStartedListener(func(info *activity.Info, _ context.Context, _ converter.EncodedValues) {
		*queues = append(*queues, info.ActivityType.Name+"@"+info.TaskQueue)
	})
	return env, queues
}

func TestRegistryWorkflow_ReadThenOneWriteOnChainQueue(t *testing.T) {
	env, queues := newRegistryEnv()
	a := &Activities{}
	in := RegistryWriteInput{Op: RegistryOpRotateKey, EncPubKey: hex32a, ExpectSigner: goodAddr, ChainQueue: "chain-tq"}
	env.OnActivity(a.RegistrySelf, mock.Anything, mock.Anything).Return(RegistrySelfInfo{Signer: common.HexToAddress(goodAddr).Hex()}, nil).Once()
	env.OnActivity(a.RegistryRotateKey, mock.Anything, in).Return(TxResult{TxHash: "0x9"}, nil).Once()

	env.ExecuteWorkflow(RegistryWorkflow, in)

	require.NoError(t, env.GetWorkflowError())
	var res RegistryWriteResult
	require.NoError(t, env.GetWorkflowResult(&res))
	require.Equal(t, "0x9", res.TxHash)
	require.Equal(t, []string{"RegistrySelf@chain-tq", "RegistryRotateKey@chain-tq"}, *queues)
}

// A failed registry write is not retried (a resent register after a mined one
// costs gas for a NodeAlreadyActive revert).
func TestRegistryWorkflow_WriteFailureNotRetried(t *testing.T) {
	env, _ := newRegistryEnv()
	a := &Activities{}
	env.OnActivity(a.RegistrySelf, mock.Anything, mock.Anything).Return(RegistrySelfInfo{Signer: goodAddr}, nil)
	env.OnActivity(a.RegistryRegister, mock.Anything, mock.Anything).Return(TxResult{}, errors.New("rpc hiccup")).Once()
	env.ExecuteWorkflow(RegistryWorkflow, RegistryWriteInput{Op: RegistryOpRegister})
	require.Error(t, env.GetWorkflowError())
	env.AssertNumberOfCalls(t, "RegistryRegister", 1)
}

func TestRegistryWorkflow_SignerMismatchSendsNothing(t *testing.T) {
	env, _ := newRegistryEnv()
	a := &Activities{}
	env.OnActivity(a.RegistrySelf, mock.Anything, mock.Anything).Return(RegistrySelfInfo{Signer: "0x0000000000000000000000000000000000000001"}, nil)
	env.ExecuteWorkflow(RegistryWorkflow, RegistryWriteInput{Op: RegistryOpRegister, ExpectSigner: goodAddr})
	err := env.GetWorkflowError()
	require.Error(t, err)
	var app *temporal.ApplicationError
	require.True(t, errors.As(err, &app))
	require.Equal(t, ErrTypeEmbassySignerMismatch, app.Type())
	env.AssertNumberOfCalls(t, "RegistryRegister", 0)
}

func TestRegistryWorkflow_UnknownOp(t *testing.T) {
	env, _ := newRegistryEnv()
	a := &Activities{}
	env.OnActivity(a.RegistrySelf, mock.Anything, mock.Anything).Return(RegistrySelfInfo{Signer: goodAddr}, nil)
	env.ExecuteWorkflow(RegistryWorkflow, RegistryWriteInput{Op: "selfdestruct"})
	require.Error(t, env.GetWorkflowError())
}

type regRun struct {
	client.WorkflowRun
	res RegistryWriteResult
	err error
}

func (r regRun) Get(_ context.Context, out interface{}) error {
	if r.err != nil {
		return r.err
	}
	*(out.(*RegistryWriteResult)) = r.res
	return nil
}

type regStarter struct {
	run     regRun
	gotOpts client.StartWorkflowOptions
	gotIn   RegistryWriteInput
}

func (s *regStarter) ExecuteWorkflow(_ context.Context, o client.StartWorkflowOptions, _ interface{}, args ...interface{}) (client.WorkflowRun, error) {
	s.gotOpts = o
	s.gotIn = args[0].(RegistryWriteInput)
	return s.run, nil
}

func TestClientRegistryWrite_QueuesAndTypedError(t *testing.T) {
	st := &regStarter{run: regRun{res: RegistryWriteResult{TxHash: "0x5", Signer: goodAddr}}}
	c := &Client{Temporal: st, PlatformQueue: "embassy-jobs-tq", ChainQueue: "chain-tq"}
	res, err := c.RegistryWrite(context.Background(), RegistryWriteInput{Op: RegistryOpDeregister})
	require.NoError(t, err)
	require.Equal(t, "0x5", res.TxHash)
	require.Equal(t, "embassy-jobs-tq", st.gotOpts.TaskQueue)
	require.Equal(t, "chain-tq", st.gotIn.ChainQueue)
	require.Contains(t, st.gotOpts.ID, "embassy-registry-deregister-")

	st.run = regRun{err: temporal.NewNonRetryableApplicationError("no money", ErrTypeInsufficientFunds, nil, "")}
	_, err = c.RegistryWrite(context.Background(), RegistryWriteInput{Op: RegistryOpRegister})
	var re *RegistryError
	require.True(t, errors.As(err, &re))
	require.Equal(t, ErrTypeInsufficientFunds, re.Type)

	var nilClient *Client
	_, err = nilClient.RegistryWrite(context.Background(), RegistryWriteInput{})
	require.Error(t, err)
}
