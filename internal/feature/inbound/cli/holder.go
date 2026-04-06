package cli

import (
	"context"

	"github.com/JLugagne/chklist/internal/feature/domain"
	featuresvc "github.com/JLugagne/chklist/internal/feature/domain/services/feature"
	tasksvc "github.com/JLugagne/chklist/internal/feature/domain/services/task"
)

// ServiceHolder is a lazy proxy that implements both featuresvc.Service and
// tasksvc.Service. The concrete service is set after DB initialization in
// PersistentPreRunE, but the holder is passed to command constructors at
// registration time.
type ServiceHolder struct {
	featureSvc featuresvc.Service
	taskSvc    tasksvc.Service
}

// SetFeatureService sets the concrete feature service implementation.
func (h *ServiceHolder) SetFeatureService(svc featuresvc.Service) {
	h.featureSvc = svc
}

// SetTaskService sets the concrete task service implementation.
func (h *ServiceHolder) SetTaskService(svc tasksvc.Service) {
	h.taskSvc = svc
}

// Compile-time interface checks.
var (
	_ featuresvc.Service = (*ServiceHolder)(nil)
	_ tasksvc.Service    = (*ServiceHolder)(nil)
)

// --- Feature service delegation ---

func (h *ServiceHolder) CreateFeature(ctx context.Context, title, description string, parentIDs []string) (domain.Feature, error) {
	return h.featureSvc.CreateFeature(ctx, title, description, parentIDs)
}

func (h *ServiceHolder) ListFeatures(ctx context.Context) ([]domain.Feature, error) {
	return h.featureSvc.ListFeatures(ctx)
}

func (h *ServiceHolder) GetFeature(ctx context.Context, id string) (domain.Feature, error) {
	return h.featureSvc.GetFeature(ctx, id)
}

func (h *ServiceHolder) DeleteFeature(ctx context.Context, id string) error {
	return h.featureSvc.DeleteFeature(ctx, id)
}

func (h *ServiceHolder) LinkFeature(ctx context.Context, parentID, childID string) error {
	return h.featureSvc.LinkFeature(ctx, parentID, childID)
}

func (h *ServiceHolder) UnlinkFeature(ctx context.Context, parentID, childID string) error {
	return h.featureSvc.UnlinkFeature(ctx, parentID, childID)
}

func (h *ServiceHolder) CheckFeature(ctx context.Context, id string) (string, error) {
	return h.featureSvc.CheckFeature(ctx, id)
}

func (h *ServiceHolder) NextFeatures(ctx context.Context) ([]string, error) {
	return h.featureSvc.NextFeatures(ctx)
}

// --- Task service delegation ---

func (h *ServiceHolder) CreateTask(ctx context.Context, featureID, title, content string, dependsOn []string) (domain.Task, error) {
	return h.taskSvc.CreateTask(ctx, featureID, title, content, dependsOn)
}

func (h *ServiceHolder) ListTasks(ctx context.Context, featureID string) ([]domain.Task, error) {
	return h.taskSvc.ListTasks(ctx, featureID)
}

func (h *ServiceHolder) GetTask(ctx context.Context, taskID string) (domain.Task, error) {
	return h.taskSvc.GetTask(ctx, taskID)
}

func (h *ServiceHolder) DeleteTask(ctx context.Context, taskID string) error {
	return h.taskSvc.DeleteTask(ctx, taskID)
}

func (h *ServiceHolder) BlockTask(ctx context.Context, taskID, reason string) error {
	return h.taskSvc.BlockTask(ctx, taskID, reason)
}

func (h *ServiceHolder) DoneTask(ctx context.Context, taskID string) error {
	return h.taskSvc.DoneTask(ctx, taskID)
}

func (h *ServiceHolder) UnblockTask(ctx context.Context, taskID string) error {
	return h.taskSvc.UnblockTask(ctx, taskID)
}

func (h *ServiceHolder) SummarizeTask(ctx context.Context, taskID, summary string) error {
	return h.taskSvc.SummarizeTask(ctx, taskID, summary)
}

func (h *ServiceHolder) LinkTask(ctx context.Context, parentID, childID string) error {
	return h.taskSvc.LinkTask(ctx, parentID, childID)
}

func (h *ServiceHolder) UnlinkTask(ctx context.Context, parentID, childID string) error {
	return h.taskSvc.UnlinkTask(ctx, parentID, childID)
}

func (h *ServiceHolder) NextTasks(ctx context.Context, featureID string) ([]string, error) {
	return h.taskSvc.NextTasks(ctx, featureID)
}

func (h *ServiceHolder) StartTask(ctx context.Context, taskID string) (domain.Task, error) {
	return h.taskSvc.StartTask(ctx, taskID)
}

func (h *ServiceHolder) UpdateTask(ctx context.Context, taskID, content string) error {
	return h.taskSvc.UpdateTask(ctx, taskID, content)
}

func (h *ServiceHolder) BlockedTasks(ctx context.Context) ([]domain.Task, error) {
	return h.taskSvc.BlockedTasks(ctx)
}
