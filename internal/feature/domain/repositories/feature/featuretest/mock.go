// Package featuretest provides mock implementations of the feature repository
// for use in unit tests. Mocks use function-based fields -- each method panics if
// its corresponding Func field is nil, so tests fail loudly when a method is
// called that was not wired up.
package featuretest

import (
	"context"

	"github.com/JLugagne/chklist/internal/feature/domain"
	featurerepo "github.com/JLugagne/chklist/internal/feature/domain/repositories/feature"
)

// MockRepository is a test double for featurerepo.Repository.
// Set only the Func fields your test exercises; others panic on call.
type MockRepository struct {
	SaveFunc                  func(ctx context.Context, f domain.Feature) error
	FindByIDFunc              func(ctx context.Context, id string) (domain.Feature, error)
	FindAllFunc               func(ctx context.Context) ([]domain.Feature, error)
	DeleteFunc                func(ctx context.Context, id string) error
	RemoveParentIDFromAllFunc func(ctx context.Context, parentID string) error
}

func (m *MockRepository) Save(ctx context.Context, f domain.Feature) error {
	if m.SaveFunc == nil {
		panic("MockRepository.SaveFunc not set")
	}
	return m.SaveFunc(ctx, f)
}

func (m *MockRepository) FindByID(ctx context.Context, id string) (domain.Feature, error) {
	if m.FindByIDFunc == nil {
		panic("MockRepository.FindByIDFunc not set")
	}
	return m.FindByIDFunc(ctx, id)
}

func (m *MockRepository) FindAll(ctx context.Context) ([]domain.Feature, error) {
	if m.FindAllFunc == nil {
		panic("MockRepository.FindAllFunc not set")
	}
	return m.FindAllFunc(ctx)
}

func (m *MockRepository) Delete(ctx context.Context, id string) error {
	if m.DeleteFunc == nil {
		panic("MockRepository.DeleteFunc not set")
	}
	return m.DeleteFunc(ctx, id)
}

func (m *MockRepository) RemoveParentIDFromAll(ctx context.Context, parentID string) error {
	if m.RemoveParentIDFromAllFunc == nil {
		panic("MockRepository.RemoveParentIDFromAllFunc not set")
	}
	return m.RemoveParentIDFromAllFunc(ctx, parentID)
}

// Compile-time interface check.
var _ featurerepo.Repository = (*MockRepository)(nil)
