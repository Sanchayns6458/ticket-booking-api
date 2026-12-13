package bookings

import (
	"context"
	"log/slog"
	"time"
)

// StartExpiryWorker releases stale holds every `every` in its own goroutine,
// until ctx is done. A hold goes stale when a booking stays PENDING past
// expires_at, for example because the server stopped during payment.
func StartExpiryWorker(ctx context.Context, service *Service, logger *slog.Logger, every time.Duration) {
	go func() {
		ticker := time.NewTicker(every)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				released, err := service.ReleaseExpired(ctx)
				if err != nil {
					logger.ErrorContext(ctx, LogReleaseExpiredFailed, "error", err)
				}
				if released > 0 {
					logger.InfoContext(ctx, LogReleasedExpiredHolds, "count", released)
				}
			}
		}
	}()
}
