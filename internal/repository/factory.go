package repository

import (
	"fmt"

	"workout-api/internal/models"
)

// Backend identifies a storage implementation.
type Backend string

const BackendMemory Backend = "memory"

// New is a FACTORY that returns the repository set for the chosen backend.
// Adding a SQL backend later means adding one case here — callers don't change.
func New(b Backend) (*Repositories, error) {
	switch b {
	case BackendMemory, "":
		return newMemoryRepositories(), nil
	default:
		return nil, fmt.Errorf("unknown repository backend: %q", b)
	}
}

// Seed populates a repository set with a few common exercises and a timer,
// so the API is useful the moment it starts.
func Seed(r *Repositories) {
	for _, e := range []models.Exercise{
		{Name: "Back Squat", Category: "legs", Type: "strength"},
		{Name: "Bench Press", Category: "chest", Type: "strength"},
		{Name: "Deadlift", Category: "back", Type: "strength"},
		{Name: "Overhead Press", Category: "shoulders", Type: "strength"},
		{Name: "Pull Up", Category: "back", Type: "strength"},
		{Name: "Running", Category: "cardio", Type: "cardio"},
	} {
		r.Exercises.Create(e)
	}
	r.Timers.Create(models.TimerPreset{
		Name: "Tabata", WorkSeconds: 20, RestSeconds: 10, Rounds: 8,
	})
}
