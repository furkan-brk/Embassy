package chaintq

import (
	"context"
	"errors"
	"math/big"
	"sync"
	"testing"

	"github.com/agenttale/shared/pkg/chain"
	"github.com/agenttale/shared/pkg/embassydb"
	"github.com/agenttale/shared/pkg/models"
	"github.com/agenttale/shared/testutil"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

var (
	jobsAddr  = common.HexToAddress("0x00000000000000000000000000000000000000e1")
	otherAddr = common.HexToAddress("0x00000000000000000000000000000000000000e2")
	selfAddr  = common.HexToAddress("0x00000000000000000000000000000000000000a1")
	peerAddr  = common.HexToAddress("0x00000000000000000000000000000000000000b2")
)

// scriptedChain is a LogSource over a fixed log set, recording every query so
// tests can assert the window size and that nothing past finalized is read.
type scriptedChain struct {
	mu        sync.Mutex
	finalized uint64
	logs      []types.Log
	queries   [][2]uint64
	failNext  error
}

func (s *scriptedChain) FinalizedBlock(context.Context) (uint64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.finalized, nil
}

func (s *scriptedChain) FilterLogs(_ context.Context, from, to uint64, _ []common.Address, _ []common.Hash) ([]types.Log, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.queries = append(s.queries, [2]uint64{from, to})
	if s.failNext != nil {
		err := s.failNext
		s.failNext = nil
		return nil, err
	}
	var out []types.Log
	for _, l := range s.logs {
		if l.BlockNumber >= from && l.BlockNumber <= to {
			out = append(out, l)
		}
	}
	return out, nil
}

func word(b ...byte) []byte {
	w := make([]byte, 32)
	copy(w[32-len(b):], b)
	return w
}

func cat(parts ...[]byte) []byte {
	var out []byte
	for _, p := range parts {
		out = append(out, p...)
	}
	return out
}

func addrTopic(a common.Address) common.Hash { return common.BytesToHash(a.Bytes()) }
func idTopic(id int64) common.Hash           { return common.BigToHash(big.NewInt(id)) }

func logAt(block uint64, idx uint, tx byte, topics []common.Hash, data []byte) types.Log {
	return types.Log{
		Address: jobsAddr, Topics: topics, Data: data,
		BlockNumber: block, Index: idx, TxHash: common.BytesToHash([]byte{tx}),
	}
}

// jobCompletedLog builds a well-formed JobCompleted(id, from, to, hash, blobId, size, ok).
func jobCompletedLog(block uint64, idx uint, tx byte, id int64, from, to common.Address, ok bool) types.Log {
	flag := byte(0)
	if ok {
		flag = 1
	}
	data := cat(word(0x11), word(0x22), word(7), word(flag))
	return logAt(block, idx, tx, []common.Hash{chain.TopicJobCompleted, idTopic(id), addrTopic(from), addrTopic(to)}, data)
}

// jobCreatedLog builds a well-formed JobCreated(id, from, to, linkV, keyV, hash, blobId, size).
func jobCreatedLog(block uint64, idx uint, tx byte, id int64, from, to common.Address) types.Log {
	data := cat(word(1), word(1), word(0x33), word(0x44), word(9))
	return logAt(block, idx, tx, []common.Hash{chain.TopicJobCreated, idTopic(id), addrTopic(from), addrTopic(to)}, data)
}

func newListener(t *testing.T, db *gorm.DB, src *scriptedChain, start uint64, h LogHandler) *Listener {
	t.Helper()
	l, err := NewListener(db, src, ListenerConfig{
		Name: "t", Addresses: []common.Address{jobsAddr},
		Topics:     []common.Hash{chain.TopicJobCompleted, chain.TopicJobCreated},
		StartBlock: start, Handler: h,
	})
	require.NoError(t, err)
	return l
}

func TestListener_CatchesUpInWindowsAndDeliversInOrder(t *testing.T) {
	src := &scriptedChain{finalized: 250, logs: []types.Log{
		jobCompletedLog(205, 1, 3, 3, selfAddr, peerAddr, true),
		jobCompletedLog(5, 0, 1, 1, selfAddr, peerAddr, true),
		jobCompletedLog(150, 2, 2, 2, selfAddr, peerAddr, false),
	}}
	var got []uint64
	l := newListener(t, testutil.NewTestDB(t), src, 1, func(_ context.Context, lg types.Log) error {
		got = append(got, lg.BlockNumber)
		return nil
	})
	for i := 0; i < 3; i++ {
		advanced, err := l.Step(t.Context())
		require.NoError(t, err)
		require.True(t, advanced)
	}
	advanced, err := l.Step(t.Context())
	require.NoError(t, err)
	require.False(t, advanced, "caught up: nothing past finalized")

	require.Equal(t, []uint64{5, 150, 205}, got)
	require.Equal(t, [][2]uint64{{1, 100}, {101, 200}, {201, 250}}, src.queries, "100-block windows, never past finalized")
	next, err := l.nextBlock()
	require.NoError(t, err)
	require.EqualValues(t, 251, next)
}

func TestListener_NeverReadsPastFinalized(t *testing.T) {
	src := &scriptedChain{finalized: 5}
	l := newListener(t, testutil.NewTestDB(t), src, 10, func(context.Context, types.Log) error { return nil })
	advanced, err := l.Step(t.Context())
	require.NoError(t, err)
	require.False(t, advanced)
	require.Empty(t, src.queries)
}

func TestListener_HandlerFailureHoldsCheckpointAndReplayIsDeduped(t *testing.T) {
	db := testutil.NewTestDB(t)
	src := &scriptedChain{finalized: 50, logs: []types.Log{
		jobCompletedLog(10, 0, 1, 1, selfAddr, peerAddr, true),
		jobCompletedLog(20, 0, 2, 2, selfAddr, peerAddr, true),
	}}
	calls := map[uint64]int{}
	failSecond := true
	h := func(_ context.Context, lg types.Log) error {
		calls[lg.BlockNumber]++
		if lg.BlockNumber == 20 && failSecond {
			return errors.New("temporal down")
		}
		return nil
	}

	l := newListener(t, db, src, 1, h)
	_, err := l.Step(t.Context())
	require.Error(t, err)
	next, _ := l.nextBlock()
	require.EqualValues(t, 1, next, "checkpoint must not move past an unhandled log")

	// "Restart": a fresh Listener over the same database.
	failSecond = false
	l2 := newListener(t, db, src, 1, h)
	advanced, err := l2.Step(t.Context())
	require.NoError(t, err)
	require.True(t, advanced)

	require.Equal(t, 1, calls[10], "log 10 was handled before the crash — not delivered twice")
	require.Equal(t, 2, calls[20], "log 20 failed once and was retried")
	next, _ = l2.nextBlock()
	require.EqualValues(t, 51, next)
}

func TestListener_RPCErrorIsRetriedWithoutLosingPlace(t *testing.T) {
	src := &scriptedChain{finalized: 10, failNext: errors.New("rpc 503"),
		logs: []types.Log{jobCompletedLog(4, 0, 1, 1, selfAddr, peerAddr, true)}}
	n := 0
	l := newListener(t, testutil.NewTestDB(t), src, 1, func(context.Context, types.Log) error { n++; return nil })
	_, err := l.Step(t.Context())
	require.Error(t, err)
	_, err = l.Step(t.Context())
	require.NoError(t, err)
	require.Equal(t, 1, n)
}

func TestListener_IgnoresForeignContractAndRemovedLogs(t *testing.T) {
	foreign := jobCompletedLog(3, 0, 1, 1, selfAddr, peerAddr, true)
	foreign.Address = otherAddr
	removed := jobCompletedLog(4, 0, 2, 2, selfAddr, peerAddr, true)
	removed.Removed = true
	good := jobCompletedLog(5, 0, 3, 3, selfAddr, peerAddr, true)
	src := &scriptedChain{finalized: 10, logs: []types.Log{foreign, removed, good}}

	db := testutil.NewTestDB(t)
	var got []uint64
	l := newListener(t, db, src, 1, func(_ context.Context, lg types.Log) error {
		got = append(got, lg.BlockNumber)
		return nil
	})
	_, err := l.Step(t.Context())
	require.NoError(t, err)
	require.Equal(t, []uint64{5}, got)

	var seen int64
	require.NoError(t, db.Model(&models.ChainEventSeen{}).Count(&seen).Error)
	require.EqualValues(t, 1, seen, "only the accepted log is recorded")
}

func TestNewListener_Validation(t *testing.T) {
	db := testutil.NewTestDB(t)
	ok := ListenerConfig{
		Name: "n", Addresses: []common.Address{jobsAddr}, Topics: []common.Hash{chain.TopicJobCreated},
		Handler: func(context.Context, types.Log) error { return nil },
	}
	_, err := NewListener(db, &scriptedChain{}, ok)
	require.NoError(t, err)
	for name, mut := range map[string]func(*ListenerConfig){
		"no name":     func(c *ListenerConfig) { c.Name = "" },
		"no address":  func(c *ListenerConfig) { c.Addresses = nil },
		"no topic":    func(c *ListenerConfig) { c.Topics = nil },
		"nil handler": func(c *ListenerConfig) { c.Handler = nil },
	} {
		c := ok
		mut(&c)
		_, err := NewListener(db, &scriptedChain{}, c)
		require.Error(t, err, name)
	}
}

func TestListener_ForwardsIChainCheckpoints(t *testing.T) {
	for name, db := range projectionDBs(t) {
		t.Run(name, func(t *testing.T) {
			require.NoError(t, db.AutoMigrate(&models.ChainCheckpoint{}, &models.ChainEventSeen{}))
			cp := embassydb.NewChainCheckpoints(db)
			src := &scriptedChain{finalized: 150}
			l, err := NewListener(db, src, ListenerConfig{
				Name:        "cp-forward",
				Addresses:   []common.Address{jobsAddr},
				Topics:      []common.Hash{chain.TopicJobCompleted},
				StartBlock:  1,
				Handler:     func(context.Context, types.Log) error { return nil },
				ChainID:     10143,
				Checkpoints: cp,
			})
			require.NoError(t, err)

			moved, err := l.Step(t.Context())
			require.NoError(t, err)
			require.True(t, moved)
			last, err := cp.LastFinalized(t.Context(), 10143)
			require.NoError(t, err)
			require.Equal(t, uint64(100), last)

			moved, err = l.Step(t.Context())
			require.NoError(t, err)
			require.True(t, moved)
			last, err = cp.LastFinalized(t.Context(), 10143)
			require.NoError(t, err)
			require.Equal(t, uint64(150), last)
		})
	}
}
