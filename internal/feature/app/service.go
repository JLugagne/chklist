// Package app contains the application service layer.
// It orchestrates domain objects and outbound ports (repositories).
// No business logic lives here -- only coordination.
package app

import (
	"context"
	"slices"

	"github.com/JLugagne/chklist/internal/feature/domain"
	featurerepo "github.com/JLugagne/chklist/internal/feature/domain/repositories/feature"
	taskrepo "github.com/JLugagne/chklist/internal/feature/domain/repositories/task"
	featuresvc "github.com/JLugagne/chklist/internal/feature/domain/services/feature"
	tasksvc "github.com/JLugagne/chklist/internal/feature/domain/services/task"
)

// Config holds the dependencies for the application service.
// All fields are interfaces -- never concrete adapters.
type Config struct {
	Features   featurerepo.Repository
	Tasks      taskrepo.Repository
	MaxRetries int
}

// Service is the application service that orchestrates feature and task operations.
type Service struct {
	cfg Config
}

// Compile-time interface checks.
var (
	_ featuresvc.Service = (*Service)(nil)
	_ tasksvc.Service    = (*Service)(nil)
)

// New creates a new Service with the provided dependencies.
func New(cfg Config) *Service {
	if cfg.MaxRetries <= 0 {
		cfg.MaxRetries = DefaultMaxRetries
	}
	return &Service{cfg: cfg}
}

// CreateFeature creates a new Feature and persists it.
// Returns an error if validation fails or the repository call fails.
func (s *Service) CreateFeature(ctx context.Context, title, description string, parentIDs []string) (domain.Feature, error) {
	feature, err := domain.NewFeature(title, description, parentIDs)
	if err != nil {
		return domain.Feature{}, err
	}
	if err := s.cfg.Features.Save(ctx, feature); err != nil {
		return domain.Feature{}, err
	}
	return feature, nil
}

// CreateTask creates a new Task under the given Feature and persists it.
// Returns an error if validation fails or the repository call fails.
func (s *Service) CreateTask(ctx context.Context, featureID, title, content string, dependsOn []string) (domain.Task, error) {
	if _, err := s.cfg.Features.FindByID(ctx, featureID); err != nil {
		return domain.Task{}, err
	}
	// Validate all dependency IDs exist
	for _, depID := range dependsOn {
		if _, err := s.cfg.Tasks.FindByID(ctx, depID); err != nil {
			return domain.Task{}, err
		}
	}
	task, err := domain.NewTask(featureID, title)
	if err != nil {
		return domain.Task{}, err
	}
	task.Content = content
	task.DependsOn = dependsOn
	if err := s.cfg.Tasks.Save(ctx, task); err != nil {
		return domain.Task{}, err
	}
	return task, nil
}

// ListFeatures returns all Features from the repository.
func (s *Service) ListFeatures(ctx context.Context) ([]domain.Feature, error) {
	return s.cfg.Features.FindAll(ctx)
}

// ListTasks returns all Tasks for the given Feature.
func (s *Service) ListTasks(ctx context.Context, featureID string) ([]domain.Task, error) {
	return s.cfg.Tasks.FindByFeatureID(ctx, featureID)
}

// DeleteTask deletes a Task by ID.
func (s *Service) DeleteTask(ctx context.Context, taskID string) error {
	return s.cfg.Tasks.Delete(ctx, taskID)
}

// StartTask marks a Task as running (claiming it for an agent).
// If already running, it is a no-op returning the current task state.
// Returns ErrTaskDone if the task is already done.
func (s *Service) StartTask(ctx context.Context, taskID string) (domain.Task, error) {
	task, err := s.cfg.Tasks.FindByID(ctx, taskID)
	if err != nil {
		return domain.Task{}, err
	}
	if task.Status == domain.StatusDone {
		return domain.Task{}, domain.ErrTaskDone
	}
	if task.Status == domain.StatusRunning {
		return task, nil
	}
	task.Status = domain.StatusRunning
	if err := s.cfg.Tasks.Save(ctx, task); err != nil {
		return domain.Task{}, err
	}
	return task, nil
}

// BlockTask records a failure on a task, setting it to blocked and storing the reason.
// Returns ErrTaskDone if the task is already done.
func (s *Service) BlockTask(ctx context.Context, taskID, reason string) error {
	if reason == "" {
		return domain.ErrEmptyBlockReason
	}
	task, err := s.cfg.Tasks.FindByID(ctx, taskID)
	if err != nil {
		return err
	}
	if task.Status == domain.StatusDone {
		return domain.ErrTaskDone
	}
	task.Status = domain.StatusBlocked
	task.BlockReason = reason
	return s.cfg.Tasks.Save(ctx, task)
}

