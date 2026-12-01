package actor

import (
	"context"

	"github.com/btcsuite/btclog/v2"
	"github.com/lightninglabs/stateactor/logctx"
)

// Subsystem defines the logging code for this subsystem.
const Subsystem = "ACTR"

// logger resolves the logger attached to ctx, falling back to
// btclog.Disabled when no logger was configured for this actor runtime.
func logger(ctx context.Context) btclog.Logger {
	return logctx.LoggerFromContext(ctx)
}
