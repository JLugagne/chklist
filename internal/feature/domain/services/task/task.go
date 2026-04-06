// Package tasksvc defines the inbound port for task operations.
package tasksvc

import (
	"context"

	"github.com/JLugagne/chklist/internal/feature/domain"
)

// Service is the inbound port for task-related operations.
// The CLI (or any other inbound adapter) depends on this interface.
type Service interface {
	CreateTask(ctx context.Context, featureID, title, content string, dependsOn []string) (domain.Task, error)
	ListTasks(ctx context.Context, featureID string) ([]domain.Task, error)
	GetTask(ctx context.Context, taskID string) (domain.Task, error)
	DeleteTask(ctx context.Context, taskID string) error
	StartTask(ctx context.Context, taskID string) (domain.Task, error)
	BlockTask(ctx context.Context, taskID, reason string) error
	DoneTask(ctx context.Context, taskID string) error
	UnblockTask(ctx context.Context, taskID string) error
	UpdateTask(ctx context.Context, taskID, content string) error
	SummarizeTask(ctx context.Context, taskID, summary string) error
	LinkTask(ctx context.Context, parentID, childID string) error
	UnlinkTask(ctx context.Context, parentID, childID string) error
	NextTasks(ctx context.Context, featureID string) ([]string, error)
	BlockedTasks(ctx context.Context) ([]domain.Task, error)
}