// DoneTask marks a Task as done. Done is terminal.
func (s *Service) DoneTask(ctx context.Context, taskID string) error {
	task, err := s.cfg.Tasks.FindByID(ctx, taskID)
	if err != nil {
		return err
	}
	if task.Status == domain.StatusDone {
		return nil
	}
	task.Status = domain.StatusDone
	return s.cfg.Tasks.Save(ctx, task)
}

// UnblockTask manually resets a blocked Task back to pending.
// Each unblock increments the retry counter. Returns ErrMaxRetries if the limit is reached.
func (s *Service) UnblockTask(ctx context.Context, taskID string) error {
	task, err := s.cfg.Tasks.FindByID(ctx, taskID)
	if err != nil {
		return err
	}
	if task.Status == domain.StatusDone {
		return domain.ErrTaskDone
	}
	if task.Status == domain.StatusPending {
		return nil
	}
	task.Retries++
	if task.Retries >= s.cfg.MaxRetries {
		_ = s.cfg.Tasks.Save(ctx, task)
		return domain.ErrMaxRetries
	}
	task.Status = domain.StatusPending
	task.BlockReason = ""
	return s.cfg.Tasks.Save(ctx, task)
}

// UpdateTask appends new content to an existing Task.
// If the task has no content, the content is set directly.
// Otherwise the new content is appended with a separator.
func (s *Service) UpdateTask(ctx context.Context, taskID, content string) error {
	task, err := s.cfg.Tasks.FindByID(ctx, taskID)
	if err != nil {
		return err
	}
	if task.Content == "" {
		task.Content = content
	} else {
		task.Content = task.Content + "\n\n---\n\n" + content
	}
	return s.cfg.Tasks.Save(ctx, task)
}

// BlockedTasks returns all Tasks with status blocked across all features.
func (s *Service) BlockedTasks(ctx context.Context) ([]domain.Task, error) {
	all, err := s.cfg.Tasks.FindAll(ctx)
	if err != nil {
		return nil, err
	}
	var blocked []domain.Task
	for _, t := range all {
		if t.Status == domain.StatusBlocked {
			blocked = append(blocked, t)
		}
	}
	return blocked, nil
}

// GetTask returns a single Task by ID.
func (s *Service) GetTask(ctx context.Context, taskID string) (domain.Task, error) {
	return s.cfg.Tasks.FindByID(ctx, taskID)
}

// SummarizeTask stores a completion summary on a Task.
func (s *Service) SummarizeTask(ctx context.Context, taskID, summary string) error {
	task, err := s.cfg.Tasks.FindByID(ctx, taskID)
	if err != nil {
		return err
	}
	task.Summary = summary
	return s.cfg.Tasks.Save(ctx, task)
}

// LinkTask sets parentID as a dependency of childID (idempotent).
func (s *Service) LinkTask(ctx context.Context, parentID, childID string) error {
	if _, err := s.cfg.Tasks.FindByID(ctx, parentID); err != nil {
		return err
	}
	child, err := s.cfg.Tasks.FindByID(ctx, childID)
	if err != nil {
		return err
	}
	if slices.Contains(child.DependsOn, parentID) {
		return nil
	}
	child.DependsOn = append(child.DependsOn, parentID)
	return s.cfg.Tasks.Save(ctx, child)
}

// UnlinkTask removes parentID from childID's dependencies (idempotent).
func (s *Service) UnlinkTask(ctx context.Context, parentID, childID string) error {
	if _, err := s.cfg.Tasks.FindByID(ctx, parentID); err != nil {
		return err
	}
	child, err := s.cfg.Tasks.FindByID(ctx, childID)
	if err != nil {
		return err
	}
	if !slices.Contains(child.DependsOn, parentID) {
		return nil
	}
	filtered := child.DependsOn[:0]
	for _, id := range child.DependsOn {
		if id != parentID {
			filtered = append(filtered, id)
		}
	}
	child.DependsOn = filtered
	return s.cfg.Tasks.Save(ctx, child)
}

// GetFeature returns a single Feature by ID.
func (s *Service) GetFeature(ctx context.Context, id string) (domain.Feature, error) {
	return s.cfg.Features.FindByID(ctx, id)
}

