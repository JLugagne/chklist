// Package featurerepo defines the outbound port for Feature persistence.
package featurerepo

import (
	"context"

	"github.com/JLugagne/chklist/internal/feature/domain"
)

// ErrNotFound is returned when a requested Feature does not exist in the repository.
// Callers MUST use errors.Is to check for this sentinel.
// It is the same sentinel as domain.ErrNotFound for backward compatibility.
var ErrNotFound = domain.ErrNotFound

// Repository is the outbound port for Feature persistence.
// Adapters (e.g. bbolt) implement this interface; the domain and app layers
// depend only on the interface, never on the concrete adapter.
type Repository interface {
	// Save stores a Feature, creating or updating by ID.
	Save(ctx context.Context, f domain.Feature) error
	// FindByID retrieves a Feature by its ULID string ID.
	// Returns ErrNotFound if no Feature with that ID exists.
	FindByID(ctx context.Context, id string) (domain.Feature, error)
	// FindAll returns all stored Features. Returns an empty slice if none exist.
	FindAll(ctx context.Context) ([]domain.Feature, error)
	// Delete removes a Feature by ID.
	// Returns ErrNotFound if no Feature with that ID exists.
	Delete(ctx context.Context, id string) error
	// RemoveParentIDFromAll removes the given parentID from all features' ParentIDs.
	// Used during feature deletion to clean up dangling references.
	RemoveParentIDFromAll(ctx context.Context, parentID string) error
}
