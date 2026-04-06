// Package repositorytest provides backward-compatible type aliases for the
// per-entity mock repositories. New code should import the per-entity packages
// directly (featuretest, tasktest).
package repositorytest

import (
	"github.com/JLugagne/chklist/internal/feature/domain/repositories/feature/featuretest"
	"github.com/JLugagne/chklist/internal/feature/domain/repositories/task/tasktest"
)

// MockFeatureRepository is a backward-compatible alias for featuretest.MockRepository.
type MockFeatureRepository = featuretest.MockRepository

// MockTaskRepository is a backward-compatible alias for tasktest.MockRepository.
type MockTaskRepository = tasktest.MockRepository
