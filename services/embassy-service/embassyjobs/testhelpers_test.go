package embassyjobs

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"

	"github.com/ethereum/go-ethereum/accounts/abi"
)

// Helpers shared with the jobwf simulation (which keeps its own copies: a
// package's _test files are not visible to another package).

func abiType(name string) abi.Type {
	t, err := abi.NewType(name, "", nil)
	if err != nil {
		panic(err)
	}
	return t
}

var (
	hashArgs      = abi.Arguments{{Type: abiType("bytes32")}}
	activatedArgs = abi.Arguments{{Type: abiType("bytes32")}, {Type: abiType("uint32")}}
	revokedArgs   = abi.Arguments{{Type: abiType("address")}, {Type: abiType("uint32")}}
)

// fakeRunner echoes the call and counts runs.
type fakeRunner struct {
	mu    sync.Mutex
	calls int
	block chan struct{} // optional: hold the run until closed
}

func (r *fakeRunner) RunTool(_ context.Context, slug, tool string, args map[string]any) ([]byte, bool, error) {
	r.mu.Lock()
	r.calls++
	b := r.block
	r.mu.Unlock()
	if b != nil {
		<-b
	}
	out, _ := json.Marshal(map[string]any{"echo": "RESULT-SECRET-" + fmt.Sprint(args["msg"]), "tool": slug + "/" + tool})
	return out, true, nil
}

func (r *fakeRunner) count() int { r.mu.Lock(); defer r.mu.Unlock(); return r.calls }
