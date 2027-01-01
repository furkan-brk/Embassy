// Browser push of the node: its VAPID key file and the sender.

package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	webpush "github.com/SherClockHolmes/webpush-go"
	"github.com/agenttale/mcpbase-service/gateway"
	"github.com/agenttale/shared/pkg/atomicfs"
	"github.com/agenttale/shared/pkg/embassydb"
)

// pushKeyFile is STATE_DIR/node/webpush.json. The key only signs push
// requests, so it stays out of the vault and pushes work while that is locked.
// Losing it means every browser has to turn notifications on again.
const pushKeyFile = "webpush.json"

func loadPushKeys(stateDir string) (gateway.PushKeys, error) {
	var keys gateway.PushKeys
	path := filepath.Join(stateDir, "node", pushKeyFile)
	raw, err := os.ReadFile(path)
	if err == nil {
		if err := json.Unmarshal(raw, &keys); err != nil || keys.Public == "" || keys.Private == "" {
			return keys, fmt.Errorf("%s is not a key file (%v)", path, err)
		}
		return keys, nil
	}
	if !errors.Is(err, os.ErrNotExist) {
		return keys, err
	}
	if keys.Private, keys.Public, err = webpush.GenerateVAPIDKeys(); err != nil {
		return keys, err
	}
	if raw, err = json.Marshal(keys); err != nil {
		return keys, err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return keys, err
	}
	return keys, atomicfs.WriteFile(path, raw, 0o600)
}

// pushService returns nil (browser push off) on a node without a database or
// state directory.
func (n *nodeAPI) pushService() (*gateway.PushService, error) {
	if n.db == nil || n.stateDir == "" {
		return nil, nil
	}
	keys, err := loadPushKeys(n.stateDir)
	if err != nil {
		return nil, err
	}
	// Push services want a contact: the node's own public URL if it has one.
	subject := strings.TrimSpace(os.Getenv("EMBASSY_PUBLIC_API_URL"))
	if !strings.HasPrefix(subject, "https://") {
		subject = "mailto:admin@embassy.local"
	}
	return gateway.NewPushService(gateway.PushConfig{Store: embassydb.NewPush(n.db), Keys: keys, Subject: subject}), nil
}
