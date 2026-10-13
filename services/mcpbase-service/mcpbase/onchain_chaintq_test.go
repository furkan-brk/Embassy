package mcpbase

import "github.com/agenttale/shared/pkg/chaintq"

// The production attester: a chain-tq workflow start satisfies OnchainAttester,
// so mcpbase signs nothing itself and holds no wallet key (E9 #8).
var _ OnchainAttester = (*chaintq.Client)(nil)
