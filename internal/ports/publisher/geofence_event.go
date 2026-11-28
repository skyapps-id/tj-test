package publisher

import (
	"context"

	"github.com/skyapps-id/tj-test/internal/entity"
)

type GeofenceEventPublisher interface {
	PublishEntry(ctx context.Context, event entity.GeofenceEvent) error
}
