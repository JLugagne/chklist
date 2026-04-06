package domain

import "errors"

var (
	ErrEmptyTitle     = errors.New("title must not be empty")
	ErrInvalidStatus  = errors.New("invalid status: must be pending, blocked, or done")
	ErrBlockReasonSet = errors.New("block_reason must be empty when status is not blocked")
	ErrTaskNotRunning = errors.New("task must be running to perform this action")
	ErrTaskDone          = errors.New("cannot transition a done task")
	ErrEmptyBlockReason  = errors.New("block reason must not be empty")
	ErrCycleDetected     = errors.New("cycle detected in feature DAG")
	ErrMaxRetries        = errors.New("task exceeded maximum retries")
	ErrNotFound          = errors.New("not found")
)
