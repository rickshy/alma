package quotas

import (
	"context"
	"time"
)

// openCodeGoEvery: the vendor's usage endpoint is cheap to ask.
const openCodeGoEvery = time.Minute

// OpenCodeGo reads the plan usage of the opencode-go providers set up here
// (5-hour, weekly and monthly meters). cards is
// providers.Service.OpenCodeGoQuotaCards.
func OpenCodeGo(cards func(ctx context.Context, refresh bool) ([]any, bool)) Source {
	return cardSource("opencode-go", openCodeGoEvery, cards)
}
