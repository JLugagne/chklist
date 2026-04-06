// Package tasktest provides mock implementations of the task service
// for use in unit tests.
package tasktest

import (
	"context"

	"github.com/JLugagne/chklist/internal/feature/domain"
	tasksvc "github.com/JLugagne/chklist/internal/feature/domain/services/task"
)

// MockService is a test double for tasksvc.Service.
type MockService struct {
	CreateTaskFunc    func(ctx context.Context, featureID, title, content string, dependsOn []string) (domain.Task, error)
	ListTasksFunc     func(ctx context.Context, featureID string) ([]domain.Task, error)
	GetTaskFunc       func(ctx context.Context, taskID string) (domain.Task, error)
	DeleteTaskFunc    func(ctx context.Context, taskID string) error
	StartTaskFunc     func(ctx context.Context, taskID string) (domain.Task, error)
	BlockTaskFunc     func(ctx context.Context, taskID, reason string) error
	DoneTaskFunc      func(ctx context.Context, taskID string) error
	UnblockTaskFunc   func(ctx context.Context, taskID string) error
	UpdateTaskFunc    func(ctx context.Context, taskID, content string) error
	SummarizeTaskFunc func(ctx context.Context, taskID, summary string) error
	LinkTaskFunc      func(ctx context.Context, parentID, childID string) error
	UnlinkTaskFunc    func(ctx context.Context, parentID, childID string) error
	NextTasksFunc     func(ctx context.Context, featureID string) ([]string, error)
	BlockedTasksFunc  func(ctx context.Context) ([]domain.Task, error)
}

func (m *MockService) CreateTask(ctx context.Context, featureID, title, content string, dependsOn []string) (domain.Task, error) {
	if m.CreateTaskFunc == nil {
		panic("MockService.CreateTaskFunc not set")
	}
	return m.CreateTaskFunc(ctx, featureID, title, content, dependsOn)
}

func (m *MockService) ListTasks(ctx context.Context, featureID string) ([]domain.Task, error) {
	if m.ListTasksFunc == nil {
		panic("MockService.ListTasksFunc not set")
	}
	return m.ListTasksFunc(ctx, featureID)
}

func (m *MockService) GetTask(ctx context.Context, taskID string) (domain.Task, error) {
	if m.GetTaskFunc == nil {
		panic("MockService.GetTaskFunc not set")
	}
	return m.GetTaskFunc(ctx, taskID)
}

func (m *MockService) DeleteTask(ctx context.Context, taskID string) error {
	if m.DeleteTaskFunc == nil {
		panic("MockService.DeleteTaskFunc not set")
	}
	return m.DeleteTaskFunc(ctx, taskID)
}

func (m *MockService) StartTask(ctx context.Context, taskID string) (domain.Task, error) {
	if m.StartTaskFunc == nil {
		panic("MockService.StartTaskFunc not set")
	}
	return m.StartTaskFunc(ctx, taskID)
}

func (m *MockService) BlockTask(ctx context.Context, taskID, reason string) error {
	if m.BlockTaskFunc == nil {
		panic("MockService.BlockTaskFunc not set")
	}
	return m.BlockTaskFunc(ctx, taskID, reason)
}

func (m *MockService) DoneTask(ctx context.Context, taskID string) error {
	if m.DoneTaskFunc == nil {
		panic("MockService.DoneTaskFunc not set")
	}
	return m.DoneTaskFunc(ctx, taskID)
}

func (m *MockService) UnblockTask(ctx context.Context, taskID string) error {
	if m.UnblockTaskFunc == nil {
		panic("MockService.UnblockTaskFunc not set")
	}
	return m.UnblockTaskFunc(ctx, taskID)
}

func (m *MockService) SummarizeTask(ctx context.Context, taskID, summary string) error {
	if m.SummarizeTaskFunc == nil {
		panic("MockService.SummarizeTaskFunc not set")
	}
	return m.SummarizeTaskFunc(ctx, taskID, summary)
}

func (m *MockService) LinkTask(ctx context.Context, parentID, childID string) error {
	if m.LinkTaskFunc == nil {
		panic("MockService.LinkTaskFunc not set")
	}
	return m.LinkTaskFunc(ctx, parentID, childID)
}

func (m *MockService) UnlinkTask(ctx context.Context, parentID, childID string) error {
	if m.UnlinkTaskFunc == nil {
		panic("MockService.UnlinkTaskFunc not set")
	}
	return m.UnlinkTaskFunc(ctx, parentID, childID)
}

func (m *MockService) NextTasks(ctx context.Context, featureID string) ([]string, error) {
	if m.NextTasksFunc == nil {
		panic("MockService.NextTasksFunc not set")
	}
	return m.NextTasksFunc(ctx, featureID)
}

func (m *MockService) UpdateTask(ctx context.Context, taskID, content string) error {
	if m.UpdateTaskFunc == nil {
		panic("MockService.UpdateTaskFunc not set")
	}
	return m.UpdateTaskFunc(ctx, taskID, content)
}

func (m *MockService) BlockedTasks(ctx context.Context) ([]domain.Task, error) {
	if m.BlockedTasksFunc == nil {
		panic("MockService.BlockedTasksFunc not set")
	}
	return m.BlockedTasksFunc(ctx)
}

// Compile-time interface check.
var _ tasksvc.Service = (*MockService)(nil)
