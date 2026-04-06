package domain

import "strings"

const (
	StatusPending = "pending"
	StatusRunning = "running"
	StatusBlocked = "blocked"
	StatusDone    = "done"
)

// Task represents a unit of work associated with a Feature.
type Task struct {
	ID          string
	FeatureID   string
	Title       string
	Content     string
	Summary     string
	Status      string
	BlockReason string
	Retries     int
	DependsOn   []string
}

// NewTask creates a Task with a generated ULID ID and StatusPending.
// Returns an error if validation fails.
func NewTask(featureID, title string) (Task, error) {
	t := Task{
		ID:        NewID(),
		FeatureID: featureID,
		Title:     title,
		Status:    StatusPending,
	}
	if err := t.Validate(); err != nil {
		return Task{}, err
	}
	return t, nil
}

var validStatuses = map[string]bool{
	StatusPending: true,
	StatusRunning: true,
	StatusBlocked: true,
	StatusDone:    true,
}

// Validate checks domain invariants.
// Returns ErrEmptyTitle if Title is empty, ErrInvalidStatus for unknown status,
// and ErrBlockReasonSet if BlockReason is non-empty when Status != "blocked".
func (t Task) Validate() error {
	if strings.TrimSpace(t.Title) == "" {
		return ErrEmptyTitle
	}
	if !validStatuses[t.Status] {
		return ErrInvalidStatus
	}
	if t.BlockReason != "" && t.Status != StatusBlocked {
		return ErrBlockReasonSet
	}
	return nil
}
