// Package taskrepo defines the outbound port for Task persistence.
package taskrepo

import (
	"context"

	"github.com/JLugagne/chklist/internal/feature/domain"
)

// ErrNotFound is returned when a requested Task does not exist in the repository.
// Callers MUST use errors.Is to check for this sentinel.
// It is the same sentinel as domain.ErrNotFound for backward compatibility.
var ErrNotFound = domain.ErrNotFound

// Repository is the outbound port for Task persistence.
type Repository interface {
	// Save stores a Task, creating or updating by ID.
	Save(ctx context.Context, t domain.Task) error
	// FindByID retrieves a Task by its ULID string ID.
	// Returns ErrNotFound if no Task with that ID exists.
	FindByID(ctx context.Context, id string) (domain.Task, error)
	// FindByFeatureID returns all Tasks for a given Feature ID.
	// Returns an empty slice if no Tasks exist for that Feature.
	FindByFeatureID(ctx context.Context, featureID string) ([]domain.Task, error)
	// Delete removes a Task by ID.
	// Returns ErrNotFound if no Task with that ID exists.
	Delete(ctx context.Context, id string) error
	// FindAll returns all Tasks across all features.
	// Returns an empty slice if no Tasks exist.
	FindAll(ctx context.Context) ([]domain.Task, error)
}
