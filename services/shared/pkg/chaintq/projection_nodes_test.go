package chaintq

import (
	"context"
	"testing"

	"github.com/agenttale/shared/pkg/chain"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/stretchr/testify/require"
)

const nodeEventsABI = `[
 {"type":"event","name":"NodeRegistered","inputs":[{"type":"address","name":"node","indexed":true},{"type":"bytes32","name":"encPubKey"},{"type":"uint32","name":"keyVersion"},{"type":"string","name":"blobEndpoint"},{"type":"string","name":"displayName"}]},
 {"type":"event","name":"NodeKeyRotated","inputs":[{"type":"address","name":"node","indexed":true},{"type":"bytes32","name":"encPubKey"},{"type":"uint32","name":"keyVersion"},{"type":"bool","name":"compromised"}]},
 {"type":"event","name":"NodeUpdated","inputs":[{"type":"address","name":"node","indexed":true},{"type":"string","name":"blobEndpoint"},{"type":"string","name":"displayName"}]},
 {"type":"event","name":"NodeDeregistered","inputs":[{"type":"address","name":"node","indexed":true}]}
]`

type dirRow struct {
	EncPubKey    string `gorm:"column:enc_pub_key"`
	KeyVersion   int    `gorm:"column:key_version"`
	Compromised  bool   `gorm:"column:compromised"`
	BlobEndpoint string `gorm:"column:blob_endpoint"`
	DisplayName  string `gorm:"column:display_name"`
	Active       bool   `gorm:"column:active"`
}

func TestProjection_TracksNodeLifecycle(t *testing.T) {
	for name, db := range projectionDBs(t) {
		t.Run(name, func(t *testing.T) {
			ev := mustABI(t, nodeEventsABI)
			require.Equal(t, chain.TopicNodeRegistered, ev.Events["NodeRegistered"].ID)
			require.Equal(t, chain.TopicNodeKeyRotated, ev.Events["NodeKeyRotated"].ID)
			m := &logMaker{t: t}
			p := &Projector{DB: db, ChainID: 10143, Registry: regAddr, Agreements: agrAddr}
			ctx := context.Background()
			k1, k2 := crypto.Keccak256Hash([]byte("k1")), crypto.Keccak256Hash([]byte("k2"))
			read := func() dirRow {
				var r dirRow
				require.NoError(t, db.Raw(`SELECT * FROM embassy_chain_nodes WHERE node_addr = ?`, addr(nodeA)).Scan(&r).Error)
				return r
			}

			require.NoError(t, p.Handle(ctx, m.log(regAddr, ev, "NodeRegistered", 10, []common.Hash{at(nodeA)}, k1, uint32(1), "https://a.example:8098", "Kuzey")))
			require.Equal(t, dirRow{EncPubKey: common.Bytes2Hex(k1[:]), KeyVersion: 1, BlobEndpoint: "https://a.example:8098", DisplayName: "Kuzey", Active: true}, read())

			rot := m.log(regAddr, ev, "NodeKeyRotated", 12, []common.Hash{at(nodeA)}, k2, uint32(2), true)
			require.NoError(t, p.Handle(ctx, rot))
			upd := m.log(regAddr, ev, "NodeUpdated", 13, []common.Hash{at(nodeA)}, "https://b.example:8098", "Kuzey Lojistik")
			require.NoError(t, p.Handle(ctx, upd))
			r := read()
			require.Equal(t, 2, r.KeyVersion)
			require.True(t, r.Compromised)
			require.Equal(t, "https://b.example:8098", r.BlobEndpoint)
			require.Equal(t, "Kuzey Lojistik", r.DisplayName)

			// An older event delivered late never overwrites a newer row.
			old := m.log(regAddr, ev, "NodeUpdated", 11, []common.Hash{at(nodeA)}, "https://old.example", "Old")
			require.NoError(t, p.Handle(ctx, old))
			require.Equal(t, "Kuzey Lojistik", read().DisplayName)

			require.NoError(t, p.Handle(ctx, m.log(regAddr, ev, "NodeDeregistered", 14, []common.Hash{at(nodeA)})))
			require.False(t, read().Active)

			// Registering again makes it active with the new key.
			require.NoError(t, p.Handle(ctx, m.log(regAddr, ev, "NodeRegistered", 15, []common.Hash{at(nodeA)}, k1, uint32(3), "https://c.example", "Kuzey")))
			r = read()
			require.True(t, r.Active)
			require.False(t, r.Compromised)
			require.Equal(t, 3, r.KeyVersion)
		})
	}
}
