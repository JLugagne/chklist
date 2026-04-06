// Package featuretest provides mock implementations of the feature service
// for use in unit tests.
package featuretest

import (
	"context"

	"github.com/JLugagne/chklist/internal/feature/domain"
	featuresvc "github.com/JLugagne/chklist/internal/feature/domain/services/feature"
)

// MockService is a test double for featuresvc.Service.
type MockService struct {
	CreateFeatureFunc func(ctx context.Context, title, description string, parentIDs []string) (domain.Feature, error)
	ListFeaturesFunc  func(ctx context.Context) ([]domain.Feature, error)
	GetFeatureFunc    func(ctx context.Context, id string) (domain.Feature, error)
	DeleteFeatureFunc func(ctx context.Context, id string) error
	LinkFeatureFunc   func(ctx context.Context, parentID, childID string) error
	UnlinkFeatureFunc func(ctx context.Context, parentID, childID string) error
	CheckFeatureFunc  func(ctx context.Context, id string) (string, error)
	NextFeaturesFunc  func(ctx context.Context) ([]string, error)
}

func (m *MockService) CreateFeature(ctx context.Context, title, description string, parentIDs []string) (domain.Feature, error) {
	if m.CreateFeatureFunc == nil {
		panic("MockService.CreateFeatureFunc not set")
	}
	return m.CreateFeatureFunc(ctx, title, description, parentIDs)
}

func (m *MockService) ListFeatures(ctx context.Context) ([]domain.Feature, error) {
	if m.ListFeaturesFunc == nil {
		panic("MockService.ListFeaturesFunc not set")
	}
	return m.ListFeaturesFunc(ctx)
}

func (m *MockService) GetFeature(ctx context.Context, id string) (domain.Feature, error) {
	if m.GetFeatureFunc == nil {
		panic("MockService.GetFeatureFunc not set")
	}
	return m.GetFeatureFunc(ctx, id)
}

func (m *MockService) DeleteFeature(ctx context.Context, id string) error {
	if m.DeleteFeatureFunc == nil {
		panic("MockService.DeleteFeatureFunc not set")
	}
	return m.DeleteFeatureFunc(ctx, id)
}

func (m *MockService) LinkFeature(ctx context.Context, parentID, childID string) error {
	if m.LinkFeatureFunc == nil {
		panic("MockService.LinkFeatureFunc not set")
	}
	return m.LinkFeatureFunc(ctx, parentID, childID)
}

func (m *MockService) UnlinkFeature(ctx context.Context, parentID, childID string) error {
	if m.UnlinkFeatureFunc == nil {
		panic("MockService.UnlinkFeatureFunc not set")
	}
	return m.UnlinkFeatureFunc(ctx, parentID, childID)
}

func (m *MockService) CheckFeature(ctx context.Context, id string) (string, error) {
	if m.CheckFeatureFunc == nil {
		panic("MockService.CheckFeatureFunc not set")
	}
	return m.CheckFeatureFunc(ctx, id)
}

func (m *MockService) NextFeatures(ctx context.Context) ([]string, error) {
	if m.NextFeaturesFunc == nil {
		panic("MockService.NextFeaturesFunc not set")
	}
	return m.NextFeaturesFunc(ctx)
}

// Compile-time interface check.
var _ featuresvc.Service = (*MockService)(nil)
