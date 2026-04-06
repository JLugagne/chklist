// Package ports provides backward-compatible type aliases for the per-entity
// repository interfaces. New code should import the per-entity packages directly
// (featurerepo, taskrepo).
package ports

import (
	featurerepo "github.com/JLugagne/chklist/internal/feature/domain/repositories/feature"
	taskrepo "github.com/JLugagne/chklist/internal/feature/domain/repositories/task"
)

// FeatureRepository is a backward-compatible alias for featurerepo.Repository.
type FeatureRepository = featurerepo.Repository

// TaskRepository is a backward-compatible alias for taskrepo.Repository.
type TaskRepository = taskrepo.Repository