// DeleteFeature deletes a Feature and cascades to its Tasks.
// Returns a wrapped ErrNotFound if the Feature does not exist.
func (s *Service) DeleteFeature(ctx context.Context, id string) error {
	tasks, err := s.cfg.Tasks.FindByFeatureID(ctx, id)
	if err != nil {
		return err
	}
	for _, task := range tasks {
		if err := s.cfg.Tasks.Delete(ctx, task.ID); err != nil {
			return err
		}
	}
	if err := s.cfg.Features.Delete(ctx, id); err != nil {
		return err
	}
	return s.cfg.Features.RemoveParentIDFromAll(ctx, id)
}

// LinkFeature sets parentID as a parent of childID with cycle detection.
func (s *Service) LinkFeature(ctx context.Context, parentID, childID string) error {
	if _, err := s.cfg.Features.FindByID(ctx, parentID); err != nil {
		return err
	}
	child, err := s.cfg.Features.FindByID(ctx, childID)
	if err != nil {
		return err
	}
	if child.HasParent(parentID) {
		return nil
	}
	// Cycle detection via BFS: check if childID is reachable from parentID
	// by walking ParentIDs upward.
	queue := []string{parentID}
	visited := map[string]bool{}
	for len(queue) > 0 {
		id := queue[0]
		queue = queue[1:]
		if id == childID {
			return domain.ErrCycleDetected
		}
		if visited[id] {
			continue
		}
		visited[id] = true
		f, err := s.cfg.Features.FindByID(ctx, id)
		if err != nil {
			return err
		}
		for _, pid := range f.ParentIDs {
			if !visited[pid] {
				queue = append(queue, pid)
			}
		}
	}
	child.AddParent(parentID)
	return s.cfg.Features.Save(ctx, child)
}

// UnlinkFeature removes parentID from childID's parents.
func (s *Service) UnlinkFeature(ctx context.Context, parentID, childID string) error {
	if _, err := s.cfg.Features.FindByID(ctx, parentID); err != nil {
		return err
	}
	child, err := s.cfg.Features.FindByID(ctx, childID)
	if err != nil {
		return err
	}
	if !child.HasParent(parentID) {
		return nil
	}
	child.RemoveParent(parentID)
	return s.cfg.Features.Save(ctx, child)
}

// CheckFeature computes the status of a feature based on parents and tasks.
func (s *Service) CheckFeature(ctx context.Context, id string) (string, error) {
	f, err := s.cfg.Features.FindByID(ctx, id)
	if err != nil {
		return "", err
	}
	return s.computeStatus(ctx, f)
}

// NextTasks returns IDs of pending tasks for the given feature whose dependencies are all done.
func (s *Service) NextTasks(ctx context.Context, featureID string) ([]string, error) {
	tasks, err := s.cfg.Tasks.FindByFeatureID(ctx, featureID)
	if err != nil {
		return nil, err
	}
	// Build a set of done task IDs for dependency checking.
	done := make(map[string]bool, len(tasks))
	for _, t := range tasks {
		if t.Status == domain.StatusDone {
			done[t.ID] = true
		}
	}
	var ids []string
	for _, t := range tasks {
		if t.Status != domain.StatusPending {
			continue
		}
		ready := true
		for _, depID := range t.DependsOn {
			if !done[depID] {
				ready = false
				break
			}
		}
		if ready {
			ids = append(ids, t.ID)
		}
	}
	return ids, nil
}

// NextFeatures returns IDs of all features in "ready" status.
func (s *Service) NextFeatures(ctx context.Context) ([]string, error) {
	features, err := s.cfg.Features.FindAll(ctx)
	if err != nil {
		return nil, err
	}
	var ids []string
	for _, f := range features {
		status, err := s.computeStatus(ctx, f)
		if err != nil {
			return nil, err
		}
		if status == "ready" {
			ids = append(ids, f.ID)
		}
	}
	return ids, nil
}

func (s *Service) computeStatus(ctx context.Context, f domain.Feature) (string, error) {
	for _, pid := range f.ParentIDs {
		parent, err := s.cfg.Features.FindByID(ctx, pid)
		if err != nil {
			return "", err
		}
		parentStatus, err := s.computeStatus(ctx, parent)
		if err != nil {
			return "", err
		}
		if parentStatus != domain.StatusDone {
			return domain.StatusPending, nil
		}
	}
	tasks, err := s.cfg.Tasks.FindByFeatureID(ctx, f.ID)
	if err != nil {
		return "", err
	}
	if len(tasks) == 0 {
		return "ready", nil
	}
	allDone := true
	for _, t := range tasks {
		if t.Status == domain.StatusBlocked {
			return domain.StatusBlocked, nil
		}
		if t.Status != domain.StatusDone {
			allDone = false
		}
	}
	if allDone {
		return domain.StatusDone, nil
	}
	return "ready", nil
}
