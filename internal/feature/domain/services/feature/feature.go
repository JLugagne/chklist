// Package featuresvc defines the inbound port for feature operations.
package featuresvc

import (
	"context"

	"github.com/JLugagne/chklist/internal/feature/domain"
)

// Service is the inbound port for feature-related operations.
// The CLI (or any other inbound adapter) depends on this interface.
type Service interface {
	CreateFeature(ctx context.Context, title, description string, parentIDs []string) (domain.Feature, error)
	ListFeatures(ctx context.Context) ([]domain.Feature, error)
	GetFeature(ctx context.Context, id string) (domain.Feature, error)
	DeleteFeature(ctx context.Context, id string) error
	LinkFeature(ctx context.Context, parentID, childID string) error
	UnlinkFeature(ctx context.Context, parentID, childID string) error
	CheckFeature(ctx context.Context, id string) (string, error)
	NextFeatures(ctx context.Context) ([]string, error)
}
