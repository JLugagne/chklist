package domain

import (
	"slices"
	"strings"
)

// Feature represents a product feature with optional DAG parent relationships.
type Feature struct {
	ID          string
	Title       string
	Description string
	ParentIDs   []string
}

// NewFeature creates a Feature with a generated ULID ID.
// Returns an error if validation fails.
func NewFeature(title, description string, parentIDs []string) (Feature, error) {
	f := Feature{
		ID:          NewID(),
		Title:       title,
		Description: description,
		ParentIDs:   parentIDs,
	}
	if err := f.Validate(); err != nil {
		return Feature{}, err
	}
	return f, nil
}

// Validate checks domain invariants.
// Returns ErrEmptyTitle if Title is empty or whitespace-only.
func (f Feature) Validate() error {
	if strings.TrimSpace(f.Title) == "" {
		return ErrEmptyTitle
	}
	return nil
}

// AddParent appends parentID to ParentIDs if not already present.
func (f *Feature) AddParent(parentID string) {
	if slices.Contains(f.ParentIDs, parentID) {
		return
	}
	f.ParentIDs = append(f.ParentIDs, parentID)
}

// RemoveParent removes parentID from ParentIDs if present.
func (f *Feature) RemoveParent(parentID string) {
	j := 0
	for i := 0; i < len(f.ParentIDs); i++ {
		if f.ParentIDs[i] != parentID {
			f.ParentIDs[j] = f.ParentIDs[i]
			j++
		}
	}
	f.ParentIDs = f.ParentIDs[:j]
}

// HasParent returns true if parentID is in ParentIDs.
func (f Feature) HasParent(parentID string) bool {
	return slices.Contains(f.ParentIDs, parentID)
}
