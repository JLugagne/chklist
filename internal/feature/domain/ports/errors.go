package ports

import "github.com/JLugagne/chklist/internal/feature/domain"

// ErrNotFound is a backward-compatible alias for domain.ErrNotFound.
// New code should use domain.ErrNotFound, featurerepo.ErrNotFound, or taskrepo.ErrNotFound directly.
var ErrNotFound = domain.ErrNotFound
