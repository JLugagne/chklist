// Package tasktest provides mock implementations of the task repository
// for use in unit tests. Mocks use function-based fields -- each method panics if
// its corresponding Func field is nil, so tests fail loudly when a method is
// called that was not wired up.
package tasktest

import (
	"context"

	"github.com/JLugagne/chklist/internal/feature/domain"
	taskrepo "github.com/JLugagne/chklist/internal/feature/domain/repositories/task"
)

// MockRepository is a test double for taskrepo.Repository.
// Set only the Func fields your test exercises; others panic on call.
type MockRepository struct {
	SaveFunc            func(ctx context.Context, t domain.Task) error
	FindByIDFunc        func(ctx context.Context, id string) (domain.Task, error)
	FindByFeatureIDFunc func(ctx context.Context, featureID string) ([]domain.Task, error)
	DeleteFunc          func(ctx context.Context, id string) error
	FindAllFunc         func(ctx context.Context) ([]domain.Task, error)
}

func (m *MockRepository) Save(ctx context.Context, t domain.Task) error {
	if m.SaveFunc == nil {
		panic("MockRepository.SaveFunc not set")
	}
	return m.SaveFunc(ctx, t)
}

func (m *MockRepository) FindByID(ctx context.Context, id string) (domain.Task, error) {
	if m.FindByIDFunc == nil {
		panic("MockRepository.FindByIDFunc not set")
	}
	return m.FindByIDFunc(ctx, id)
}

func (m *MockRepository) FindByFeatureID(ctx context.Context, featureID string) ([]domain.Task, error) {
	if m.FindByFeatureIDFunc == nil {
		panic("MockRepository.FindByFeatureIDFunc not set")
	}
	return m.FindByFeatureIDFunc(ctx, featureID)
}

func (m *MockRepository) Delete(ctx context.Context, id string) error {
	if m.DeleteFunc == nil {
		panic("MockRepository.DeleteFunc not set")
	}
	return m.DeleteFunc(ctx, id)
}

func (m *MockRepository) FindAll(ctx context.Context) ([]domain.Task, error) {
	if m.FindAllFunc == nil {
		panic("MockRepository.FindAllFunc not set")
	}
	return m.FindAllFunc(ctx)
}

// Compile-time interface check.
var _ taskrepo.Repository = (*MockRepository)(nil)
